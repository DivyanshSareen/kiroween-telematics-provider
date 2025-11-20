package repository

import (
	"context"
	"database/sql"
	"time"

	"fleet-dashboard-api/internal/models"
)

// VehicleRepository handles vehicle-related database operations
type VehicleRepository struct {
	db *Database
}

// NewVehicleRepository creates a new VehicleRepository instance
func NewVehicleRepository(db *Database) *VehicleRepository {
	return &VehicleRepository{db: db}
}

// ListVehicles returns a paginated list of vehicles with their basic information
// Filters by fleet_id to ensure data isolation
func (r *VehicleRepository) ListVehicles(ctx context.Context, fleetID int64, limit, offset int) ([]*models.Vehicle, int, error) {
	// First get the total count for pagination
	var totalCount int
	countQuery := `SELECT COUNT(*) FROM vehicles WHERE fleet_id = $1`
	err := r.db.Pool.QueryRow(ctx, countQuery, fleetID).Scan(&totalCount)
	if err != nil {
		return nil, 0, err
	}

	// Get the paginated vehicle list
	query := `
		SELECT 
			v.id,
			v.name,
			v.vin,
			v.make,
			v.model,
			v.year,
			u.full_name as driver_name
		FROM vehicles v
		LEFT JOIN users u ON v.user_id = u.id AND u.role = 'driver'
		WHERE v.fleet_id = $1
		ORDER BY v.name
		LIMIT $2 OFFSET $3
	`

	rows, err := r.db.Pool.Query(ctx, query, fleetID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var vehicles []*models.Vehicle
	for rows.Next() {
		var v models.Vehicle
		err := rows.Scan(
			&v.ID,
			&v.Name,
			&v.VIN,
			&v.Make,
			&v.Model,
			&v.Year,
			&v.DriverName,
		)
		if err != nil {
			return nil, 0, err
		}
		vehicles = append(vehicles, &v)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, err
	}

	return vehicles, totalCount, nil
}

// GetVehicles returns a paginated list of vehicles with their basic information (legacy method)
func (r *VehicleRepository) GetVehicles(ctx context.Context, fleetID int64, limit, offset int) ([]*models.VehicleSummary, error) {
	query := `
		SELECT 
			v.id,
			v.name,
			v.make,
			v.model,
			v.year,
			v.vin,
			d.name as driver_name,
			(
				SELECT MAX(t.end_time) 
				FROM trips t 
				WHERE t.vehicle_id = v.id
			) as last_trip_time
		FROM vehicles v
		LEFT JOIN drivers d ON v.driver_id = d.id
		WHERE v.fleet_id = $1
		ORDER BY v.name
		LIMIT $2 OFFSET $3
	`

	rows, err := r.db.Pool.Query(ctx, query, fleetID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var vehicles []*models.VehicleSummary
	for rows.Next() {
		var v models.VehicleSummary
		err := rows.Scan(
			&v.ID,
			&v.Name,
			&v.Make,
			&v.Model,
			&v.Year,
			&v.VIN,
			&v.DriverName,
			&v.LastTripTime,
		)
		if err != nil {
			return nil, err
		}
		vehicles = append(vehicles, &v)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return vehicles, nil
}

// GetVehicleByID returns detailed information about a specific vehicle
// Enhanced to include fleet filtering for data isolation
func (r *VehicleRepository) GetVehicleByID(ctx context.Context, vehicleID int64, fleetID int64) (*models.VehicleDetails, error) {
	query := `
		SELECT 
			v.id,
			v.name,
			v.vin,
			v.make,
			v.model,
			v.year,
			u.id as driver_id,
			u.full_name as driver_name,
			u.phone_number as driver_phone
		FROM vehicles v
		LEFT JOIN users u ON v.user_id = u.id AND u.role = 'driver'
		WHERE v.id = $1 AND v.fleet_id = $2
	`

	var v models.VehicleDetails
	var driverID sql.NullString
	var driverName sql.NullString
	var driverPhone sql.NullString

	err := r.db.Pool.QueryRow(ctx, query, vehicleID, fleetID).Scan(
		&v.ID,
		&v.Name,
		&v.VIN,
		&v.Make,
		&v.Model,
		&v.Year,
		&driverID,
		&driverName,
		&driverPhone,
	)
	if err != nil {
		return nil, err
	}

	// Handle nullable driver fields
	if driverID.Valid {
		v.DriverID = &driverID.String
	}
	if driverName.Valid {
		v.DriverName = &driverName.String
	}
	if driverPhone.Valid {
		v.DriverPhone = &driverPhone.String
	}

	return &v, nil
}

// GetVehicleByIDLegacy returns detailed information about a specific vehicle (legacy method)
func (r *VehicleRepository) GetVehicleByIDLegacy(ctx context.Context, vehicleID int64) (*models.VehicleSummary, error) {
	query := `
		SELECT 
			v.id,
			v.name,
			v.make,
			v.model,
			v.year,
			v.vin,
			d.name as driver_name,
			(
				SELECT MAX(t.end_time) 
				FROM trips t 
				WHERE t.vehicle_id = v.id
			) as last_trip_time
		FROM vehicles v
		LEFT JOIN drivers d ON v.driver_id = d.id
		WHERE v.id = $1
	`

	var v models.VehicleSummary
	err := r.db.Pool.QueryRow(ctx, query, vehicleID).Scan(
		&v.ID,
		&v.Name,
		&v.Make,
		&v.Model,
		&v.Year,
		&v.VIN,
		&v.DriverName,
		&v.LastTripTime,
	)
	if err != nil {
		return nil, err
	}

	return &v, nil
}

// GetVehicleTripHistory returns the trip history for a vehicle within a date range
func (r *VehicleRepository) GetVehicleTripHistory(ctx context.Context, vehicleID int64, startDate, endDate time.Time) ([]*models.Trip, error) {
	query := `
		SELECT 
			t.id,
			t.fleet_id,
			t.vehicle_id,
			t.driver_id,
			t.start_time,
			t.end_time,
			t.distance_meters,
			t.duration_seconds,
			t.avg_speed_kmh,
			t.max_speed_kmh,
			t.idle_time_seconds,
			ST_Y(t.start_location::geometry) as start_latitude,
			ST_X(t.start_location::geometry) as start_longitude,
			ST_Y(t.end_location::geometry) as end_latitude,
			ST_X(t.end_location::geometry) as end_longitude,
			v.name as vehicle_name,
			d.name as driver_name
		FROM trips t
		JOIN vehicles v ON t.vehicle_id = v.id
		JOIN drivers d ON t.driver_id = d.id
		WHERE t.vehicle_id = $1 AND t.end_time BETWEEN $2 AND $3
		ORDER BY t.end_time DESC
	`

	rows, err := r.db.Pool.Query(ctx, query, vehicleID, startDate, endDate)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var trips []*models.Trip
	for rows.Next() {
		var t models.Trip
		err := rows.Scan(
			&t.ID,
			&t.FleetID,
			&t.VehicleID,
			&t.DriverID,
			&t.StartTime,
			&t.EndTime,
			&t.DistanceMeters,
			&t.DurationSeconds,
			&t.AvgSpeedKmh,
			&t.MaxSpeedKmh,
			&t.IdleTimeSeconds,
			&t.StartLatitude,
			&t.StartLongitude,
			&t.EndLatitude,
			&t.EndLongitude,
			&t.VehicleName,
			&t.DriverName,
		)
		if err != nil {
			return nil, err
		}
		trips = append(trips, &t)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return trips, nil
}

// GetVehicleTripCount returns the total number of trips for a specific vehicle
func (r *VehicleRepository) GetVehicleTripCount(ctx context.Context, vehicleID int64) (int, error) {
	var count int
	query := `SELECT COUNT(*) FROM trips WHERE vehicle_id = $1`

	err := r.db.Pool.QueryRow(ctx, query, vehicleID).Scan(&count)
	if err != nil {
		return 0, err
	}

	return count, nil
}

// GetVehicleLastLocation returns the most recent GPS location for a vehicle
func (r *VehicleRepository) GetVehicleLastLocation(ctx context.Context, vehicleID int64) (*models.GPSPoint, error) {
	query := `
		SELECT latitude, longitude, timestamp
		FROM gps_pings
		WHERE vehicle_id = $1
		ORDER BY timestamp DESC
		LIMIT 1
	`

	var gpsPoint models.GPSPoint
	err := r.db.Pool.QueryRow(ctx, query, vehicleID).Scan(
		&gpsPoint.Latitude,
		&gpsPoint.Longitude,
		&gpsPoint.Timestamp,
	)
	if err != nil {
		// Return nil if no GPS data exists (not an error) - matches driver behavior
		return nil, nil
	}

	return &gpsPoint, nil
}

// GetVehicleCount returns the total number of vehicles in a fleet
func (r *VehicleRepository) GetVehicleCount(ctx context.Context, fleetID int64) (int, error) {
	var count int
	query := `SELECT COUNT(*) FROM vehicles WHERE fleet_id = $1`

	err := r.db.Pool.QueryRow(ctx, query, fleetID).Scan(&count)
	if err != nil {
		return 0, err
	}

	return count, nil
}
