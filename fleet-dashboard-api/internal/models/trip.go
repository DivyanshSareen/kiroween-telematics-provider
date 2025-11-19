package models

import "time"

// TripAnalytics represents aggregated trip metrics
type TripAnalytics struct {
	TotalDistance   float64   `json:"total_distance_km"`
	TotalDuration   float64   `json:"total_duration_hours"`
	AverageDistance float64   `json:"average_distance_km"`
	AverageDuration float64   `json:"average_duration_minutes"`
	AverageSpeed    float64   `json:"average_speed_kmh"`
	TotalIdleTime   float64   `json:"total_idle_time_hours"`
	TripCount       int       `json:"trip_count"`
	TimeRange       TimeRange `json:"time_range"`
}

// TripDetails represents detailed information about a specific trip
type TripDetails struct {
	ID              int64      `json:"id"`
	VehicleID       int64      `json:"vehicle_id"`
	VehicleName     string     `json:"vehicle_name"`
	DriverID        string     `json:"driver_id"` // UUID string for user_id
	DriverName      string     `json:"driver_name"`
	StartTime       time.Time  `json:"start_time"`
	EndTime         time.Time  `json:"end_time"`
	DurationMinutes float64    `json:"duration_minutes"`
	DistanceKm      float64    `json:"distance_km"`
	MaxSpeedKmh     float64    `json:"max_speed_kmh"`
	AvgSpeedKmh     float64    `json:"avg_speed_kmh"`
	IdleTimeMinutes float64    `json:"idle_time_minutes"`
	StartLocation   *GPSPoint  `json:"start_location"`
	EndLocation     *GPSPoint  `json:"end_location"`
	Route           []GPSPoint `json:"route"`
}

// TripSummary represents basic trip information
type TripSummary struct {
	ID              int64     `json:"id"`
	VehicleName     string    `json:"vehicle_name"`
	DriverName      string    `json:"driver_name"`
	StartTime       time.Time `json:"start_time"`
	EndTime         time.Time `json:"end_time"`
	DurationMinutes float64   `json:"duration_minutes"`
	DistanceKm      float64   `json:"distance_km"`
}

// TripListResponse represents paginated trip list
type TripListResponse struct {
	Trips      []*TripSummary `json:"trips"`
	Pagination PaginationInfo `json:"pagination"`
}

// TripDetailsResponse represents complete trip information
type TripDetailsResponse struct {
	ID              int64        `json:"id"`
	VehicleID       int64        `json:"vehicle_id"`
	VehicleName     string       `json:"vehicle_name"`
	DriverID        string       `json:"driver_id"`
	DriverName      string       `json:"driver_name"`
	StartTime       time.Time    `json:"start_time"`
	EndTime         time.Time    `json:"end_time"`
	DurationMinutes float64      `json:"duration_minutes"`
	DistanceKm      float64      `json:"distance_km"`
	MaxSpeedKmh     float64      `json:"max_speed_kmh"`
	AvgSpeedKmh     float64      `json:"avg_speed_kmh"`
	IdleTimeMinutes float64      `json:"idle_time_minutes"`
	StartLocation   *Coordinate  `json:"start_location"`
	EndLocation     *Coordinate  `json:"end_location"`
	Route           []Coordinate `json:"route"`
}

// GPSPoint represents a GPS coordinate with timestamp
type GPSPoint struct {
	Latitude  float64   `json:"latitude"`
	Longitude float64   `json:"longitude"`
	Timestamp time.Time `json:"timestamp"`
}

// Coordinate represents a simple lat/lng pair
type Coordinate struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

// Trip represents a complete trip record from the database
type Trip struct {
	ID              int64
	FleetID         int64
	VehicleID       int64
	DriverID        string // UUID string for user_id
	StartTime       time.Time
	EndTime         time.Time
	DistanceMeters  float64
	DurationSeconds int64
	AvgSpeedKmh     float64
	MaxSpeedKmh     float64
	IdleTimeSeconds int64
	StartLatitude   *float64
	StartLongitude  *float64
	EndLatitude     *float64
	EndLongitude    *float64
	VehicleName     string
	DriverName      string
}

// TripAggregates represents aggregated trip data from database queries
type TripAggregates struct {
	TripCount          int
	TotalDistanceKm    float64
	TotalDurationHours float64
	AvgDistanceKm      float64
	AvgDurationMinutes float64
	AvgSpeedKmh        float64
	TotalIdleHours     float64
}
