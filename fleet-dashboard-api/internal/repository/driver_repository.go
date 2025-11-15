package repository

import (
	"context"
	"fmt"
	"time"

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

// GetDriverPerformanceMetrics returns performance metrics for all drivers in a fleet
// Supports dynamic sorting by trip_count, distance, avg_speed, max_speed, or idle_time
func (r *DriverRepository) GetDriverPerformanceMetrics(ctx context.Context, fleetID int64, startDate, endDate time.Time, sortBy, order string) ([]*models.DriverMetrics, error) {
	// Validate sortBy parameter
	validSortFields := map[string]string{
		"trip_count": "trip_count",
		"distance":   "total_distance_km",
		"avg_speed":  "avg_speed_kmh",
		"max_speed":  "max_speed_kmh",
		"idle_time":  "total_idle_hours",
	}

	sortField, ok := validSortFields[sortBy]
	if !ok {
		sortField = "trip_count" // default sort
	}

	// Validate order parameter
	if order != "asc" && order != "desc" {
		order = "desc" // default order
	}

	query := fmt.Sprintf(`
		SELECT 
			d.id as driver_id,
			d.name as driver_name,
			COUNT(t.id) as trip_count,
			COALESCE(SUM(t.distance_meters) / 1000.0, 0) as total_distance_km,
			COALESCE(AVG(t.avg_speed_kmh), 0) as avg_speed_kmh,
			COALESCE(MAX(t.max_speed_kmh), 0) as max_speed_kmh,
			COALESCE(SUM(t.idle_time_seconds) / 3600.0, 0) as total_idle_hours
		FROM drivers d
		LEFT JOIN trips t ON d.id = t.driver_id AND t.end_time BETWEEN $2 AND $3
		WHERE d.fleet_id = $1
		GROUP BY d.id, d.name
		ORDER BY %s %s
	`, sortField, order)

	rows, err := r.db.Pool.Query(ctx, query, fleetID, startDate, endDate)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var metrics []*models.DriverMetrics
	for rows.Next() {
		var m models.DriverMetrics
		err := rows.Scan(
			&m.DriverID,
			&m.DriverName,
			&m.TripCount,
			&m.TotalDistanceKm,
			&m.AvgSpeedKmh,
			&m.MaxSpeedKmh,
			&m.TotalIdleHours,
		)
		if err != nil {
			return nil, err
		}
		metrics = append(metrics, &m)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return metrics, nil
}
