package repository

import (
	"context"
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

// GetVehicles returns a paginated list of vehicles with their basic information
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
func (r *VehicleRepository) GetVehicleByID(ctx context.Context, vehicleID int64) (*models.VehicleSummary, error) {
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
