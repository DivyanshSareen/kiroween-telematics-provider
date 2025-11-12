package models

import "time"

// GPSPingRequest represents the incoming webhook request payload
type GPSPingRequest struct {
	VehicleID int64     `json:"vehicle_id" validate:"required,min=1"`
	DriverID  int64     `json:"driver_id" validate:"required,min=1"`
	Latitude  float64   `json:"latitude" validate:"required,min=-90,max=90"`
	Longitude float64   `json:"longitude" validate:"required,min=-180,max=180"`
	Timestamp time.Time `json:"timestamp" validate:"required"`
}

// GPSPing represents the database model for GPS ping data
type GPSPing struct {
	ID        int64     `db:"id"`
	VehicleID int64     `db:"vehicle_id"`
	DriverID  int64     `db:"driver_id"`
	Latitude  float64   `db:"latitude"`
	Longitude float64   `db:"longitude"`
	Timestamp time.Time `db:"timestamp"`
}

// ToGPSPing converts a GPSPingRequest to a GPSPing for database storage
func (r *GPSPingRequest) ToGPSPing() *GPSPing {
	return &GPSPing{
		VehicleID: r.VehicleID,
		DriverID:  r.DriverID,
		Latitude:  r.Latitude,
		Longitude: r.Longitude,
		Timestamp: r.Timestamp,
	}
}

// ErrorResponse represents an API error response
type ErrorResponse struct {
	Error   string            `json:"error"`
	Message string            `json:"message"`
	Details map[string]string `json:"details,omitempty"`
}

// SuccessResponse represents a successful API response
type SuccessResponse struct {
	Message string  `json:"message"`
	ID      int64   `json:"id,omitempty"`
	IDs     []int64 `json:"ids,omitempty"`
	Count   int     `json:"count,omitempty"`
}

// HealthCheckResponse represents the health check endpoint response
type HealthCheckResponse struct {
	Status    string    `json:"status"`
	Database  string    `json:"database"`
	Timestamp time.Time `json:"timestamp"`
}
