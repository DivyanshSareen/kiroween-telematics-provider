package repository

import (
	"database/sql"
	"fmt"

	"vehicle-telematics-api/internal/models"
	"vehicle-telematics-api/internal/util"
)

// GPSRepository defines the interface for GPS data operations
type GPSRepository interface {
	InsertGPSPing(ping *models.GPSPing) (int64, error)
	HealthCheck() error
	Close() error
}

// postgresGPSRepository implements GPSRepository for PostgreSQL
type postgresGPSRepository struct {
	db *sql.DB
}

// NewGPSRepository creates a new GPS repository instance
func NewGPSRepository(db *sql.DB) GPSRepository {
	return &postgresGPSRepository{
		db: db,
	}
}

// InsertGPSPing inserts a new GPS ping record and returns the generated ID
func (r *postgresGPSRepository) InsertGPSPing(ping *models.GPSPing) (int64, error) {
	// Generate random ID
	id, err := util.GenerateRandomID()
	if err != nil {
		return 0, fmt.Errorf("failed to generate ID: %w", err)
	}

	query := `
		INSERT INTO gps_pings (id, vehicle_id, driver_id, latitude, longitude, timestamp)
		VALUES ($1, $2, $3, $4, $5, $6)
	`

	_, err = r.db.Exec(
		query,
		id,
		ping.VehicleID,
		ping.DriverID,
		ping.Latitude,
		ping.Longitude,
		ping.Timestamp,
	)

	if err != nil {
		return 0, fmt.Errorf("failed to insert GPS ping: %w", err)
	}

	return id, nil
}

// HealthCheck verifies the database connection is alive
func (r *postgresGPSRepository) HealthCheck() error {
	err := r.db.Ping()
	if err != nil {
		return fmt.Errorf("database health check failed: %w", err)
	}
	return nil
}

// Close closes the database connection
func (r *postgresGPSRepository) Close() error {
	if r.db != nil {
		return r.db.Close()
	}
	return nil
}
