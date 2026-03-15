package api

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/dewanshpatle/geofence-alert/internal/db"
	"github.com/dewanshpatle/geofence-alert/internal/kafka"
	"github.com/dewanshpatle/geofence-alert/internal/models"
	local_redis "github.com/dewanshpatle/geofence-alert/internal/redis"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	kafka_client "github.com/segmentio/kafka-go"
)

// Helper to inject time_ns into responses
func respondWithTime(c *gin.Context, start time.Time, statusCode int, data interface{}) {
	elapsed := time.Since(start).Nanoseconds()

	// Convert the data struct to map to forcefully inject the field,
	// or rely on the struct's TimeNS field if it has one.
	b, err := json.Marshal(data)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "serialization error"})
		return
	}

	var dataMap map[string]interface{}
	json.Unmarshal(b, &dataMap)
	dataMap["time_ns"] = strconv.FormatInt(elapsed, 10)

	c.JSON(statusCode, dataMap)
}

// 1. POST /geofences
func CreateGeofence(c *gin.Context) {
	start := time.Now()
	var input models.GeofenceInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validate polygon
	if len(input.Coordinates) < 4 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "minimum 4 coordinates required for a closed polygon"})
		return
	}

	// Build WKT
	var points []string
	for _, p := range input.Coordinates {
		if len(p) != 2 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "each coordinate must be an array of [lat, lng]"})
			return
		}
		// PostGIS convention is Longitude Latitude (X Y)
		points = append(points, fmt.Sprintf("%f %f", p[1], p[0]))
	}
	wkt := fmt.Sprintf("POLYGON((%s))", strings.Join(points, ", "))

	geoID := fmt.Sprintf("geo_%s", uuid.New().String()[:8])
	query := `INSERT INTO geofences (id, name, description, category, polygon) VALUES ($1, $2, $3, $4, ST_GeomFromText($5, 4326)) RETURNING created_at`
	var createdAt time.Time

	err := db.Pool.QueryRow(context.Background(), query, geoID, input.Name, input.Description, input.Category, wkt).Scan(&createdAt)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create geofence: " + err.Error()})
		return
	}

	resp := models.GeofenceResponse{
		ID:     geoID,
		Name:   input.Name,
		Status: "active",
	}
	respondWithTime(c, start, http.StatusCreated, resp)
}

// 2. GET /geofences
func GetGeofences(c *gin.Context) {
	start := time.Now()
	category := c.Query("category")

	query := `
		SELECT id, name, description, category, created_at, 
		ST_AsGeoJSON(polygon)::json->'coordinates' AS coords 
		FROM geofences`

	var args []interface{}
	if category != "" {
		query += " WHERE category = $1"
		args = append(args, category)
	}

	rows, err := db.Pool.Query(context.Background(), query, args...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list geofences"})
		return
	}
	defer rows.Close()

	var results []models.GeofenceResponse
	for rows.Next() {
		var g models.GeofenceResponse
		var coordsRaw [][][]float64
		if err := rows.Scan(&g.ID, &g.Name, &g.Description, &g.Category, &g.CreatedAt, &coordsRaw); err != nil {
			continue
		}
		if len(coordsRaw) > 0 {
			// Extract outer ring, swap [lng,lat] to [lat,lng] for api return
			for _, p := range coordsRaw[0] {
				g.Coordinates = append(g.Coordinates, []float64{p[1], p[0]})
			}
		}
		results = append(results, g)
	}

	payload := map[string]interface{}{"geofences": results}
	respondWithTime(c, start, http.StatusOK, payload)
}

// 3. POST /vehicles
func RegisterVehicle(c *gin.Context) {
	start := time.Now()
	var input models.VehicleInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	vID := fmt.Sprintf("veh_%s", uuid.New().String()[:8])
	query := `INSERT INTO vehicles (id, vehicle_number, driver_name, vehicle_type, phone) VALUES ($1, $2, $3, $4, $5) RETURNING created_at`
	var createdAt time.Time

	err := db.Pool.QueryRow(context.Background(), query, vID, input.VehicleNumber, input.DriverName, input.VehicleType, input.Phone).Scan(&createdAt)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to register vehicle: " + err.Error()})
		return
	}

	resp := models.VehicleResponse{
		ID:            vID,
		VehicleNumber: input.VehicleNumber,
		Status:        "active",
	}
	respondWithTime(c, start, http.StatusCreated, resp)
}

// 4. GET /vehicles
func GetVehicles(c *gin.Context) {
	start := time.Now()
	rows, err := db.Pool.Query(context.Background(), "SELECT id, vehicle_number, driver_name, vehicle_type, phone, created_at FROM vehicles")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list vehicles"})
		return
	}
	defer rows.Close()

	var results []models.VehicleResponse
	for rows.Next() {
		var v models.VehicleResponse
		if err := rows.Scan(&v.ID, &v.VehicleNumber, &v.DriverName, &v.VehicleType, &v.Phone, &v.CreatedAt); err != nil {
			continue
		}
		v.Status = "active"
		results = append(results, v)
	}

	payload := map[string]interface{}{"vehicles": results}
	respondWithTime(c, start, http.StatusOK, payload)
}

// 5. POST /vehicles/location
func IngestLocation(c *gin.Context) {
	start := time.Now()
	var loc models.LocationUpdate
	if err := c.ShouldBindJSON(&loc); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if loc.Timestamp.IsZero() {
		loc.Timestamp = time.Now()
	}

	// 1. Sync check to return current geofences exactly as requested by README
	pointWKT := fmt.Sprintf("POINT(%f %f)", loc.Longitude, loc.Latitude)
	rows, err := db.Pool.Query(context.Background(), `
		SELECT id, name FROM geofences 
		WHERE ST_Intersects(ST_GeomFromText($1, 4326), polygon)`, pointWKT)

	var currentFences []models.CurrentGeofenceState
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var f models.CurrentGeofenceState
			if err := rows.Scan(&f.GeofenceID, &f.GeofenceName); err == nil {
				f.Status = "inside"
				currentFences = append(currentFences, f)
			}
		}
	} else {
		log.Printf("Sync DB geofence check error: %v", err)
	}

	if currentFences == nil {
		currentFences = make([]models.CurrentGeofenceState, 0)
	}

	// 2. Publish to Kafka for async processing (DB logging, violations, alerts)
	payload, _ := json.Marshal(loc)
	err = kafka.Writer.WriteMessages(context.Background(),
		kafka_client.Message{
			Key:   []byte(loc.VehicleID),
			Value: payload,
		},
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to publish to kafka: " + err.Error()})
		return
	}

	// 3. Keep latest location in Redis for GET /vehicles/location/{id} route tracking
	latestKey := "vehicle:latest_location:" + loc.VehicleID
	local_redis.Client.Set(context.Background(), latestKey, string(payload), 0)

	resp := models.LocationResponse{
		VehicleID:        loc.VehicleID,
		LocationUpdated:  true,
		CurrentGeofences: currentFences,
	}
	respondWithTime(c, start, http.StatusAccepted, resp)
}

// 6. GET /vehicles/location/{vehicle_id}
func GetVehicleLocation(c *gin.Context) {
	start := time.Now()
	vid := c.Param("vehicle_id")

	// Get latest payload from Redis
	latestKey := "vehicle:latest_location:" + vid
	val, err := local_redis.Client.Get(context.Background(), latestKey).Result()
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "no recent location found for vehicle"})
		return
	}

	var loc models.LocationUpdate
	json.Unmarshal([]byte(val), &loc)

	// Grab Vehicle details
	var vNum string
	db.Pool.QueryRow(context.Background(), "SELECT vehicle_number FROM vehicles WHERE id = $1", vid).Scan(&vNum)

	// Currently residing in geofences
	pointWKT := fmt.Sprintf("POINT(%f %f)", loc.Longitude, loc.Latitude)
	rows, err := db.Pool.Query(context.Background(), `
		SELECT id, name, category FROM geofences 
		WHERE ST_Intersects(ST_GeomFromText($1, 4326), polygon)`, pointWKT)

	var currentFences []models.CurrentGeofenceState
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var f models.CurrentGeofenceState
			if err := rows.Scan(&f.GeofenceID, &f.GeofenceName, &f.Category); err == nil {
				currentFences = append(currentFences, f)
			}
		}
	}
	if currentFences == nil {
		currentFences = make([]models.CurrentGeofenceState, 0)
	}

	resp := models.LocationResponse{
		VehicleID:        vid,
		VehicleNumber:    vNum,
		CurrentLocation:  &loc,
		CurrentGeofences: currentFences,
	}
	respondWithTime(c, start, http.StatusOK, resp)
}

// 7. POST /alerts/configure
func ConfigureAlert(c *gin.Context) {
	start := time.Now()
	var in models.AlertConfigInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	aID := fmt.Sprintf("alert_%s", uuid.New().String()[:8])

	var vIDRef *string
	if in.VehicleID != "" {
		vIDRef = &in.VehicleID
	}

	query := `INSERT INTO alerts_config (id, geofence_id, vehicle_id, event_type) VALUES ($1, $2, $3, $4) RETURNING status`
	var status string
	err := db.Pool.QueryRow(context.Background(), query, aID, in.GeofenceID, vIDRef, in.EventType).Scan(&status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to config alert: " + err.Error()})
		return
	}

	resp := models.AlertConfigResponse{
		AlertID:    aID,
		GeofenceID: in.GeofenceID,
		VehicleID:  in.VehicleID,
		EventType:  in.EventType,
		Status:     status,
	}
	respondWithTime(c, start, http.StatusCreated, resp)
}

// 8. GET /alerts
func GetAlerts(c *gin.Context) {
	start := time.Now()
	geoId := c.Query("geofence_id")
	vehId := c.Query("vehicle_id")

	query := `
		SELECT a.id, a.geofence_id, g.name, a.vehicle_id, v.vehicle_number, a.event_type, a.status, a.created_at
		FROM alerts_config a
		JOIN geofences g ON a.geofence_id = g.id
		LEFT JOIN vehicles v ON a.vehicle_id = v.id
		WHERE 1=1`

	var args []interface{}
	argId := 1

	if geoId != "" {
		query += fmt.Sprintf(" AND a.geofence_id = $%d", argId)
		args = append(args, geoId)
		argId++
	}
	if vehId != "" {
		query += fmt.Sprintf(" AND a.vehicle_id = $%d", argId)
		args = append(args, vehId)
		argId++
	}

	rows, err := db.Pool.Query(context.Background(), query, args...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "db error fetching alerts"})
		return
	}
	defer rows.Close()

	var results []models.AlertConfigResponse
	for rows.Next() {
		var a models.AlertConfigResponse
		var vId, vNum *string
		if err := rows.Scan(&a.AlertID, &a.GeofenceID, &a.GeofenceName, &vId, &vNum, &a.EventType, &a.Status, &a.CreatedAt); err == nil {
			if vId != nil {
				a.VehicleID = *vId
				a.VehicleNumber = *vNum
			}
			results = append(results, a)
		}
	}
	if results == nil {
		results = make([]models.AlertConfigResponse, 0)
	}

	payload := map[string]interface{}{"alerts": results}
	respondWithTime(c, start, http.StatusOK, payload)
}

// 9. GET /violations/history
func GetViolationsHistory(c *gin.Context) {
	start := time.Now()

	query := `
		SELECT h.id, h.vehicle_id, v.vehicle_number, h.geofence_id, g.name, h.event_type, h.latitude, h.longitude, h.timestamp
		FROM violations h
		JOIN vehicles v ON h.vehicle_id = v.id
		JOIN geofences g ON h.geofence_id = g.id
		WHERE 1=1`

	var args []interface{}
	argId := 1

	if vID := c.Query("vehicle_id"); vID != "" {
		query += fmt.Sprintf(" AND h.vehicle_id = $%d", argId)
		args = append(args, vID)
		argId++
	}
	if gID := c.Query("geofence_id"); gID != "" {
		query += fmt.Sprintf(" AND h.geofence_id = $%d", argId)
		args = append(args, gID)
		argId++
	}
	if st := c.Query("start_date"); st != "" {
		query += fmt.Sprintf(" AND h.timestamp >= $%d", argId)
		args = append(args, st)
		argId++
	}
	if end := c.Query("end_date"); end != "" {
		query += fmt.Sprintf(" AND h.timestamp <= $%d", argId)
		args = append(args, end)
		argId++
	}
	limit := 50
	if lim := c.Query("limit"); lim != "" {
		parsed, err := strconv.Atoi(lim)
		if err == nil && parsed > 0 && parsed <= 500 {
			limit = parsed
		}
	}

	query += fmt.Sprintf(" ORDER BY h.timestamp DESC LIMIT $%d", argId)
	args = append(args, limit)

	rows, err := db.Pool.Query(context.Background(), query, args...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "db error: " + err.Error()})
		return
	}
	defer rows.Close()

	var results []models.ViolationHistory
	for rows.Next() {
		var h models.ViolationHistory
		if err := rows.Scan(&h.ID, &h.VehicleID, &h.VehicleNumber, &h.GeofenceID, &h.GeofenceName, &h.EventType, &h.Latitude, &h.Longitude, &h.Timestamp); err == nil {
			results = append(results, h)
		}
	}
	if results == nil {
		results = make([]models.ViolationHistory, 0)
	}

	payload := map[string]interface{}{
		"violations":  results,
		"total_count": len(results),
	}
	respondWithTime(c, start, http.StatusOK, payload)
}

// WebSocket upgrader
var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func WebSocketAlerts(c *gin.Context) {
	ws, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}
	defer ws.Close()

	pubsub := local_redis.Client.Subscribe(context.Background(), "alerts")
	defer pubsub.Close()
	ch := pubsub.Channel()

	go func() {
		for {
			if _, _, err := ws.ReadMessage(); err != nil {
				return
			}
		}
	}()

	for msg := range ch {
		if err := ws.WriteMessage(websocket.TextMessage, []byte(msg.Payload)); err != nil {
			break
		}
	}
}
