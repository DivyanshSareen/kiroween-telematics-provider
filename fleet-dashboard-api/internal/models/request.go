package models

import "time"

// DateRangeParams represents query parameters for date range filtering
type DateRangeParams struct {
	StartDate time.Time `validate:"omitempty"`
	EndDate   time.Time `validate:"omitempty,gtefield=StartDate"`
}

// PaginationParams represents query parameters for pagination
type PaginationParams struct {
	Page     int `validate:"min=1"`
	PageSize int `validate:"min=1,max=100"`
}

// TripFilters represents filters for trip queries
type TripFilters struct {
	FleetID   int64
	VehicleID *int64
	DriverID  *int64
	Limit     int `validate:"min=1,max=100"`
}

// DriverPerformanceParams represents query parameters for driver performance
type DriverPerformanceParams struct {
	DateRangeParams
	SortBy string `validate:"oneof=trip_count distance avg_speed max_speed idle_time"`
	Order  string `validate:"oneof=asc desc"`
}
