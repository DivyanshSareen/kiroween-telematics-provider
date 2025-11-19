package models

import "time"

// GPSTrackingResponse represents GPS tracking data for a driver
type GPSTrackingResponse struct {
	DriverID    string     `json:"driver_id"`
	DriverName  string     `json:"driver_name"`
	DriverPhone string     `json:"driver_phone"`
	VehicleID   *int64     `json:"vehicle_id"`
	VehicleName *string    `json:"vehicle_name"`
	StartDate   time.Time  `json:"start_date"`
	EndDate     time.Time  `json:"end_date"`
	GPSPoints   []GPSPoint `json:"gps_points"`
}
