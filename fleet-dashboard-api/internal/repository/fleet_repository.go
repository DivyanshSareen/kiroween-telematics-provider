package repository

import (
	"context"
	"time"
)

// FleetRepository handles fleet-related database operations
type FleetRepository struct {
	db *Database
}

// NewFleetRepository creates a new FleetRepository instance
func NewFleetRepository(db *Database) *FleetRepository {
	return &FleetRepository{db: db}
}

// GetTotalVehicleCount returns the total number of vehicles in a fleet
func (r *FleetRepository) GetTotalVehicleCount(ctx context.Context, fleetID int64) (int, error) {
	var count int
	query := `SELECT COUNT(*) FROM vehicles WHERE fleet_id = $1`

	err := r.db.Pool.QueryRow(ctx, query, fleetID).Scan(&count)
	if err != nil {
		return 0, err
	}

	return count, nil
}

// GetActiveVehicleCount returns the count of vehicles that completed trips since the given time
func (r *FleetRepository) GetActiveVehicleCount(ctx context.Context, fleetID int64, since time.Time) (int, error) {
	var count int
	query := `
		SELECT COUNT(DISTINCT vehicle_id) 
		FROM trips 
		WHERE fleet_id = $1 AND end_time >= $2
	`

	err := r.db.Pool.QueryRow(ctx, query, fleetID, since).Scan(&count)
	if err != nil {
		return 0, err
	}

	return count, nil
}

// GetInactiveVehicleCount returns the count of vehicles with no trip activity since the given time
func (r *FleetRepository) GetInactiveVehicleCount(ctx context.Context, fleetID int64, since time.Time) (int, error) {
	var count int
	query := `
		SELECT COUNT(*) 
		FROM vehicles v
		WHERE v.fleet_id = $1 
		AND NOT EXISTS (
			SELECT 1 FROM trips t 
			WHERE t.vehicle_id = v.id 
			AND t.end_time >= $2
		)
	`

	err := r.db.Pool.QueryRow(ctx, query, fleetID, since).Scan(&count)
	if err != nil {
		return 0, err
	}

	return count, nil
}

// GetActiveDriverCount returns the count of drivers who completed trips since the given time
func (r *FleetRepository) GetActiveDriverCount(ctx context.Context, fleetID int64, since time.Time) (int, error) {
	var count int
	query := `
		SELECT COUNT(DISTINCT driver_id) 
		FROM trips 
		WHERE fleet_id = $1 AND end_time >= $2
	`

	err := r.db.Pool.QueryRow(ctx, query, fleetID, since).Scan(&count)
	if err != nil {
		return 0, err
	}

	return count, nil
}

// GetTripCount returns the total number of trips for a fleet within a date range
func (r *FleetRepository) GetTripCount(ctx context.Context, fleetID int64, startDate, endDate time.Time) (int, error) {
	var count int
	query := `
		SELECT COUNT(*) 
		FROM trips 
		WHERE fleet_id = $1 AND end_time BETWEEN $2 AND $3
	`

	err := r.db.Pool.QueryRow(ctx, query, fleetID, startDate, endDate).Scan(&count)
	if err != nil {
		return 0, err
	}

	return count, nil
}
