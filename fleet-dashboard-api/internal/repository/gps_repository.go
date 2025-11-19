package repository

import (
	"context"
	"fmt"
	"time"

	"fleet-dashboard-api/internal/models"
)

// GPSRepository handles GPS ping-related database operations
type GPSRepository struct {
	db *Database
}

// NewGPSRepository creates a new GPSRepository instance
func NewGPSRepository(db *Database) *GPSRepository {
	return &GPSRepository{db: db}
}

// GetGPSPingsByDriverAndDateRange returns GPS pings for a driver within a date range
// Validates that the date range does not exceed 5 days
// Orders results by timestamp in ascending order (chronological)
// Requirements: 7.1, 7.2, 7.6, 7.8
func (r *GPSRepository) GetGPSPingsByDriverAndDateRange(ctx context.Context, driverID string, startDate, endDate time.Time) ([]*models.GPSPoint, error) {
	// Validate that end date is after start date (Requirement 7.8)
	if !endDate.After(startDate) {
		return nil, fmt.Errorf("end date must be after start date")
	}

	// Validate that date range does not exceed 5 days (Requirement 7.2)
	maxDuration := 5 * 24 * time.Hour
	if endDate.Sub(startDate) > maxDuration {
		return nil, fmt.Errorf("date range cannot exceed 5 days")
	}

	// Query GPS pings within the date range, ordered by timestamp ascending (Requirement 7.1, 7.6)
	query := `
		SELECT 
			latitude,
			longitude,
			timestamp
		FROM gps_pings
		WHERE user_id = $1 
			AND timestamp >= $2 
			AND timestamp <= $3
		ORDER BY timestamp ASC
	`

	rows, err := r.db.Pool.Query(ctx, query, driverID, startDate, endDate)
	if err != nil {
		return nil, fmt.Errorf("failed to query GPS pings: %w", err)
	}
	defer rows.Close()

	var gpsPoints []*models.GPSPoint
	for rows.Next() {
		var point models.GPSPoint
		err := rows.Scan(
			&point.Latitude,
			&point.Longitude,
			&point.Timestamp,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan GPS point: %w", err)
		}
		gpsPoints = append(gpsPoints, &point)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating GPS points: %w", err)
	}

	// Return empty slice if no GPS data exists (Requirement 7.7)
	if gpsPoints == nil {
		gpsPoints = []*models.GPSPoint{}
	}

	return gpsPoints, nil
}
