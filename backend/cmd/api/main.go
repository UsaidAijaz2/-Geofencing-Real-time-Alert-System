package main

import (
	"log"
	"os"

	"github.com/dewanshpatle/geofence-alert/internal/api"
	"github.com/dewanshpatle/geofence-alert/internal/db"
	"github.com/dewanshpatle/geofence-alert/internal/kafka"
	local_redis "github.com/dewanshpatle/geofence-alert/internal/redis"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load() // Ignore error if .env doesn't exist

	if err := db.InitDB(); err != nil {
		log.Fatalf("Database connection failed: %v", err)
	}
	defer db.CloseDB()

	if err := local_redis.InitRedis(); err != nil {
		log.Fatalf("Redis connection failed: %v", err)
	}
	defer local_redis.CloseRedis()

	kafka.InitKafka()
	defer kafka.CloseKafka()

	r := gin.Default()

	r.POST("/geofences", api.CreateGeofence)
	r.GET("/geofences", api.GetGeofences)
	r.POST("/vehicles", api.RegisterVehicle)
	r.GET("/vehicles", api.GetVehicles)
	r.POST("/vehicles/location", api.IngestLocation)
	r.GET("/vehicles/location/:vehicle_id", api.GetVehicleLocation)
	r.POST("/alerts/configure", api.ConfigureAlert)
	r.GET("/alerts", api.GetAlerts)
	r.GET("/violations/history", api.GetViolationsHistory)
	r.GET("/ws/alerts", api.WebSocketAlerts)

	port := os.Getenv("API_PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Starting API Server on port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
