# Implementation Plan

- [x] 1. Enhance authentication middleware for fleet manager role
  - Modify existing JWT middleware to support role-based access control
  - Add fleet manager role validation
  - Add fleet_id extraction from JWT claims
  - _Requirements: 9.1, 9.2, 9.3, 9.4, 9.5, 9.6, 9.7_

- [ ]* 1.1 Write property test for JWT validation
  - **Property 29: JWT token validation**
  - **Validates: Requirements 9.5**

- [ ]* 1.2 Write property test for JWT claims extraction
  - **Property 30: JWT claims extraction**
  - **Validates: Requirements 9.2**

- [ ]* 1.3 Write property test for fleet manager role requirement
  - **Property 31: Fleet manager role requirement**
  - **Validates: Requirements 9.3, 9.4**

- [x] 2. Implement pagination utilities and models
  - Create pagination request parameter parsing
  - Create pagination response metadata structure
  - Implement pagination calculation functions
  - Add validation for page size boundaries (1-100)
  - _Requirements: 1.2, 1.3, 1.4, 1.5_

- [ ]* 2.1 Write property test for pagination subset calculation
  - **Property 1: Pagination returns correct page subset**
  - **Validates: Requirements 1.3, 3.3, 5.4**

- [ ]* 2.2 Write property test for pagination metadata accuracy
  - **Property 2: Pagination metadata accuracy**
  - **Validates: Requirements 1.5**

- [ ]* 2.3 Write property test for page size boundary validation
  - **Property 3: Page size boundary validation**
  - **Validates: Requirements 1.4, 3.4, 5.5**

- [x] 3. Create response models for all endpoints
  - Define Driver, DriverListResponse, DriverDetails models
  - Define Vehicle, VehicleListResponse, VehicleDetails models
  - Define TripSummary, TripListResponse, TripDetailsResponse models
  - Define GPSTrackingResponse, GPSPoint, Coordinate models
  - Define PaginationInfo model
  - _Requirements: 1.1, 2.1, 3.1, 4.1, 5.1, 6.1, 7.3, 7.4, 7.5_

- [x] 4. Implement driver repository methods
  - Create DriverRepository struct
  - Implement ListDrivers with pagination and fleet filtering
  - Implement GetDriverByID with fleet filtering
  - Implement GetDriverTripCount for aggregate metrics
  - Implement GetDriverLastLocation from GPS pings
  - _Requirements: 1.1, 2.1, 2.2, 2.4, 9.7_

- [ ]* 4.1 Write unit tests for driver repository
  - Test ListDrivers query construction
  - Test GetDriverByID with fleet filtering
  - Test aggregate queries

- [x] 5. Implement driver service layer
  - Create DriverService struct
  - Implement ListDrivers with pagination logic
  - Implement GetDriverDetails with aggregations
  - Handle null vehicle assignments
  - _Requirements: 1.1, 1.2, 1.3, 2.1, 2.2, 2.3, 2.4, 2.5_

- [ ]* 5.1 Write property test for driver list response structure
  - **Property 4: Driver list response structure**
  - **Validates: Requirements 1.1**

- [ ]* 5.2 Write property test for driver details response structure
  - **Property 5: Driver details response structure**
  - **Validates: Requirements 2.1, 2.2**

- [ ]* 5.3 Write property test for driver vehicle assignment consistency
  - **Property 6: Driver vehicle assignment consistency**
  - **Validates: Requirements 2.3**

- [ ]* 5.4 Write property test for driver null vehicle handling
  - **Property 7: Driver null vehicle handling**
  - **Validates: Requirements 2.5**

- [ ]* 5.5 Write property test for driver last location presence
  - **Property 8: Driver last location presence**
  - **Validates: Requirements 2.4**

- [x] 6. Implement driver HTTP handlers
  - Create DriverHandler struct
  - Implement GET /api/drivers endpoint with pagination
  - Implement GET /api/drivers/{id} endpoint
  - Add request validation and error handling
  - Wire up authentication middleware
  - _Requirements: 1.1, 1.2, 1.3, 1.4, 1.5, 2.1, 2.2, 2.3, 2.4, 2.5, 9.1, 9.3_

- [x] 7. Enhance vehicle repository methods
  - Enhance existing VehicleRepository
  - Implement ListVehicles with pagination and fleet filtering
  - Enhance GetVehicleByID with fleet filtering
  - Implement GetVehicleTripCount for aggregate metrics
  - Implement GetVehicleLastLocation from GPS pings
  - _Requirements: 3.1, 4.1, 4.2, 4.3, 4.4, 9.7_

- [ ]* 7.1 Write unit tests for vehicle repository enhancements
  - Test ListVehicles query with pagination
  - Test fleet filtering
  - Test aggregate queries

- [x] 8. Enhance vehicle service layer
  - Enhance existing VehicleService
  - Implement ListVehicles with pagination logic
  - Enhance GetVehicleDetails with aggregations
  - Handle null driver assignments
  - _Requirements: 3.1, 3.2, 3.3, 3.5, 4.1, 4.2, 4.3, 4.4, 4.5_

- [ ]* 8.1 Write property test for vehicle list response structure
  - **Property 9: Vehicle list response structure**
  - **Validates: Requirements 3.1**

- [ ]* 8.2 Write property test for vehicle null driver handling
  - **Property 10: Vehicle null driver handling**
  - **Validates: Requirements 3.5**

- [ ]* 8.3 Write property test for vehicle details response structure
  - **Property 11: Vehicle details response structure**
  - **Validates: Requirements 4.1, 4.4**

- [ ]* 8.4 Write property test for vehicle driver assignment consistency
  - **Property 12: Vehicle driver assignment consistency**
  - **Validates: Requirements 4.2**

- [ ]* 8.5 Write property test for vehicle null driver handling in details
  - **Property 13: Vehicle null driver handling in details**
  - **Validates: Requirements 4.5**

- [ ]* 8.6 Write property test for vehicle last location presence
  - **Property 14: Vehicle last location presence**
  - **Validates: Requirements 4.3**

- [x] 9. Enhance vehicle HTTP handlers
  - Enhance existing VehicleHandler
  - Implement GET /api/vehicles endpoint with pagination
  - Enhance GET /api/vehicles/{id} endpoint
  - Add request validation and error handling
  - Wire up authentication middleware
  - _Requirements: 3.1, 3.2, 3.3, 3.4, 3.5, 4.1, 4.2, 4.3, 4.4, 4.5, 9.1, 9.3_

- [x] 10. Implement PostGIS geometry parsing utilities
  - Create function to parse LINESTRING WKT to coordinate array
  - Create function to extract lat/lng from POINT geometry
  - Add error handling for null geometries
  - Add validation for WKT format
  - _Requirements: 6.4, 6.5_

- [ ]* 10.1 Write unit tests for geometry parsing
  - Test LINESTRING parsing with various formats
  - Test POINT extraction
  - Test null geometry handling
  - Test invalid WKT format handling

- [x] 11. Enhance trip repository methods
  - Enhance existing TripRepository
  - Implement ListTrips with pagination, fleet filtering, and ordering
  - Enhance GetTripByID to include geometry extraction
  - Implement GetTripRoute to parse LINESTRING geometry
  - Add queries for vehicle and driver information
  - _Requirements: 5.1, 5.2, 6.1, 6.2, 6.3, 6.4, 6.5, 9.7_

- [ ]* 11.1 Write unit tests for trip repository enhancements
  - Test ListTrips with ordering
  - Test geometry extraction queries
  - Test fleet filtering

- [x] 12. Enhance trip service layer
  - Enhance existing TripService
  - Implement ListTrips with pagination and ordering logic
  - Enhance GetTripDetails with geometry conversion
  - Convert PostGIS geometries to coordinate arrays
  - _Requirements: 5.1, 5.2, 5.3, 5.4, 6.1, 6.2, 6.3, 6.4, 6.5_

- [ ]* 12.1 Write property test for trip list response structure
  - **Property 15: Trip list response structure**
  - **Validates: Requirements 5.1**

- [ ]* 12.2 Write property test for trip list ordering
  - **Property 16: Trip list ordering**
  - **Validates: Requirements 5.2**

- [ ]* 12.3 Write property test for trip details response structure
  - **Property 17: Trip details response structure**
  - **Validates: Requirements 6.1**

- [ ]* 12.4 Write property test for trip details vehicle information
  - **Property 18: Trip details vehicle information**
  - **Validates: Requirements 6.2**

- [ ]* 12.5 Write property test for trip details driver information
  - **Property 19: Trip details driver information**
  - **Validates: Requirements 6.3**

- [ ]* 12.6 Write property test for trip route geometry conversion
  - **Property 20: Trip route geometry conversion**
  - **Validates: Requirements 6.4**

- [ ]* 12.7 Write property test for trip location geometry conversion
  - **Property 21: Trip location geometry conversion**
  - **Validates: Requirements 6.5**

- [x] 13. Enhance trip HTTP handlers
  - Enhance existing TripHandler
  - Implement GET /api/trips endpoint with pagination
  - Enhance GET /api/trips/{id} endpoint
  - Add request validation and error handling
  - Wire up authentication middleware
  - _Requirements: 5.1, 5.2, 5.3, 5.4, 5.5, 6.1, 6.2, 6.3, 6.4, 6.5, 9.1, 9.3_

- [x] 14. Implement GPS repository methods
  - Create GPSRepository struct
  - Implement GetGPSPingsByDriverAndDateRange with filtering
  - Add date range validation (max 5 days)
  - Add ordering by timestamp ascending
  - _Requirements: 7.1, 7.2, 7.6, 7.8_

- [ ]* 14.1 Write unit tests for GPS repository
  - Test date range filtering
  - Test ordering
  - Test date validation

- [x] 15. Implement GPS service layer
  - Create GPSService struct
  - Implement GetDriverGPSTracking with date range logic
  - Validate date range constraints (max 5 days, end > start)
  - Fetch driver and vehicle information
  - Handle empty result sets
  - _Requirements: 7.1, 7.2, 7.3, 7.4, 7.5, 7.6, 7.7, 7.8_

- [ ]* 15.1 Write property test for GPS tracking date range filtering
  - **Property 22: GPS tracking date range filtering**
  - **Validates: Requirements 7.1**

- [ ]* 15.2 Write property test for GPS tracking date range limit
  - **Property 23: GPS tracking date range limit**
  - **Validates: Requirements 7.2**

- [ ]* 15.3 Write property test for GPS tracking driver information
  - **Property 24: GPS tracking driver information**
  - **Validates: Requirements 7.3**

- [ ]* 15.4 Write property test for GPS tracking vehicle information
  - **Property 25: GPS tracking vehicle information**
  - **Validates: Requirements 7.4**

- [ ]* 15.5 Write property test for GPS tracking point structure
  - **Property 26: GPS tracking point structure**
  - **Validates: Requirements 7.5**

- [ ]* 15.6 Write property test for GPS tracking point ordering
  - **Property 27: GPS tracking point ordering**
  - **Validates: Requirements 7.6**

- [ ]* 15.7 Write property test for GPS tracking date validation
  - **Property 28: GPS tracking date validation**
  - **Validates: Requirements 7.8**

- [x] 16. Implement GPS HTTP handler
  - Create GPSHandler struct
  - Implement GET /api/drivers/{id}/gps-tracking endpoint
  - Parse and validate date range query parameters
  - Add error handling for validation failures
  - Wire up authentication middleware
  - _Requirements: 7.1, 7.2, 7.3, 7.4, 7.5, 7.6, 7.7, 7.8, 9.1, 9.3_

- [x] 17. Update API routing and remove deprecated endpoints
  - Register all new handler routes
  - Apply authentication middleware to all routes except /health
  - Remove deprecated endpoints not needed by frontend
  - Update route documentation
  - _Requirements: 8.1, 8.4, 9.1_

- [ ]* 17.1 Write property test for fleet data isolation
  - **Property 32: Fleet data isolation**
  - **Validates: Requirements 9.7**

- [x] 18. Update OpenAPI specification
  - Document all seven new endpoints
  - Add request/response schemas
  - Document authentication requirements
  - Document error responses
  - Remove deprecated endpoint documentation
  - _Requirements: 8.3_

- [x] 19. Checkpoint - Ensure all tests pass
  - Ensure all tests pass, ask the user if questions arise.
