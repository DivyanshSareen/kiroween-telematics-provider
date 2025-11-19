package models

import "time"

// Trip represents a logical journey from start to end
type Trip struct {
	ID              int64
	VehicleID       int64
	UserID          string
	FleetID         int64
	StartTime       time.Time
	EndTime         time.Time
	DurationSeconds int
	DistanceMeters  float64
	MaxSpeedKmh     float64
	AvgSpeedKmh     float64
	IdleTimeSeconds int
	PingCount       int
	StartLocation   string // PostGIS POINT WKT format: POINT(lon lat)
	EndLocation     string // PostGIS POINT WKT format: POINT(lon lat)
	Route           string // PostGIS LINESTRING WKT format: LINESTRING(lon1 lat1, lon2 lat2, ...)
	CreatedAt       time.Time
	UpdatedAt       time.Time
}
