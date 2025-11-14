# Implementation Plan

- [x] 1. Set up project structure and core models
  - Create directory structure: `cmd/trip-insights-service/`, `internal/config/`, `internal/models/`, `internal/repository/`, `internal/service/`, `internal/calculator/`
  - Define GPS ping model with all required fields (id, vehicle_id, driver_id, latitude, longitude, timestamp, trip_id)
  - Define trip model with all database fields (id, vehicle_id, driver_id, fleet_id, timestamps, metrics, geometry fields)
  - Define configuration model with all threshold parameters and database connection settings
  - _Requirements: 5.1, 5.2_

- [x] 2. Implement configuration management
  - Create configuration loader that reads from environment variables
  - Implement validation for all configuration parameters (thresholds must be positive, database URL required)
  - Set default values: time_gap=15min, stationary_distance=50m, stationary_duration=10min, processing_window=15min
  - Add CLI flag parsing for reprocessing mode with optional start/end time parameters
  - _Requirements: 5.2, 8.1, 8.3, 8.4_

- [ ] 3. Implement database connection and GPS ping repository
  - Create database connection manager with connection pooling
  - Implement GetVehiclesWithUnassignedPings query with timestamp filter
  - Implement GetUnassignedPings query for specific vehicle ordered by timestamp
  - Implement AssignPingsToTrip update operation within transaction context
  - Implement ClearTripAssignments for reprocessing mode
  - _Requirements: 1.1, 6.1, 8.1_

- [ ] 4. Implement trip repository
  - Create GetFleetIDForVehicle query to lookup fleet_id from vehicles table
  - Implement CreateTrip insert operation with PostGIS geometry fields (POINT for locations, LINESTRING for route)
  - Implement UpdateTrip operation for extending existing trips with new metrics
  - Implement DeleteTrips operation for reprocessing mode with time range filter
  - Use prepared statements for all database operations
  - _Requirements: 1.2, 6.1, 7.3, 7.4, 8.2_

- [ ] 5. Implement geospatial calculations
  - Implement Haversine formula for distance calculation between two GPS coordinates
  - Create helper function to convert degrees to radians
  - Implement speed calculation from distance and time duration (convert to km/h)
  - Create PostGIS WKT formatter for POINT geometry (format: "POINT(lon lat)")
  - Create PostGIS WKT formatter for LINESTRING geometry from array of coordinates
  - _Requirements: 2.1, 2.3, 2.4, 3.1, 3.2, 3.5_

- [ ] 6. Implement trip metrics calculator
  - Calculate total distance by summing Haversine distances between consecutive pings
  - Calculate duration in seconds from first to last ping timestamp
  - Calculate average speed as total distance divided by total duration
  - Calculate maximum speed by finding max speed between any consecutive ping pair
  - Implement idle time detection by identifying periods where distance < stationary threshold and accumulating time
  - Count total pings in trip
  - Extract start and end locations from first and last pings
  - Build route geometry from all ping coordinates in chronological order
  - _Requirements: 2.1, 2.2, 2.3, 2.4, 2.5, 3.1, 3.2, 3.3, 3.4, 3.5, 4.1, 4.2, 4.3, 4.4_

- [ ] 7. Implement trip detection service
  - Create trip detector that processes array of GPS pings in chronological order
  - Implement time gap detection: start new trip when gap > time_gap_threshold
  - Implement stationary detection: track consecutive stationary pings and end trip when duration > stationary_duration_threshold
  - Group consecutive pings into trip candidates with vehicle_id, driver_id, and ping array
  - Filter out trip candidates with fewer than 2 pings
  - Filter out trip candidates with total distance < minimum_trip_distance
  - _Requirements: 1.2, 1.3, 1.5, 2.1_

- [ ] 8. Implement trip builder service with transaction management
  - Create trip builder that orchestrates trip creation with database transactions
  - Begin transaction before any database operations
  - Calculate trip metrics using metrics calculator
  - Lookup fleet_id for the vehicle
  - Create trip record in database within transaction
  - Update all ping records with trip_id within same transaction
  - Commit transaction on success, rollback on any error
  - Log errors with full context (vehicle_id, ping count, error details)
  - _Requirements: 1.4, 6.1, 6.2, 6.3, 6.4_

- [ ] 9. Implement main processing orchestrator
  - Calculate processing window cutoff time (current time - processing_window_minutes)
  - Query database for list of vehicles with unassigned pings before cutoff time
  - Process each vehicle sequentially to manage memory
  - For each vehicle: fetch unassigned pings, detect trips, build and save trips
  - Implement error handling that logs errors but continues processing remaining vehicles
  - Log processing summary: total vehicles processed, trips created, pings assigned, duration
  - _Requirements: 1.1, 5.3, 5.5, 7.1, 7.2_

- [ ] 10. Implement reprocessing mode
  - Add reprocessing flag check in main orchestrator
  - When enabled, clear trip_id assignments for pings in specified time range
  - Delete existing trip records in specified time range
  - Process all pings in time range (ignore processing window cutoff)
  - Support optional start_time and end_time parameters, default to all unassigned pings
  - _Requirements: 8.1, 8.2, 8.3, 8.4_

- [ ] 11. Implement logging and error handling
  - Set up structured JSON logging with configurable log level
  - Log processing start with configuration parameters
  - Log each vehicle processing with vehicle_id and ping count
  - Log each trip creation with trip_id and metrics summary
  - Log processing completion with summary statistics
  - Log all errors with ERROR level including full context and stack traces
  - Implement graceful error handling for database errors with appropriate exit codes
  - _Requirements: 5.3, 5.4_

- [ ] 12. Create main entry point and build configuration
  - Implement main.go that loads config, initializes all services, and runs orchestrator
  - Create go.mod with required dependencies (lib/pq for PostgreSQL)
  - Create build script for compiling the binary
  - Create .env.example with all configuration parameters documented
  - Create README.md with usage instructions, configuration options, and deployment examples
  - _Requirements: 5.1, 5.2_

- [ ] 13. Handle ongoing trips correctly
  - Modify GetUnassignedPings to exclude pings with timestamp >= cutoff time
  - Ensure trip detector only processes pings before cutoff time
  - Document that recent pings (within processing window) remain unassigned until next run
  - Verify that trips are not prematurely closed when vehicle is still active
  - _Requirements: 7.1, 7.2_

- [ ]* 14. Create integration tests
  - Create test database setup with sample GPS pings
  - Test trip detection with various scenarios (time gaps, stationary periods, ongoing trips)
  - Test metrics calculation accuracy with known coordinate sets
  - Test transaction rollback on errors
  - Test reprocessing mode clears and recreates trips correctly
  - Test concurrent execution safety with row-level locking
  - _Requirements: 1.1, 1.2, 1.3, 2.1, 2.2, 2.3, 6.2, 8.1, 8.2_

- [ ]* 15. Create deployment documentation
  - Document cron job setup with example crontab entry
  - Document Kubernetes CronJob YAML configuration
  - Document systemd timer setup
  - Document monitoring and alerting recommendations
  - Document database index requirements for optimal performance
  - _Requirements: 5.1_
