package service

import (
	"database/sql"
	"fmt"

	"trip-insights-service/internal/calculator"
	"trip-insights-service/internal/logger"
	"trip-insights-service/internal/models"
	"trip-insights-service/internal/repository"
)

// TripBuilder orchestrates trip creation with database transactions
type TripBuilder struct {
	tripRepo    repository.TripRepository
	pingRepo    repository.GPSPingRepository
	metricsCalc *calculator.TripMetricsCalculator
	db          *sql.DB
	logger      *logger.Logger
}

// NewTripBuilder creates a new TripBuilder instance
func NewTripBuilder(
	tripRepo repository.TripRepository,
	pingRepo repository.GPSPingRepository,
	metricsCalc *calculator.TripMetricsCalculator,
	db *sql.DB,
	log *logger.Logger,
) *TripBuilder {
	return &TripBuilder{
		tripRepo:    tripRepo,
		pingRepo:    pingRepo,
		metricsCalc: metricsCalc,
		db:          db,
		logger:      log,
	}
}

// BuildAndSaveTrip creates a trip from a candidate and saves it to the database
// All operations are performed within a transaction to ensure atomicity
func (b *TripBuilder) BuildAndSaveTrip(candidate TripCandidate) error {
	// Begin transaction before any database operations
	tx, err := b.db.Begin()
	if err != nil {
		b.logger.Error("Failed to begin transaction", err, map[string]interface{}{
			"vehicle_id": candidate.VehicleID,
			"ping_count": len(candidate.Pings),
		})
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback() // Rollback if not committed

	// Calculate trip metrics using metrics calculator
	metrics, err := b.metricsCalc.CalculateMetrics(candidate.Pings)
	if err != nil {
		b.logger.Error("Failed to calculate metrics", err, map[string]interface{}{
			"vehicle_id": candidate.VehicleID,
			"ping_count": len(candidate.Pings),
		})
		return fmt.Errorf("failed to calculate metrics for vehicle %d: %w", candidate.VehicleID, err)
	}

	// Lookup fleet_id for the vehicle
	fleetID, err := b.tripRepo.GetFleetIDForVehicle(candidate.VehicleID)
	if err != nil {
		b.logger.Error("Failed to lookup fleet_id", err, map[string]interface{}{
			"vehicle_id": candidate.VehicleID,
			"ping_count": len(candidate.Pings),
		})
		return fmt.Errorf("failed to lookup fleet_id for vehicle %d: %w", candidate.VehicleID, err)
	}

	// Build trip record from candidate and metrics
	trip := &models.Trip{
		VehicleID:       candidate.VehicleID,
		DriverID:        candidate.DriverID,
		FleetID:         fleetID,
		StartTime:       candidate.StartTime,
		EndTime:         candidate.EndTime,
		DurationSeconds: metrics.DurationSeconds,
		DistanceMeters:  metrics.DistanceMeters,
		MaxSpeedKmh:     metrics.MaxSpeedKmh,
		AvgSpeedKmh:     metrics.AvgSpeedKmh,
		IdleTimeSeconds: metrics.IdleTimeSeconds,
		PingCount:       metrics.PingCount,
		StartLocation:   metrics.StartLocation,
		EndLocation:     metrics.EndLocation,
		Route:           metrics.Route,
	}

	// Create trip record in database within transaction
	tripID, err := b.tripRepo.CreateTrip(trip, tx)
	if err != nil {
		b.logger.Error("Failed to create trip", err, map[string]interface{}{
			"vehicle_id": candidate.VehicleID,
			"ping_count": len(candidate.Pings),
		})
		return fmt.Errorf("failed to create trip for vehicle %d: %w", candidate.VehicleID, err)
	}

	// Extract ping IDs from candidate
	pingIDs := make([]int64, len(candidate.Pings))
	for i, ping := range candidate.Pings {
		pingIDs[i] = ping.ID
	}

	// Update all ping records with trip_id within same transaction
	err = b.pingRepo.AssignPingsToTrip(pingIDs, tripID, tx)
	if err != nil {
		b.logger.Error("Failed to assign pings to trip", err, map[string]interface{}{
			"vehicle_id": candidate.VehicleID,
			"trip_id":    tripID,
			"ping_count": len(candidate.Pings),
		})
		return fmt.Errorf("failed to assign pings to trip %d: %w", tripID, err)
	}

	// Commit transaction on success
	if err := tx.Commit(); err != nil {
		b.logger.Error("Failed to commit transaction", err, map[string]interface{}{
			"vehicle_id": candidate.VehicleID,
			"trip_id":    tripID,
			"ping_count": len(candidate.Pings),
		})
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	// Log each trip creation with trip_id and metrics summary
	b.logger.Info("Trip created successfully", map[string]interface{}{
		"trip_id":           tripID,
		"vehicle_id":        candidate.VehicleID,
		"driver_id":         candidate.DriverID,
		"fleet_id":          fleetID,
		"ping_count":        len(candidate.Pings),
		"distance_meters":   metrics.DistanceMeters,
		"duration_seconds":  metrics.DurationSeconds,
		"avg_speed_kmh":     metrics.AvgSpeedKmh,
		"max_speed_kmh":     metrics.MaxSpeedKmh,
		"idle_time_seconds": metrics.IdleTimeSeconds,
	})

	return nil
}
