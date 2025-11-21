package models

import (
	"bytes"
	"encoding/json"
	"fmt"
	"time"
)

// Vehicle represents a vehicle in the fleet management system
type Vehicle struct {
	ID        int64     `json:"-" db:"id"`
	FleetID   int64     `json:"-" db:"fleet_id"`
	Name      string    `json:"name" db:"name"`
	Make      string    `json:"make" db:"make"`
	Model     string    `json:"model" db:"model"`
	Year      int       `json:"year" db:"year"`
	VIN       string    `json:"vin" db:"vin"`
	UserID    *string   `json:"user_id,omitempty" db:"user_id"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// MarshalJSON customizes JSON serialization to convert int64 IDs to strings
func (v Vehicle) MarshalJSON() ([]byte, error) {
	type Alias Vehicle
	return json.Marshal(&struct {
		ID      string `json:"id"`
		FleetID string `json:"fleet_id"`
		*Alias
	}{
		ID:      fmt.Sprintf("%d", v.ID),
		FleetID: fmt.Sprintf("%d", v.FleetID),
		Alias:   (*Alias)(&v),
	})
}

// UnmarshalJSON customizes JSON deserialization to handle int64 IDs from database
func (v *Vehicle) UnmarshalJSON(data []byte) error {
	type Alias Vehicle
	aux := &struct {
		ID      json.Number `json:"id"`
		FleetID json.Number `json:"fleet_id"`
		*Alias
	}{
		Alias: (*Alias)(v),
	}

	// Use a decoder with UseNumber to preserve precision
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()

	if err := decoder.Decode(&aux); err != nil {
		return err
	}

	// Parse id from json.Number to preserve precision
	if aux.ID != "" {
		parsed, err := aux.ID.Int64()
		if err != nil {
			return fmt.Errorf("invalid id format: %w", err)
		}
		v.ID = parsed
	}

	// Parse fleet_id from json.Number to preserve precision
	if aux.FleetID != "" {
		parsed, err := aux.FleetID.Int64()
		if err != nil {
			return fmt.Errorf("invalid fleet_id format: %w", err)
		}
		v.FleetID = parsed
	}

	return nil
}
