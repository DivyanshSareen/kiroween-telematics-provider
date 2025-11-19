package repository

import (
	"database/sql"
	"fmt"
	"time"

	"trip-insights-service/internal/models"

	"github.com/lib/pq"
)

// GPSPingRepository defines the interface for GPS ping data access
type GPSPingRepository interface {
	// GetVehiclesWithUnassignedPings returns a list of vehicle IDs that have unassigned pings before the cutoff time
	GetVehiclesWithUnassignedPings(excludeAfter time.Time) ([]int64, error)

	// GetUnassignedPings fetches unassigned pings for a specific vehicle, ordered by timestamp
	GetUnassignedPings(vehicleID int64, excludeAfter time.Time) ([]models.GPSPing, error)

	// AssignPingsToTrip updates trip_id for a batch of pings within a transaction
	AssignPingsToTrip(pingIDs []int64, tripID int64, tx *sql.Tx) error

	// ClearTripAssignments clears trip assignments for reprocessing mode
	ClearTripAssignments(startTime, endTime time.Time) error

	// UnassignPingsInTimeRange clears trip assignments and returns the count
	UnassignPingsInTimeRange(startTime, endTime time.Time) (int, error)
}

// gpsPingRepository is the concrete implementation of GPSPingRepository
type gpsPingRepository struct {
	db *sql.DB
}

// NewGPSPingRepository creates a new GPS ping repository
func NewGPSPingRepository(db *sql.DB) GPSPingRepository {
	return &gpsPingRepository{db: db}
}

// GetVehiclesWithUnassignedPings returns a list of vehicle IDs that have unassigned pings before the cutoff time
func (r *gpsPingRepository) GetVehiclesWithUnassignedPings(excludeAfter time.Time) ([]int64, error) {
	query := `
		SELECT DISTINCT vehicle_id
		FROM gps_pings
		WHERE trip_id IS NULL
		  AND timestamp < $1
		ORDER BY vehicle_id
	`

	rows, err := r.db.Query(query, excludeAfter)
	if err != nil {
		return nil, fmt.Errorf("failed to query vehicles with unassigned pings: %w", err)
	}
	defer rows.Close()

	var vehicleIDs []int64
	for rows.Next() {
		var vehicleID int64
		if err := rows.Scan(&vehicleID); err != nil {
			return nil, fmt.Errorf("failed to scan vehicle ID: %w", err)
		}
		vehicleIDs = append(vehicleIDs, vehicleID)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating vehicle rows: %w", err)
	}

	return vehicleIDs, nil
}

// GetUnassignedPings fetches unassigned pings for a specific vehicle, ordered by timestamp
// The excludeAfter parameter ensures that recent pings (within the processing window) are excluded
// to prevent prematurely closing ongoing trips. Pings with timestamp >= excludeAfter remain unassigned
// until the next processing run when enough time has passed to determine if the trip has ended.
func (r *gpsPingRepository) GetUnassignedPings(vehicleID int64, excludeAfter time.Time) ([]models.GPSPing, error) {
	query := `
		SELECT id, vehicle_id, user_id, latitude, longitude, timestamp, trip_id, created_at
		FROM gps_pings
		WHERE vehicle_id = $1
		  AND trip_id IS NULL
		  AND timestamp < $2
		ORDER BY timestamp ASC
	`

	rows, err := r.db.Query(query, vehicleID, excludeAfter)
	if err != nil {
		return nil, fmt.Errorf("failed to query unassigned pings for vehicle %d: %w", vehicleID, err)
	}
	defer rows.Close()

	var pings []models.GPSPing
	for rows.Next() {
		var ping models.GPSPing
		if err := rows.Scan(
			&ping.ID,
			&ping.VehicleID,
			&ping.UserID,
			&ping.Latitude,
			&ping.Longitude,
			&ping.Timestamp,
			&ping.TripID,
			&ping.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan GPS ping: %w", err)
		}
		pings = append(pings, ping)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating ping rows: %w", err)
	}

	return pings, nil
}

// AssignPingsToTrip updates trip_id for a batch of pings within a transaction
func (r *gpsPingRepository) AssignPingsToTrip(pingIDs []int64, tripID int64, tx *sql.Tx) error {
	if len(pingIDs) == 0 {
		return nil
	}

	query := `
		UPDATE gps_pings
		SET trip_id = $1
		WHERE id = ANY($2)
	`

	result, err := tx.Exec(query, tripID, pq.Array(pingIDs))
	if err != nil {
		return fmt.Errorf("failed to assign pings to trip %d: %w", tripID, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected != int64(len(pingIDs)) {
		return fmt.Errorf("expected to update %d pings, but updated %d", len(pingIDs), rowsAffected)
	}

	return nil
}

// ClearTripAssignments clears trip assignments for reprocessing mode
func (r *gpsPingRepository) ClearTripAssignments(startTime, endTime time.Time) error {
	query := `
		UPDATE gps_pings
		SET trip_id = NULL
		WHERE timestamp BETWEEN $1 AND $2
	`

	result, err := r.db.Exec(query, startTime, endTime)
	if err != nil {
		return fmt.Errorf("failed to clear trip assignments: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	// Log the number of pings cleared (this would be done by the caller with proper logging)
	_ = rowsAffected

	return nil
}

// UnassignPingsInTimeRange clears trip assignments and returns the count
func (r *gpsPingRepository) UnassignPingsInTimeRange(startTime, endTime time.Time) (int, error) {
	query := `
		UPDATE gps_pings
		SET trip_id = NULL
		WHERE timestamp BETWEEN $1 AND $2
	`

	result, err := r.db.Exec(query, startTime, endTime)
	if err != nil {
		return 0, fmt.Errorf("failed to unassign pings: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("failed to get rows affected: %w", err)
	}

	return int(rowsAffected), nil
}
