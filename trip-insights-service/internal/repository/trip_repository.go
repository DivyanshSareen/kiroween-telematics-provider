package repository

import (
	"database/sql"
	"fmt"
	"time"

	"trip-insights-service/internal/models"
	"trip-insights-service/internal/util"
)

// TripRepository defines the interface for trip data access
type TripRepository interface {
	// GetFleetIDForVehicle looks up the fleet_id for a given vehicle
	GetFleetIDForVehicle(vehicleID int64) (int64, error)

	// CreateTrip creates a new trip record and returns the trip ID
	CreateTrip(trip *models.Trip, tx *sql.Tx) (int64, error)

	// UpdateTrip updates an existing trip with new metrics
	UpdateTrip(tripID int64, trip *models.Trip, tx *sql.Tx) error

	// DeleteTrips deletes trips in a time range (for reprocessing mode)
	DeleteTrips(startTime, endTime time.Time) error
}

// tripRepository is the concrete implementation of TripRepository
type tripRepository struct {
	db *sql.DB
}

// NewTripRepository creates a new trip repository
func NewTripRepository(db *sql.DB) TripRepository {
	return &tripRepository{db: db}
}

// GetFleetIDForVehicle looks up the fleet_id for a given vehicle
func (r *tripRepository) GetFleetIDForVehicle(vehicleID int64) (int64, error) {
	query := `
		SELECT fleet_id
		FROM vehicles
		WHERE id = $1
	`

	var fleetID int64
	err := r.db.QueryRow(query, vehicleID).Scan(&fleetID)
	if err != nil {
		if err == sql.ErrNoRows {
			return 0, fmt.Errorf("vehicle %d not found", vehicleID)
		}
		return 0, fmt.Errorf("failed to get fleet_id for vehicle %d: %w", vehicleID, err)
	}

	return fleetID, nil
}

// CreateTrip creates a new trip record and returns the trip ID
func (r *tripRepository) CreateTrip(trip *models.Trip, tx *sql.Tx) (int64, error) {
	// Generate random ID
	tripID, err := util.GenerateRandomID()
	if err != nil {
		return 0, fmt.Errorf("failed to generate ID: %w", err)
	}

	query := `
		INSERT INTO trips (
			id, vehicle_id, driver_id, fleet_id,
			start_time, end_time, duration_seconds,
			distance_meters, max_speed_kmh, avg_speed_kmh,
			idle_time_seconds, ping_count,
			start_location, end_location, route
		)
		VALUES (
			$1, $2, $3, $4,
			$5, $6, $7,
			$8, $9, $10,
			$11, $12,
			ST_SetSRID(ST_GeomFromText($13), 4326),
			ST_SetSRID(ST_GeomFromText($14), 4326),
			ST_SetSRID(ST_GeomFromText($15), 4326)
		)
	`

	_, err = tx.Exec(
		query,
		tripID,
		trip.VehicleID,
		trip.DriverID,
		trip.FleetID,
		trip.StartTime,
		trip.EndTime,
		trip.DurationSeconds,
		trip.DistanceMeters,
		trip.MaxSpeedKmh,
		trip.AvgSpeedKmh,
		trip.IdleTimeSeconds,
		trip.PingCount,
		trip.StartLocation,
		trip.EndLocation,
		trip.Route,
	)

	if err != nil {
		return 0, fmt.Errorf("failed to create trip: %w", err)
	}

	return tripID, nil
}

// UpdateTrip updates an existing trip with new metrics
func (r *tripRepository) UpdateTrip(tripID int64, trip *models.Trip, tx *sql.Tx) error {
	query := `
		UPDATE trips
		SET
			end_time = $1,
			duration_seconds = $2,
			distance_meters = $3,
			max_speed_kmh = $4,
			avg_speed_kmh = $5,
			idle_time_seconds = $6,
			ping_count = $7,
			end_location = ST_SetSRID(ST_GeomFromText($8), 4326),
			route = ST_SetSRID(ST_GeomFromText($9), 4326),
			updated_at = NOW()
		WHERE id = $10
	`

	result, err := tx.Exec(
		query,
		trip.EndTime,
		trip.DurationSeconds,
		trip.DistanceMeters,
		trip.MaxSpeedKmh,
		trip.AvgSpeedKmh,
		trip.IdleTimeSeconds,
		trip.PingCount,
		trip.EndLocation,
		trip.Route,
		tripID,
	)

	if err != nil {
		return fmt.Errorf("failed to update trip %d: %w", tripID, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("trip %d not found", tripID)
	}

	return nil
}

// DeleteTrips deletes trips in a time range (for reprocessing mode)
func (r *tripRepository) DeleteTrips(startTime, endTime time.Time) error {
	query := `
		DELETE FROM trips
		WHERE start_time >= $1 AND end_time <= $2
	`

	result, err := r.db.Exec(query, startTime, endTime)
	if err != nil {
		return fmt.Errorf("failed to delete trips: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	// Log the number of trips deleted (this would be done by the caller with proper logging)
	_ = rowsAffected

	return nil
}
