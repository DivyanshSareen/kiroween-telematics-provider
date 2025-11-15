package models

import "time"

// VehicleSummary represents basic vehicle information
type VehicleSummary struct {
	ID           int64      `json:"id"`
	Name         string     `json:"name"`
	Make         string     `json:"make"`
	Model        string     `json:"model"`
	Year         int        `json:"year"`
	VIN          string     `json:"vin"`
	DriverName   *string    `json:"driver_name"`
	LastTripTime *time.Time `json:"last_trip_time"`
}

// VehicleDetails represents detailed vehicle information with trip history
type VehicleDetails struct {
	Vehicle     VehicleSummary `json:"vehicle"`
	TripHistory []*TripSummary `json:"trip_history"`
	TotalTrips  int            `json:"total_trips"`
}

// VehicleListResponse represents paginated vehicle list response
type VehicleListResponse struct {
	Vehicles   []*VehicleSummary `json:"vehicles"`
	Pagination PaginationInfo    `json:"pagination"`
}

// PaginationInfo represents pagination metadata
type PaginationInfo struct {
	Page       int `json:"page"`
	PageSize   int `json:"page_size"`
	TotalItems int `json:"total_items"`
	TotalPages int `json:"total_pages"`
}
