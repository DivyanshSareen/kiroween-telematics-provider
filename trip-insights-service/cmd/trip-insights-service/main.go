package main

import (
	"fmt"
	"os"
	"time"

	"trip-insights-service/internal/calculator"
	"trip-insights-service/internal/config"
	"trip-insights-service/internal/logger"
	"trip-insights-service/internal/repository"
	"trip-insights-service/internal/service"

	"github.com/joho/godotenv"
)

func main() {
	// Load .env file if it exists (ignore error if file doesn't exist)
	_ = godotenv.Load()

	// Load configuration first to get log level
	cfg, err := config.LoadConfig()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load configuration: %v\n", err)
		os.Exit(1)
	}

	// Set up structured JSON logger with configurable log level
	logLevel := logger.ParseLogLevel(cfg.LogLevel)
	log := logger.NewLogger(logLevel, os.Stdout)

	// Log processing start with configuration parameters
	log.Info("Trip Insights Service starting", map[string]interface{}{
		"time_gap_threshold_minutes":   cfg.TimeGapThresholdMinutes,
		"stationary_distance_meters":   cfg.StationaryDistanceMeters,
		"stationary_duration_minutes":  cfg.StationaryDurationMinutes,
		"minimum_trip_distance_meters": cfg.MinimumTripDistanceMeters,
		"processing_window_minutes":    cfg.ProcessingWindowMinutes,
		"reprocess_mode":               cfg.ReprocessMode,
		"log_level":                    cfg.LogLevel,
	})

	// Initialize database connection
	log.Info("Connecting to database", nil)
	db, err := repository.NewDatabase(repository.DatabaseConfig{
		URL:             cfg.DatabaseURL,
		MaxOpenConns:    25,
		MaxIdleConns:    5,
		ConnMaxLifetime: 5 * time.Minute,
	})
	if err != nil {
		// Implement graceful error handling for database errors with appropriate exit codes
		log.Error("Failed to connect to database", err, nil)
		os.Exit(2) // Exit code 2 for database connection errors
	}
	defer db.Close()
	log.Info("Database connection established", nil)

	// Initialize repositories
	pingRepo := repository.NewGPSPingRepository(db)
	tripRepo := repository.NewTripRepository(db)

	// Initialize services
	metricsCalc := calculator.NewTripMetricsCalculator(cfg.StationaryDistanceMeters)
	tripDetector := service.NewTripDetector(cfg)
	tripBuilder := service.NewTripBuilder(tripRepo, pingRepo, metricsCalc, db, log)

	// Handle reprocessing mode if enabled
	if cfg.ReprocessMode {
		if err := handleReprocessing(cfg, pingRepo, tripRepo, log); err != nil {
			log.Error("Reprocessing failed", err, nil)
			os.Exit(3) // Exit code 3 for reprocessing errors
		}
	}

	// Run the orchestrator
	if err := runOrchestrator(cfg, pingRepo, tripDetector, tripBuilder, log); err != nil {
		log.Error("Processing failed", err, nil)
		os.Exit(4) // Exit code 4 for processing errors
	}

	log.Info("Trip Insights Service completed successfully", nil)
}

// handleReprocessing clears existing trip data and prepares for reprocessing
func handleReprocessing(
	cfg *config.Config,
	pingRepo repository.GPSPingRepository,
	tripRepo repository.TripRepository,
	log *logger.Logger,
) error {
	log.Info("Reprocessing mode enabled", nil)

	// Determine time range for reprocessing
	var startTime, endTime time.Time
	if cfg.ReprocessStartTime != nil {
		startTime = *cfg.ReprocessStartTime
		log.Info("Reprocessing start time specified", map[string]interface{}{
			"start_time": startTime.Format(time.RFC3339),
		})
	} else {
		// Default to very old date if no start time specified
		startTime = time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
		log.Info("No start time specified, using default", map[string]interface{}{
			"start_time": startTime.Format(time.RFC3339),
		})
	}

	if cfg.ReprocessEndTime != nil {
		endTime = *cfg.ReprocessEndTime
		log.Info("Reprocessing end time specified", map[string]interface{}{
			"end_time": endTime.Format(time.RFC3339),
		})
	} else {
		// Default to current time if no end time specified
		endTime = time.Now()
		log.Info("No end time specified, using current time", map[string]interface{}{
			"end_time": endTime.Format(time.RFC3339),
		})
	}

	// Validate time range
	if endTime.Before(startTime) {
		return fmt.Errorf("end time (%s) cannot be before start time (%s)", endTime.Format(time.RFC3339), startTime.Format(time.RFC3339))
	}

	// Clear trip_id assignments for pings FIRST (before deleting trips due to foreign key constraint)
	log.Info("Clearing trip assignments for pings", map[string]interface{}{
		"start_time": startTime.Format(time.RFC3339),
		"end_time":   endTime.Format(time.RFC3339),
	})
	if err := pingRepo.ClearTripAssignments(startTime, endTime); err != nil {
		return fmt.Errorf("failed to clear trip assignments: %w", err)
	}
	log.Info("Trip assignments cleared", nil)

	// Delete existing trip records in the specified time range
	log.Info("Deleting existing trips", map[string]interface{}{
		"start_time": startTime.Format(time.RFC3339),
		"end_time":   endTime.Format(time.RFC3339),
	})
	if err := tripRepo.DeleteTrips(startTime, endTime); err != nil {
		return fmt.Errorf("failed to delete trips: %w", err)
	}
	log.Info("Existing trips deleted", nil)

	return nil
}

// runOrchestrator coordinates the end-to-end processing flow
func runOrchestrator(
	cfg *config.Config,
	pingRepo repository.GPSPingRepository,
	tripDetector *service.TripDetector,
	tripBuilder *service.TripBuilder,
	log *logger.Logger,
) error {
	startTime := time.Now()
	log.Info("Starting trip processing", nil)

	// Calculate processing window cutoff time
	// In reprocessing mode, process all pings in time range (ignore processing window cutoff)
	var cutoffTime time.Time
	if cfg.ReprocessMode {
		// Use end time if specified, otherwise use current time
		if cfg.ReprocessEndTime != nil {
			cutoffTime = *cfg.ReprocessEndTime
		} else {
			cutoffTime = time.Now()
		}
		log.Info("Reprocessing mode: processing all pings", map[string]interface{}{
			"cutoff_time": cutoffTime.Format(time.RFC3339),
		})
	} else {
		// Normal mode: exclude recent pings within processing window to handle ongoing trips correctly
		// Pings with timestamp >= cutoffTime remain unassigned until the next run
		// This prevents prematurely closing trips when a vehicle is still active
		cutoffTime = time.Now().Add(-time.Duration(cfg.ProcessingWindowMinutes) * time.Minute)
		log.Info("Processing pings before cutoff time (recent pings excluded to handle ongoing trips)", map[string]interface{}{
			"cutoff_time":            cutoffTime.Format(time.RFC3339),
			"processing_window_mins": cfg.ProcessingWindowMinutes,
		})
	}

	// Query database for list of vehicles with unassigned pings before cutoff time
	vehicles, err := pingRepo.GetVehiclesWithUnassignedPings(cutoffTime)
	if err != nil {
		return fmt.Errorf("failed to get vehicles with unassigned pings: %w", err)
	}

	log.Info("Found vehicles with unassigned pings", map[string]interface{}{
		"vehicle_count": len(vehicles),
	})

	if len(vehicles) == 0 {
		log.Info("No vehicles to process", nil)
		return nil
	}

	// Track processing statistics
	var totalTripsCreated int
	var totalPingsAssigned int
	var vehiclesProcessed int
	var vehiclesFailed int

	// Process each vehicle sequentially to manage memory
	for _, vehicleID := range vehicles {
		tripsCreated, pingsAssigned, err := processVehicle(vehicleID, cutoffTime, pingRepo, tripDetector, tripBuilder, log)
		if err != nil {
			// Implement error handling that logs errors but continues processing remaining vehicles
			log.Error("Failed to process vehicle", err, map[string]interface{}{
				"vehicle_id": vehicleID,
			})
			vehiclesFailed++
			continue
		}

		vehiclesProcessed++
		totalTripsCreated += tripsCreated
		totalPingsAssigned += pingsAssigned
	}

	// Log processing completion with summary statistics
	duration := time.Since(startTime)
	log.Info("Processing complete", map[string]interface{}{
		"vehicles_processed": vehiclesProcessed,
		"vehicles_failed":    vehiclesFailed,
		"trips_created":      totalTripsCreated,
		"pings_assigned":     totalPingsAssigned,
		"duration_seconds":   duration.Seconds(),
	})

	return nil
}

// processVehicle processes a single vehicle: fetch unassigned pings, detect trips, build and save trips
func processVehicle(
	vehicleID int64,
	cutoffTime time.Time,
	pingRepo repository.GPSPingRepository,
	tripDetector *service.TripDetector,
	tripBuilder *service.TripBuilder,
	log *logger.Logger,
) (tripsCreated int, pingsAssigned int, err error) {
	// Fetch unassigned pings for vehicle
	pings, err := pingRepo.GetUnassignedPings(vehicleID, cutoffTime)
	if err != nil {
		return 0, 0, fmt.Errorf("failed to fetch unassigned pings: %w", err)
	}

	if len(pings) == 0 {
		return 0, 0, nil
	}

	// Log each vehicle processing with vehicle_id and ping count
	log.Info("Processing vehicle", map[string]interface{}{
		"vehicle_id": vehicleID,
		"ping_count": len(pings),
	})

	// Detect trips from the pings
	candidates, err := tripDetector.DetectTrips(pings)
	if err != nil {
		return 0, 0, fmt.Errorf("failed to detect trips: %w", err)
	}

	log.Debug("Detected trip candidates", map[string]interface{}{
		"vehicle_id":      vehicleID,
		"candidate_count": len(candidates),
	})

	// Build and save each trip
	for _, candidate := range candidates {
		if err := tripBuilder.BuildAndSaveTrip(candidate); err != nil {
			// Log error but continue with remaining trips
			log.Error("Failed to build trip", err, map[string]interface{}{
				"vehicle_id": vehicleID,
			})
			continue
		}

		tripsCreated++
		pingsAssigned += len(candidate.Pings)
	}

	return tripsCreated, pingsAssigned, nil
}
