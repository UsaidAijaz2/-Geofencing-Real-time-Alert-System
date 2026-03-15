package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/dewanshpatle/geofence-alert/internal/db"
	"github.com/dewanshpatle/geofence-alert/internal/kafka"
	"github.com/dewanshpatle/geofence-alert/internal/models"
	local_redis "github.com/dewanshpatle/geofence-alert/internal/redis"
	"github.com/google/uuid"
)

func StartProcessing(ctx context.Context) {
	log.Println("Geofence worker started consumer loop...")

	for {
		msg, err := kafka.Reader.ReadMessage(ctx)
		if err != nil {
			log.Printf("Error reading kafka message: %v\n", err)
			break
		}

		var loc models.LocationUpdate
		if err := json.Unmarshal(msg.Value, &loc); err != nil {
			log.Printf("Failed to unmarshal location: %v\n", err)
			continue
		}

		processLocation(ctx, loc)
	}
}

func processLocation(ctx context.Context, loc models.LocationUpdate) {
	// 1. Insert latest location record
	pointWKT := fmt.Sprintf("POINT(%f %f)", loc.Longitude, loc.Latitude)
	_, err := db.Pool.Exec(ctx, `
		INSERT INTO vehicle_locations (id, vehicle_id, location, timestamp) 
		VALUES ($1, $2, ST_GeomFromText($3, 4326), $4)`,
		fmt.Sprintf("loc_%s", uuid.New().String()[:8]), loc.VehicleID, pointWKT, loc.Timestamp,
	)
	if err != nil {
		log.Printf("Failed to insert location: %v", err)
		return
	}

	// 2. Find Geofences this point is currently IN
	rows, err := db.Pool.Query(ctx, `
		SELECT id, name, category FROM geofences 
		WHERE ST_Intersects(ST_GeomFromText($1, 4326), polygon)`, pointWKT)
	if err != nil {
		log.Printf("db query error for point-in-polygon: %v", err)
		return
	}
	defer rows.Close()

	type fenceInfo struct {
		Name     string
		Category string
	}
	currentFences := make(map[string]fenceInfo)

	for rows.Next() {
		var gID, gName, gCat string
		if err := rows.Scan(&gID, &gName, &gCat); err == nil {
			currentFences[gID] = fenceInfo{Name: gName, Category: gCat}
		}
	}

	// 3. Get previous fences from redis
	stateKey := fmt.Sprintf("vehicle:geofence_state:%s", loc.VehicleID)
	prevFences, err := local_redis.Client.SMembers(ctx, stateKey).Result()
	if err != nil {
		log.Printf("Redis error: %v", err)
		return
	}

	prevSet := make(map[string]bool)
	for _, f := range prevFences {
		prevSet[f] = true
	}

	// 4. Determine 'entry'
	for fID, info := range currentFences {
		if !prevSet[fID] {
			// ENTERED
			handleViolation(ctx, loc, fID, info.Name, info.Category, "entry")
			local_redis.Client.SAdd(ctx, stateKey, fID)
		}
	}

	// 5. Determine 'exit'
	for fID := range prevSet {
		if _, stillIn := currentFences[fID]; !stillIn {
			// Get lost fence info
			var gName, gCat string
			db.Pool.QueryRow(ctx, "SELECT name, category FROM geofences WHERE id = $1", fID).Scan(&gName, &gCat)

			// EXITED
			handleViolation(ctx, loc, fID, gName, gCat, "exit")
			local_redis.Client.SRem(ctx, stateKey, fID)
		}
	}
}

func handleViolation(ctx context.Context, loc models.LocationUpdate, fID string, fName string, fCat string, eventType string) {
	vID := fmt.Sprintf("viol_%s", uuid.New().String()[:8])

	// 1. Save violation to history DB
	_, err := db.Pool.Exec(ctx, `
		INSERT INTO violations (id, vehicle_id, geofence_id, event_type, latitude, longitude, timestamp)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		vID, loc.VehicleID, fID, eventType, loc.Latitude, loc.Longitude, loc.Timestamp,
	)
	if err != nil {
		log.Printf("Failed to log violation: %v", err)
		return
	}

	// 2. Fetch Vehicle details
	var vNum, dName string
	db.Pool.QueryRow(ctx, "SELECT vehicle_number, driver_name FROM vehicles WHERE id = $1", loc.VehicleID).Scan(&vNum, &dName)

	log.Printf("Violation Event: Vehicle %s %s geofence %s", vNum, eventType, fName)

	// 3. Check alerts_config if we should broadcast this
	// We want alerts matching (geofence_id = fID) AND (vehicle_id IS NULL OR vehicle_id = loc.VehicleID) AND (event_type = 'both' OR event_type = current_event_type) AND status='active'
	var triggerAlert bool
	checkQuery := `
		SELECT EXISTS (
			SELECT 1 FROM alerts_config 
			WHERE geofence_id = $1 
			AND (vehicle_id IS NULL OR vehicle_id = $2)
			AND (event_type = 'both' OR event_type = $3)
			AND status = 'active'
		)`
	db.Pool.QueryRow(ctx, checkQuery, fID, loc.VehicleID, eventType).Scan(&triggerAlert)

	if triggerAlert {
		// Construct exact requested payload format
		alert := models.WebSocketAlert{
			EventID:   fmt.Sprintf("evt_%s", uuid.New().String()[:8]),
			EventType: eventType,
			Timestamp: time.Now(),
		}
		alert.Vehicle.VehicleID = loc.VehicleID
		alert.Vehicle.VehicleNumber = vNum
		alert.Vehicle.DriverName = dName

		alert.Geofence.GeofenceID = fID
		alert.Geofence.GeofenceName = fName
		alert.Geofence.Category = fCat

		alert.Location.Latitude = loc.Latitude
		alert.Location.Longitude = loc.Longitude

		payload, _ := json.Marshal(alert)
		local_redis.Client.Publish(ctx, "alerts", string(payload))
		log.Printf("Broadcasted Alert! %s", string(payload))
	}
}
