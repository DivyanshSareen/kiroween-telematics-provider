package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"

	"vehicle-telematics-api/internal/models"
	"vehicle-telematics-api/internal/util"
)

// GPSRepository defines the interface for GPS data operations
type GPSRepository interface {
	InsertGPSPing(ping *models.GPSPing) (int64, error)
	InsertGPSPingBatch(pings []*models.GPSPing) ([]int64, error)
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

// InsertGPSPingBatch inserts multiple GPS pings using COPY FROM for optimal performance
// All inserts are wrapped in a transaction for atomicity (all-or-nothing)
func (r *postgresGPSRepository) InsertGPSPingBatch(pings []*models.GPSPing) ([]int64, error) {
	if len(pings) == 0 {
		return nil, fmt.Errorf("cannot insert empty batch")
	}

	ctx := context.Background()

	// Get underlying pgx connection from database/sql
	conn, err := r.db.Conn(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get connection: %w", err)
	}
	defer conn.Close()

	var ids []int64
	err = conn.Raw(func(driverConn interface{}) error {
		// Cast to pgx connection
		pgxConn := driverConn.(*stdlib.Conn).Conn()

		// Start transaction for atomicity
		tx, err := pgxConn.Begin(ctx)
		if err != nil {
			return fmt.Errorf("failed to begin transaction: %w", err)
		}
		defer tx.Rollback(ctx) // Auto-rollback if commit doesn't happen

		// Pre-generate all IDs
		ids = make([]int64, len(pings))
		for i := range pings {
			id, err := util.GenerateRandomID()
			if err != nil {
				return fmt.Errorf("failed to generate ID for ping %d: %w", i, err)
			}
			ids[i] = id
		}

		// Prepare rows for COPY FROM
		rows := make([][]interface{}, len(pings))
		for i, ping := range pings {
			rows[i] = []interface{}{
				ids[i],
				ping.VehicleID,
				ping.DriverID,
				ping.Latitude,
				ping.Longitude,
				ping.Timestamp,
			}
		}

		// Use COPY FROM for bulk insert
		copyCount, err := tx.CopyFrom(
			ctx,
			pgx.Identifier{"gps_pings"},
			[]string{"id", "vehicle_id", "driver_id", "latitude", "longitude", "timestamp"},
			pgx.CopyFromRows(rows),
		)
		if err != nil {
			return fmt.Errorf("failed to copy GPS pings: %w", err)
		}

		if copyCount != int64(len(pings)) {
			return fmt.Errorf("expected to insert %d pings, but inserted %d", len(pings), copyCount)
		}

		// Commit transaction
		if err := tx.Commit(ctx); err != nil {
			return fmt.Errorf("failed to commit transaction: %w", err)
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return ids, nil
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
