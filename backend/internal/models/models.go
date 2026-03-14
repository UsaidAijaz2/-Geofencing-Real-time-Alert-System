package models

import (
	"time"
)

// In the README, coordinates are a JSON array of [lat, lng] float arrays.
type GeofenceInput struct {
	Name        string      `json:"name" binding:"required"`
	Description string      `json:"description"`
	Coordinates [][]float64 `json:"coordinates" binding:"required"`
	Category    string      `json:"category" binding:"required"`
}

type GeofenceResponse struct {
	ID          string      `json:"id"`
	Name        string      `json:"name,omitempty"`
	Description string      `json:"description,omitempty"`
	Coordinates [][]float64 `json:"coordinates,omitempty"`
	Category    string      `json:"category,omitempty"`
	Status      string      `json:"status,omitempty"`
	CreatedAt   time.Time   `json:"created_at,omitempty"`
	TimeNS      string      `json:"time_ns,omitempty"`
}

type VehicleInput struct {
	VehicleNumber string `json:"vehicle_number" binding:"required"`
	DriverName    string `json:"driver_name" binding:"required"`
	VehicleType   string `json:"vehicle_type" binding:"required"`
	Phone         string `json:"phone" binding:"required"`
}

type VehicleResponse struct {
	ID            string    `json:"id"`
	VehicleNumber string    `json:"vehicle_number"`
	DriverName    string    `json:"driver_name,omitempty"`
	VehicleType   string    `json:"vehicle_type,omitempty"`
	Phone         string    `json:"phone,omitempty"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"created_at,omitempty"`
	TimeNS        string    `json:"time_ns,omitempty"`
}

type LocationUpdate struct {
	VehicleID string    `json:"vehicle_id" binding:"required"`
	Latitude  float64   `json:"latitude" binding:"required"`
	Longitude float64   `json:"longitude" binding:"required"`
	Timestamp time.Time `json:"timestamp" binding:"required"`
}

type CurrentGeofenceState struct {
	GeofenceID   string `json:"geofence_id"`
	GeofenceName string `json:"geofence_name"`
	Category     string `json:"category,omitempty"`
	Status       string `json:"status,omitempty"` // 'inside'
}

type LocationResponse struct {
	VehicleID        string                 `json:"vehicle_id"`
	VehicleNumber    string                 `json:"vehicle_number,omitempty"`
	LocationUpdated  bool                   `json:"location_updated,omitempty"`
	CurrentLocation  *LocationUpdate        `json:"current_location,omitempty"`
	CurrentGeofences []CurrentGeofenceState `json:"current_geofences"`
	TimeNS           string                 `json:"time_ns"`
}

type AlertConfigInput struct {
	GeofenceID string `json:"geofence_id" binding:"required"`
	VehicleID  string `json:"vehicle_id"` // Optional
	EventType  string `json:"event_type" binding:"required"`
}

type AlertConfigResponse struct {
	AlertID       string    `json:"alert_id,omitempty"`
	GeofenceID    string    `json:"geofence_id,omitempty"`
	GeofenceName  string    `json:"geofence_name,omitempty"`
	VehicleID     string    `json:"vehicle_id,omitempty"`
	VehicleNumber string    `json:"vehicle_number,omitempty"`
	EventType     string    `json:"event_type,omitempty"`
	Status        string    `json:"status,omitempty"`
	CreatedAt     time.Time `json:"created_at,omitempty"`
	TimeNS        string    `json:"time_ns,omitempty"`
}

type ViolationHistory struct {
	ID            string    `json:"id"`
	VehicleID     string    `json:"vehicle_id"`
	VehicleNumber string    `json:"vehicle_number"`
	GeofenceID    string    `json:"geofence_id"`
	GeofenceName  string    `json:"geofence_name"`
	EventType     string    `json:"event_type"`
	Latitude      float64   `json:"latitude"`
	Longitude     float64   `json:"longitude"`
	Timestamp     time.Time `json:"timestamp"`
}

// Struct for the WebSocket payload
type WebSocketAlert struct {
	EventID   string    `json:"event_id"`
	EventType string    `json:"event_type"` // 'entry' or 'exit'
	Timestamp time.Time `json:"timestamp"`
	Vehicle   struct {
		VehicleID     string `json:"vehicle_id"`
		VehicleNumber string `json:"vehicle_number"`
		DriverName    string `json:"driver_name"`
	} `json:"vehicle"`
	Geofence struct {
		GeofenceID   string `json:"geofence_id"`
		GeofenceName string `json:"geofence_name"`
		Category     string `json:"category"`
	} `json:"geofence"`
	Location struct {
		Latitude  float64 `json:"latitude"`
		Longitude float64 `json:"longitude"`
	} `json:"location"`
}
