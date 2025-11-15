package models

// DriverPerformance represents driver performance metrics
type DriverPerformance struct {
	DriverID        int64   `json:"driver_id"`
	DriverName      string  `json:"driver_name"`
	TripCount       int     `json:"trip_count"`
	TotalDistanceKm float64 `json:"total_distance_km"`
	AvgSpeedKmh     float64 `json:"avg_speed_kmh"`
	MaxSpeedKmh     float64 `json:"max_speed_kmh"`
	TotalIdleHours  float64 `json:"total_idle_hours"`
}

// DriverMetrics represents raw driver metrics from database queries
type DriverMetrics struct {
	DriverID        int64
	DriverName      string
	TripCount       int
	TotalDistanceKm float64
	AvgSpeedKmh     float64
	MaxSpeedKmh     float64
	TotalIdleHours  float64
}
