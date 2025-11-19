package models

import "time"

// GPSPing represents a single GPS tracking data point
type GPSPing struct {
	VehicleID string    `json:"vehicle_id"`
	UserID    string    `json:"user_id"`
	Latitude  float64   `json:"latitude"`
	Longitude float64   `json:"longitude"`
	Timestamp time.Time `json:"timestamp"`
}
