package repository

import (
	"context"
	"fmt"
	"time"

	"fleet-dashboard-api/internal/models"
)

// TripRepository handles trip-related database operations
type TripRepository struct {
	db *Database
}

// NewTripRepository creates a new TripRepository instance
func NewTripRepository(db *Database) *TripRepository {
	return &TripRepository{db: db}
}

// GetTripAggregates returns aggregated trip metrics for a fleet within a date range
func (r *TripRepository) GetTripAggregates(ctx context.Context, fleetID int64, startDate, endDate time.Time) (*models.TripAggregates, error) {
	query := `
		SELECT 
			COUNT(*) as trip_count,
			COALESCE(SUM(distance_meters) / 1000.0, 0) as total_distance_km,
			COALESCE(SUM(duration_seconds) / 3600.0, 0) as total_duration_hours,
			COALESCE(AVG(distance_meters) / 1000.0, 0) as avg_distance_km,
			COALESCE(AVG(duration_seconds) / 60.0, 0) as avg_duration_minutes,
			COALESCE(AVG(avg_speed_kmh), 0) as avg_speed_kmh,
			COALESCE(SUM(idle_time_seconds) / 3600.0, 0) as total_idle_hours
		FROM trips
		WHERE fleet_id = $1 AND end_time BETWEEN $2 AND $3
	`

	var agg models.TripAggregates
	err := r.db.Pool.QueryRow(ctx, query, fleetID, startDate, endDate).Scan(
		&agg.TripCount,
		&agg.TotalDistanceKm,
		&agg.TotalDurationHours,
		&agg.AvgDistanceKm,
		&agg.AvgDurationMinutes,
		&agg.AvgSpeedKmh,
		&agg.TotalIdleHours,
	)
	if err != nil {
		return nil, err
	}

	return &agg, nil
}

// GetTripByID returns detailed information about a specific trip
func (r *TripRepository) GetTripByID(ctx context.Context, tripID int64) (*models.Trip, error) {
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
		WHERE t.id = $1
	`

	var trip models.Trip
	err := r.db.Pool.QueryRow(ctx, query, tripID).Scan(
		&trip.ID,
		&trip.FleetID,
		&trip.VehicleID,
		&trip.DriverID,
		&trip.StartTime,
		&trip.EndTime,
		&trip.DistanceMeters,
		&trip.DurationSeconds,
		&trip.AvgSpeedKmh,
		&trip.MaxSpeedKmh,
		&trip.IdleTimeSeconds,
		&trip.StartLatitude,
		&trip.StartLongitude,
		&trip.EndLatitude,
		&trip.EndLongitude,
		&trip.VehicleName,
		&trip.DriverName,
	)
	if err != nil {
		return nil, err
	}

	return &trip, nil
}

// GetTripRoute returns the ordered GPS points for a trip
func (r *TripRepository) GetTripRoute(ctx context.Context, tripID int64) ([]models.GPSPoint, error) {
	query := `
		SELECT latitude, longitude, timestamp
		FROM gps_pings
		WHERE trip_id = $1
		ORDER BY timestamp ASC
	`

	rows, err := r.db.Pool.Query(ctx, query, tripID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var route []models.GPSPoint
	for rows.Next() {
		var point models.GPSPoint
		err := rows.Scan(&point.Latitude, &point.Longitude, &point.Timestamp)
		if err != nil {
			return nil, err
		}
		route = append(route, point)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return route, nil
}

// GetRecentTrips returns the most recent trips with optional filters
func (r *TripRepository) GetRecentTrips(ctx context.Context, fleetID int64, limit int, vehicleID, driverID *int64) ([]*models.Trip, error) {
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
		WHERE t.fleet_id = $1
	`

	args := []interface{}{fleetID}
	argPos := 2

	if vehicleID != nil {
		query += fmt.Sprintf(` AND t.vehicle_id = $%d`, argPos)
		args = append(args, *vehicleID)
		argPos++
	}

	if driverID != nil {
		query += fmt.Sprintf(` AND t.driver_id = $%d`, argPos)
		args = append(args, *driverID)
		argPos++
	}

	query += fmt.Sprintf(` ORDER BY t.end_time DESC LIMIT $%d`, argPos)
	args = append(args, limit)

	rows, err := r.db.Pool.Query(ctx, query, args...)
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
