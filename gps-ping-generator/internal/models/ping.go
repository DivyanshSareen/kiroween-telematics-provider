package models

import "time"

// GPSPing represents a single GPS tracking data point
type GPSPing struct {
	VehicleID int64     `json:"vehicle_id"`
	UserID    int64     `json:"user_id"`
	Latitude  float64   `json:"latitude"`
	Longitude float64   `json:"longitude"`
	Timestamp time.Time `json:"timestamp"`
}
