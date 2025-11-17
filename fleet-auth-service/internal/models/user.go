package models

import (
	"time"
)

// UserRole represents the role of a user in the system
type UserRole string

const (
	RoleFleetManager UserRole = "fleet_manager"
	RoleDriver       UserRole = "driver"
)

// User represents a user in the authentication system
type User struct {
	ID          string    `json:"id" db:"id"`
	Email       string    `json:"email,omitempty" db:"email"`
	Username    string    `json:"username,omitempty" db:"username"`
	Role        UserRole  `json:"role" db:"role"`
	FleetID     int64     `json:"fleet_id" db:"fleet_id"`
	FullName    string    `json:"full_name,omitempty" db:"full_name"`
	PhoneNumber string    `json:"phone_number,omitempty" db:"phone_number"`
	VehicleID   *int64    `json:"vehicle_id,omitempty" db:"vehicle_id"`
	IsActive    bool      `json:"is_active" db:"is_active"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

// IsValidRole checks if the role is valid
func (r UserRole) IsValid() bool {
	return r == RoleFleetManager || r == RoleDriver
}

// String returns the string representation of the role
func (r UserRole) String() string {
	return string(r)
}
