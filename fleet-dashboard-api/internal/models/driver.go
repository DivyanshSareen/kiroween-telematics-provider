package models

// Driver represents a driver with basic information
type Driver struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	PhoneNumber string `json:"phone_number"`
	VehicleID   *int64 `json:"vehicle_id"`
	IsActive    bool   `json:"is_active"`
}

// DriverListResponse represents paginated driver list
type DriverListResponse struct {
	Drivers    []*Driver      `json:"drivers"`
	Pagination PaginationInfo `json:"pagination"`
}

// DriverDetails represents detailed driver information
type DriverDetails struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	PhoneNumber  string    `json:"phone_number"`
	VehicleID    *int64    `json:"vehicle_id"`
	VehicleName  *string   `json:"vehicle_name"`
	IsActive     bool      `json:"is_active"`
	TotalTrips   int       `json:"total_trips"`
	LastLocation *GPSPoint `json:"last_location"`
}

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
