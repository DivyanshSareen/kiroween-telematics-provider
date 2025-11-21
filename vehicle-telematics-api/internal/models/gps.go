package models

import "time"

// GPSPingRequest represents the incoming webhook request payload
// VehicleID and UserID are not in the request - they are extracted from the JWT token
type GPSPingRequest struct {
	Latitude  float64   `json:"latitude" validate:"required,min=-90,max=90"`
	Longitude float64   `json:"longitude" validate:"required,min=-180,max=180"`
	Timestamp time.Time `json:"timestamp" validate:"required"`

	// Internal fields populated from JWT token (not from request body)
	VehicleID int64  `json:"-"`
	UserID    string `json:"-"`
}

// GPSPing represents the database model for GPS ping data
type GPSPing struct {
	ID        int64     `db:"id"`
	VehicleID int64     `db:"vehicle_id"`
	UserID    string    `db:"user_id"`
	Latitude  float64   `db:"latitude"`
	Longitude float64   `db:"longitude"`
	Timestamp time.Time `db:"timestamp"`
}

// ToGPSPing converts a GPSPingRequest to a GPSPing for database storage
func (r *GPSPingRequest) ToGPSPing() *GPSPing {
	return &GPSPing{
		VehicleID: r.VehicleID,
		UserID:    r.UserID,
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
