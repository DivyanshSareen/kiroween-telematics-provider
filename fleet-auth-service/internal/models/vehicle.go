package models

import (
	"time"
)

// Vehicle represents a vehicle in the fleet management system
type Vehicle struct {
	ID        int64     `json:"id" db:"id"`
	FleetID   int64     `json:"fleet_id" db:"fleet_id"`
	Name      string    `json:"name" db:"name"`
	Make      string    `json:"make" db:"make"`
	Model     string    `json:"model" db:"model"`
	Year      int       `json:"year" db:"year"`
	VIN       string    `json:"vin" db:"vin"`
	UserID    *string   `json:"user_id,omitempty" db:"user_id"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}
