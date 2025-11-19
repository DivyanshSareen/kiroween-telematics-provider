package models

import "time"

// Vehicle represents a vehicle with basic information
type Vehicle struct {
	ID         int64   `json:"id"`
	Name       string  `json:"name"`
	VIN        string  `json:"vin"`
	Make       string  `json:"make"`
	Model      string  `json:"model"`
	Year       int     `json:"year"`
	DriverName *string `json:"driver_name"`
}

// VehicleListResponse represents paginated vehicle list
type VehicleListResponse struct {
	Vehicles   []*Vehicle     `json:"vehicles"`
	Pagination PaginationInfo `json:"pagination"`
}

// VehicleDetails represents detailed vehicle information
type VehicleDetails struct {
	ID           int64     `json:"id"`
	Name         string    `json:"name"`
	VIN          string    `json:"vin"`
	Make         string    `json:"make"`
	Model        string    `json:"model"`
	Year         int       `json:"year"`
	DriverID     *string   `json:"driver_id"`
	DriverName   *string   `json:"driver_name"`
	DriverPhone  *string   `json:"driver_phone"`
	TotalTrips   int       `json:"total_trips"`
	LastLocation *GPSPoint `json:"last_location"`
}

// VehicleSummary represents basic vehicle information (legacy)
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

// PaginationInfo represents pagination metadata
type PaginationInfo struct {
	Page       int `json:"page"`
	PageSize   int `json:"page_size"`
	TotalItems int `json:"total_items"`
	TotalPages int `json:"total_pages"`
}
