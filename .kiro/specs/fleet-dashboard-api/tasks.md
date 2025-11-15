# Implementation Plan

- [x] 1. Set up project structure and configuration
  - Create Go module with standard project layout (cmd/server, internal/)
  - Set up configuration management with environment variables
  - Create .env.example with all required configuration keys
  - Initialize database connection with pgx/v5 driver
  - _Requirements: 5.1, 5.2, 5.3, 5.4, 5.5, 9.3_

- [x] 2. Implement core models and response structures
  - [x] 2.1 Create domain models for Fleet, Vehicle, Driver, Trip, and GPS data
    - Define structs for FleetOverview, VehicleSummary, VehicleDetails, TripAnalytics, TripDetails, TripSummary, DriverPerformance
    - Implement request parameter models (DateRangeParams, PaginationParams, TripFilters, DriverPerformanceParams)
    - Add JSON tags and validation tags to all models
    - _Requirements: 7.1, 7.2, 7.3, 7.4, 7.5, 8.6, 8.7_
  
  - [x] 2.2 Create error response models and helper functions
    - Implement ErrorResponse struct with error type, message, and details
    - Create helper functions for common error responses (400, 404, 500)
    - _Requirements: 8.2, 8.3, 8.4_

- [x] 3. Implement repository layer for data access
  - [x] 3.1 Create FleetRepository with fleet overview queries
    - Implement GetTotalVehicleCount, GetActiveVehicleCount, GetInactiveVehicleCount
    - Implement GetActiveDriverCount and GetTripCount with date range filtering
    - _Requirements: 1.1, 1.2, 1.3, 1.4, 1.5_
  
  - [x] 3.2 Create VehicleRepository with vehicle queries
    - Implement GetVehicles with pagination support
    - Implement GetVehicleByID and GetVehicleTripHistory with date filtering
    - Implement GetVehicleCount for pagination metadata
    - _Requirements: 2.1, 2.2, 2.3, 2.4, 2.5_
  
  - [x] 3.3 Create TripRepository with trip analytics and detail queries
    - Implement GetTripAggregates for analytics (SUM, AVG, COUNT aggregations)
    - Implement GetTripByID with JOIN to vehicles and drivers tables
    - Implement GetTripRoute to fetch ordered GPS pings
    - Implement GetRecentTrips with optional vehicle/driver filters
    - _Requirements: 3.1, 3.2, 3.3, 3.4, 3.5, 3.6, 5.1, 5.2, 5.3, 5.4, 5.5, 5.6, 6.1, 6.2, 6.3, 6.4, 6.5, 6.6_
  
  - [x] 3.4 Create DriverRepository with performance metrics queries
    - Implement GetDriverPerformanceMetrics with GROUP BY and dynamic ORDER BY
    - Support sorting by trip_count, distance, avg_speed, max_speed, idle_time
    - _Requirements: 4.1, 4.2, 4.3, 4.4, 4.5, 4.6_

- [x] 4. Implement service layer with business logic
  - [x] 4.1 Create FleetService for fleet overview logic
    - Implement GetFleetOverview that calls multiple repository methods
    - Apply default date range (last 30 days) when not specified
    - Validate date range parameters (end_date >= start_date)
    - _Requirements: 1.1, 1.2, 1.3, 1.4, 1.5, 7.2, 7.3, 7.4_
  
  - [x] 4.2 Create VehicleService for vehicle operations
    - Implement GetVehicleList with pagination calculations
    - Implement GetVehicleDetails combining vehicle info and trip history
    - Calculate pagination metadata (total_pages, total_items)
    - _Requirements: 2.1, 2.2, 2.3, 2.4, 2.5_
  
  - [x] 4.3 Create TripService for trip analytics and details
    - Implement GetTripAnalytics with unit conversions (meters to km, seconds to hours/minutes)
    - Implement GetTripDetails combining trip data with route GPS points
    - Implement GetRecentTrips with filtering logic
    - Apply numeric precision formatting (distances to 2 decimals, speeds to 1 decimal)
    - _Requirements: 3.1, 3.2, 3.3, 3.4, 3.5, 3.6, 5.1, 5.2, 5.3, 5.4, 5.5, 5.6, 5.7, 6.1, 6.2, 6.3, 6.4, 6.5, 6.6, 8.7_
  
  - [x] 4.4 Create DriverService for driver performance
    - Implement GetDriverPerformance with sorting and ordering logic
    - Validate sort_by and order parameters
    - _Requirements: 4.1, 4.2, 4.3, 4.4, 4.5, 4.6_

- [x] 5. Implement HTTP handlers and routing
  - [x] 5.1 Create FleetHandler for fleet overview endpoint
    - Implement HandleFleetOverview (GET /api/fleet/overview)
    - Parse and validate query parameters (fleet_id, start_date, end_date)
    - Return JSON response with proper error handling
    - _Requirements: 1.1, 1.2, 1.3, 1.4, 1.5, 8.1, 8.2, 8.3, 8.4_
  
  - [x] 5.2 Create VehicleHandler for vehicle endpoints
    - Implement HandleVehicleList (GET /api/vehicles) with pagination
    - Implement HandleVehicleDetails (GET /api/vehicles/{id})
    - Parse path parameters and query parameters
    - _Requirements: 2.1, 2.2, 2.3, 2.4, 2.5, 8.1, 8.2, 8.3, 8.4_
  
  - [x] 5.3 Create TripHandler for trip endpoints
    - Implement HandleTripAnalytics (GET /api/trips/analytics)
    - Implement HandleTripDetails (GET /api/trips/{id})
    - Implement HandleRecentTrips (GET /api/trips/recent)
    - _Requirements: 3.1, 3.2, 3.3, 3.4, 3.5, 3.6, 5.1, 5.2, 5.3, 5.4, 5.5, 5.6, 5.7, 6.1, 6.2, 6.3, 6.4, 6.5, 6.6, 8.1, 8.2, 8.3, 8.4_
  
  - [x] 5.4 Create DriverHandler for driver performance endpoint
    - Implement HandleDriverPerformance (GET /api/drivers/performance)
    - Parse and validate sort_by and order parameters
    - _Requirements: 4.1, 4.2, 4.3, 4.4, 4.5, 4.6, 8.1, 8.2, 8.3, 8.4_
  
  - [x] 5.5 Create HealthHandler for health check endpoint
    - Implement HandleHealth (GET /health)
    - Check database connectivity
    - Return status and timestamp
    - _Requirements: 8.1_

- [x] 6. Implement middleware and server setup
  - [x] 6.1 Create CORS middleware
    - Implement CORS headers with configurable allowed origins
    - Handle preflight OPTIONS requests
    - _Requirements: 8.5_
  
  - [x] 6.2 Create logging middleware
    - Log all incoming requests with method, path, and remote address
    - Log request completion time
    - _Requirements: 9.1_
  
  - [x] 6.3 Set up HTTP server with routing
    - Register all handlers with their routes
    - Apply middleware chain (logging, CORS)
    - Configure server timeouts and graceful shutdown
    - _Requirements: 8.1, 9.1, 9.2_

- [x] 7. Add database indexes for query optimization
  - Create migration script or SQL file for required indexes
  - Add indexes on trips(fleet_id, end_time), trips(vehicle_id, end_time), trips(driver_id, end_time)
  - Add index on gps_pings(trip_id, timestamp)
  - Add index on vehicles(fleet_id)
  - _Requirements: 9.1, 9.3, 9.4_

- [x] 8. Create main application entry point
  - Implement main.go with configuration loading
  - Initialize database connection pool with proper settings
  - Wire up all dependencies (repositories -> services -> handlers)
  - Start HTTP server with graceful shutdown handling
  - _Requirements: 9.1, 9.2_

- [x] 9. Add documentation and examples
  - Create README.md with setup instructions and API documentation
  - Document all environment variables in .env.example
  - Add example API requests with curl commands
  - _Requirements: 8.1, 8.2, 8.3, 8.4, 8.5, 8.6, 8.7_
