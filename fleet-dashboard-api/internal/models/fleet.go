package models

import "time"

// FleetOverview represents the high-level fleet status and metrics
type FleetOverview struct {
	TotalVehicles    int       `json:"total_vehicles"`
	ActiveVehicles   int       `json:"active_vehicles"`
	InactiveVehicles int       `json:"inactive_vehicles"`
	ActiveDrivers    int       `json:"active_drivers"`
	TotalTrips       int       `json:"total_trips"`
	TimeRange        TimeRange `json:"time_range"`
}

// TimeRange represents a date range for filtering
type TimeRange struct {
	StartDate time.Time `json:"start_date"`
	EndDate   time.Time `json:"end_date"`
}
