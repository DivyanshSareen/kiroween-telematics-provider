package models

import "time"

// GPSPing represents a single GPS location data point
type GPSPing struct {
	ID        int64
	VehicleID int64
	UserID    string
	Latitude  float64
	Longitude float64
	Timestamp time.Time
	TripID    *int64 // Nullable - NULL when unassigned
	CreatedAt time.Time
}
