package models

import (
	"bytes"
	"encoding/json"
	"fmt"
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
	FleetID     int64     `json:"-" db:"fleet_id"`
	FullName    string    `json:"full_name,omitempty" db:"full_name"`
	PhoneNumber string    `json:"phone_number,omitempty" db:"phone_number"`
	VehicleID   *int64    `json:"-" db:"vehicle_id"`
	IsActive    bool      `json:"is_active" db:"is_active"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

// MarshalJSON customizes JSON serialization to convert int64 IDs to strings
func (u User) MarshalJSON() ([]byte, error) {
	type Alias User
	aux := &struct {
		FleetID   string  `json:"fleet_id"`
		VehicleID *string `json:"vehicle_id,omitempty"`
		*Alias
	}{
		FleetID: fmt.Sprintf("%d", u.FleetID),
		Alias:   (*Alias)(&u),
	}

	if u.VehicleID != nil {
		vehicleIDStr := fmt.Sprintf("%d", *u.VehicleID)
		aux.VehicleID = &vehicleIDStr
	}

	return json.Marshal(aux)
}

// UnmarshalJSON customizes JSON deserialization to handle int64 IDs from database
func (u *User) UnmarshalJSON(data []byte) error {
	type Alias User
	aux := &struct {
		FleetID   json.Number `json:"fleet_id"`
		VehicleID json.Number `json:"vehicle_id,omitempty"`
		*Alias
	}{
		Alias: (*Alias)(u),
	}

	// Use a decoder with UseNumber to preserve precision
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()

	if err := decoder.Decode(&aux); err != nil {
		return err
	}

	// Parse fleet_id from json.Number to preserve precision
	if aux.FleetID != "" {
		parsed, err := aux.FleetID.Int64()
		if err != nil {
			return fmt.Errorf("invalid fleet_id format: %w", err)
		}
		u.FleetID = parsed
	}

	// Parse vehicle_id from json.Number to preserve precision
	if aux.VehicleID != "" {
		parsed, err := aux.VehicleID.Int64()
		if err != nil {
			return fmt.Errorf("invalid vehicle_id format: %w", err)
		}
		u.VehicleID = &parsed
	}

	return nil
}

// IsValidRole checks if the role is valid
func (r UserRole) IsValid() bool {
	return r == RoleFleetManager || r == RoleDriver
}

// String returns the string representation of the role
func (r UserRole) String() string {
	return string(r)
}
