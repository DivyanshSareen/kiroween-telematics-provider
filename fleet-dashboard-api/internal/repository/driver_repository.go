package repository

import (
	"context"
	"fmt"

	"fleet-dashboard-api/internal/models"
)

// DriverRepository handles driver-related database operations
type DriverRepository struct {
	db *Database
}

// NewDriverRepository creates a new DriverRepository instance
func NewDriverRepository(db *Database) *DriverRepository {
	return &DriverRepository{db: db}
}

// ListDrivers returns a paginated list of drivers with their basic information
// Filters by fleet_id to ensure data isolation
func (r *DriverRepository) ListDrivers(ctx context.Context, fleetID int64, limit, offset int) ([]*models.Driver, int, error) {
	// Query to get paginated drivers
	query := `
		SELECT 
			u.id,
			u.full_name,
			u.phone_number,
			u.vehicle_id,
			u.is_active
		FROM users u
		WHERE u.fleet_id = $1 AND u.role = 'driver'
		ORDER BY u.full_name
		LIMIT $2 OFFSET $3
	`

	rows, err := r.db.Pool.Query(ctx, query, fleetID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query drivers: %w", err)
	}
	defer rows.Close()

	var drivers []*models.Driver
	for rows.Next() {
		var d models.Driver
		err := rows.Scan(
			&d.ID,
			&d.Name,
			&d.PhoneNumber,
			&d.VehicleID,
			&d.IsActive,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan driver: %w", err)
		}
		drivers = append(drivers, &d)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("error iterating drivers: %w", err)
	}

	// Get total count for pagination metadata
	var totalCount int
	countQuery := `SELECT COUNT(*) FROM users WHERE fleet_id = $1 AND role = 'driver'`
	err = r.db.Pool.QueryRow(ctx, countQuery, fleetID).Scan(&totalCount)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count drivers: %w", err)
	}

	return drivers, totalCount, nil
}

// GetDriverByID returns detailed information about a specific driver
// Filters by fleet_id to ensure data isolation
func (r *DriverRepository) GetDriverByID(ctx context.Context, driverID string, fleetID int64) (*models.Driver, error) {
	query := `
		SELECT 
			u.id,
			u.full_name,
			u.phone_number,
			u.vehicle_id,
			u.is_active
		FROM users u
		WHERE u.id = $1 AND u.fleet_id = $2 AND u.role = 'driver'
	`

	var d models.Driver
	err := r.db.Pool.QueryRow(ctx, query, driverID, fleetID).Scan(
		&d.ID,
		&d.Name,
		&d.PhoneNumber,
		&d.VehicleID,
		&d.IsActive,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get driver: %w", err)
	}

	return &d, nil
}

// GetDriverTripCount returns the total number of trips for a driver
func (r *DriverRepository) GetDriverTripCount(ctx context.Context, driverID string) (int, error) {
	var count int
	query := `SELECT COUNT(*) FROM trips WHERE user_id = $1`

	err := r.db.Pool.QueryRow(ctx, query, driverID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count driver trips: %w", err)
	}

	return count, nil
}

// GetDriverLastLocation returns the most recent GPS location for a driver
func (r *DriverRepository) GetDriverLastLocation(ctx context.Context, driverID string) (*models.GPSPoint, error) {
	query := `
		SELECT 
			latitude,
			longitude,
			timestamp
		FROM gps_pings
		WHERE user_id = $1
		ORDER BY timestamp DESC
		LIMIT 1
	`

	var gps models.GPSPoint
	err := r.db.Pool.QueryRow(ctx, query, driverID).Scan(
		&gps.Latitude,
		&gps.Longitude,
		&gps.Timestamp,
	)
	if err != nil {
		// Return nil if no GPS data exists (not an error)
		return nil, nil
	}

	return &gps, nil
}

// GetVehicleName returns the name of a vehicle by its ID
func (r *DriverRepository) GetVehicleName(ctx context.Context, vehicleID int64) (*string, error) {
	var name string
	query := `SELECT name FROM vehicles WHERE id = $1`

	err := r.db.Pool.QueryRow(ctx, query, vehicleID).Scan(&name)
	if err != nil {
		// Return nil if vehicle not found (not an error)
		return nil, nil
	}

	return &name, nil
}
