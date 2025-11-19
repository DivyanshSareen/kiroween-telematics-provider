# Design Document

## Overview

This design enhances the Fleet Dashboard API with seven new RESTful endpoints specifically tailored for a fleet management frontend dashboard. The enhancement replaces the existing general-purpose endpoints with focused, paginated endpoints that provide exactly the data needed for common dashboard views: driver management, vehicle management, trip monitoring, and live GPS tracking.

The design leverages the existing PostgreSQL/PostGIS database schema with tables for users (drivers), vehicles, trips, and gps_pings. It introduces proper JWT authentication middleware requiring fleet_manager role, ensuring only authorized fleet managers can access their fleet's data.

Key architectural decisions:
- **Pagination-first approach**: All list endpoints support pagination to handle large fleets efficiently
- **Geometry handling**: Historical trips use PostGIS LINESTRING geometries for efficient route storage, while live tracking queries individual GPS pings
- **Role-based access control**: JWT middleware validates tokens and enforces fleet_manager role requirement
- **Fleet isolation**: All queries filter by fleet_id extracted from JWT claims to ensure data isolation between fleets

## Architecture

### System Context

The Fleet Dashboard API sits between the frontend dashboard application and the PostgreSQL database. It also integrates with the Fleet Auth Service for JWT token validation (though validation can be done locally with the JWT secret).

```
┌─────────────────┐
│   Frontend      │
│   Dashboard     │
└────────┬────────┘
         │ HTTPS + JWT
         ▼
┌─────────────────┐
│  Fleet Dashboard│
│      API        │
│  (Enhanced)     │
└────────┬────────┘
         │
         ├──────────────┐
         │              │
         ▼              ▼
┌─────────────┐  ┌──────────────┐
│ PostgreSQL  │  │ Fleet Auth   │
│  + PostGIS  │  │   Service    │
│  Database   │  │ (Optional)   │
└─────────────┘  └──────────────┘
```

### Component Architecture

The API follows a layered architecture pattern:

```
┌──────────────────────────────────────┐
│         HTTP Handlers                │
│  (Request/Response, Validation)      │
└──────────────┬───────────────────────┘
               │
┌──────────────▼───────────────────────┐
│         Service Layer                │
│  (Business Logic, Aggregations)      │
└──────────────┬───────────────────────┘
               │
┌──────────────▼───────────────────────┐
│       Repository Layer               │
│  (Database Queries, Geometry)        │
└──────────────┬───────────────────────┘
               │
┌──────────────▼───────────────────────┐
│      PostgreSQL + PostGIS            │
└──────────────────────────────────────┘
```

Middleware wraps all handlers:
```
Request → CORS → Logging → Auth (JWT + Role) → Handler → Response
```

## Components and Interfaces

### 1. HTTP Handlers

**Location**: `internal/handler/`

#### DriverHandler
Handles driver-related endpoints.

```go
type DriverHandler struct {
    driverService *service.DriverService
}

// GET /api/drivers
func (h *DriverHandler) ListDrivers(w http.ResponseWriter, r *http.Request)

// GET /api/drivers/{id}
func (h *DriverHandler) GetDriverDetails(w http.ResponseWriter, r *http.Request)
```

#### VehicleHandler
Handles vehicle-related endpoints (already exists, needs enhancement).

```go
type VehicleHandler struct {
    vehicleService *service.VehicleService
}

// GET /api/vehicles (enhance existing)
func (h *VehicleHandler) ListVehicles(w http.ResponseWriter, r *http.Request)

// GET /api/vehicles/{id} (enhance existing)
func (h *VehicleHandler) GetVehicleDetails(w http.ResponseWriter, r *http.Request)
```

#### TripHandler
Handles trip-related endpoints (already exists, needs enhancement).

```go
type TripHandler struct {
    tripService *service.TripService
}

// GET /api/trips (new)
func (h *TripHandler) ListTrips(w http.ResponseWriter, r *http.Request)

// GET /api/trips/{id} (enhance existing)
func (h *TripHandler) GetTripDetails(w http.ResponseWriter, r *http.Request)
```

#### GPSHandler
Handles GPS tracking endpoint.

```go
type GPSHandler struct {
    gpsService *service.GPSService
}

// GET /api/drivers/{id}/gps-tracking
func (h *GPSHandler) GetDriverGPSTracking(w http.ResponseWriter, r *http.Request)
```

### 2. Service Layer

**Location**: `internal/service/`

#### DriverService
Business logic for driver operations.

```go
type DriverService struct {
    driverRepo *repository.DriverRepository
}

func (s *DriverService) ListDrivers(ctx context.Context, fleetID int64, page, pageSize int) (*models.DriverListResponse, error)
func (s *DriverService) GetDriverDetails(ctx context.Context, driverID string, fleetID int64) (*models.DriverDetails, error)
```

#### VehicleService
Business logic for vehicle operations (enhance existing).

```go
type VehicleService struct {
    vehicleRepo *repository.VehicleRepository
}

func (s *VehicleService) ListVehicles(ctx context.Context, fleetID int64, page, pageSize int) (*models.VehicleListResponse, error)
func (s *VehicleService) GetVehicleDetails(ctx context.Context, vehicleID int64, fleetID int64) (*models.VehicleDetails, error)
```

#### TripService
Business logic for trip operations (enhance existing).

```go
type TripService struct {
    tripRepo *repository.TripRepository
}

func (s *TripService) ListTrips(ctx context.Context, fleetID int64, page, pageSize int) (*models.TripListResponse, error)
func (s *TripService) GetTripDetails(ctx context.Context, tripID int64) (*models.TripDetailsResponse, error)
```

#### GPSService
Business logic for GPS tracking.

```go
type GPSService struct {
    gpsRepo *repository.GPSRepository
}

func (s *GPSService) GetDriverGPSTracking(ctx context.Context, driverID string, fleetID int64, startDate, endDate time.Time) (*models.GPSTrackingResponse, error)
```

### 3. Repository Layer

**Location**: `internal/repository/`

#### DriverRepository
Database access for driver data.

```go
type DriverRepository struct {
    db *sql.DB
}

func (r *DriverRepository) ListDrivers(ctx context.Context, fleetID int64, limit, offset int) ([]*models.Driver, int, error)
func (r *DriverRepository) GetDriverByID(ctx context.Context, driverID string, fleetID int64) (*models.Driver, error)
func (r *DriverRepository) GetDriverTripCount(ctx context.Context, driverID string) (int, error)
func (r *DriverRepository) GetDriverLastLocation(ctx context.Context, driverID string) (*models.GPSPoint, error)
```

#### VehicleRepository
Database access for vehicle data (enhance existing).

```go
type VehicleRepository struct {
    db *sql.DB
}

func (r *VehicleRepository) ListVehicles(ctx context.Context, fleetID int64, limit, offset int) ([]*models.Vehicle, int, error)
func (r *VehicleRepository) GetVehicleByID(ctx context.Context, vehicleID int64, fleetID int64) (*models.Vehicle, error)
func (r *VehicleRepository) GetVehicleTripCount(ctx context.Context, vehicleID int64) (int, error)
func (r *VehicleRepository) GetVehicleLastLocation(ctx context.Context, vehicleID int64) (*models.GPSPoint, error)
```

#### TripRepository
Database access for trip data (enhance existing).

```go
type TripRepository struct {
    db *sql.DB
}

func (r *TripRepository) ListTrips(ctx context.Context, fleetID int64, limit, offset int) ([]*models.TripSummary, int, error)
func (r *TripRepository) GetTripByID(ctx context.Context, tripID int64) (*models.Trip, error)
func (r *TripRepository) GetTripRoute(ctx context.Context, tripID int64) ([]models.Coordinate, error)
```

#### GPSRepository
Database access for GPS ping data.

```go
type GPSRepository struct {
    db *sql.DB
}

func (r *GPSRepository) GetGPSPingsByDriverAndDateRange(ctx context.Context, driverID string, startDate, endDate time.Time) ([]*models.GPSPing, error)
```

### 4. Middleware

**Location**: `internal/middleware/`

#### AuthMiddleware
JWT validation and role-based access control (enhance existing).

```go
type AuthMiddleware struct {
    jwtSecret []byte
}

func (m *AuthMiddleware) ValidateJWT(next http.Handler) http.Handler
func (m *AuthMiddleware) RequireFleetManager(next http.Handler) http.Handler
func (m *AuthMiddleware) ChainFleetManagerMiddleware(next http.Handler) http.Handler
```

The middleware extracts JWT claims and validates:
- Token signature and expiration
- User role is "fleet_manager"
- Fleet ID is present in claims

## Data Models

### Request Models

**Location**: `internal/models/request.go`

```go
// PaginationParams represents pagination query parameters
type PaginationParams struct {
    Page     int `json:"page"`
    PageSize int `json:"page_size"`
}

// DateRangeParams represents date range query parameters
type DateRangeParams struct {
    StartDate time.Time `json:"start_date"`
    EndDate   time.Time `json:"end_date"`
}
```

### Response Models

**Location**: `internal/models/`

```go
// Driver represents a driver with basic information
type Driver struct {
    ID          string  `json:"id"`
    Name        string  `json:"name"`
    PhoneNumber string  `json:"phone_number"`
    VehicleID   *int64  `json:"vehicle_id"`
    IsActive    bool    `json:"is_active"`
}

// DriverListResponse represents paginated driver list
type DriverListResponse struct {
    Drivers    []*Driver      `json:"drivers"`
    Pagination PaginationInfo `json:"pagination"`
}

// DriverDetails represents detailed driver information
type DriverDetails struct {
    ID           string     `json:"id"`
    Name         string     `json:"name"`
    PhoneNumber  string     `json:"phone_number"`
    VehicleID    *int64     `json:"vehicle_id"`
    VehicleName  *string    `json:"vehicle_name"`
    IsActive     bool       `json:"is_active"`
    TotalTrips   int        `json:"total_trips"`
    LastLocation *GPSPoint  `json:"last_location"`
}

// Vehicle represents a vehicle with basic information
type Vehicle struct {
    ID         int64   `json:"id"`
    Name       string  `json:"name"`
    VIN        string  `json:"vin"`
    Make       string  `json:"make"`
    Model      string  `json:"model"`
    Year       int     `json:"year"`
    DriverName *string `json:"driver_name"`
}

// VehicleListResponse represents paginated vehicle list
type VehicleListResponse struct {
    Vehicles   []*Vehicle     `json:"vehicles"`
    Pagination PaginationInfo `json:"pagination"`
}

// VehicleDetails represents detailed vehicle information
type VehicleDetails struct {
    ID            int64     `json:"id"`
    Name          string    `json:"name"`
    VIN           string    `json:"vin"`
    Make          string    `json:"make"`
    Model         string    `json:"model"`
    Year          int       `json:"year"`
    DriverID      *string   `json:"driver_id"`
    DriverName    *string   `json:"driver_name"`
    DriverPhone   *string   `json:"driver_phone"`
    TotalTrips    int       `json:"total_trips"`
    LastLocation  *GPSPoint `json:"last_location"`
}

// TripSummary represents basic trip information
type TripSummary struct {
    ID              int64     `json:"id"`
    VehicleName     string    `json:"vehicle_name"`
    DriverName      string    `json:"driver_name"`
    StartTime       time.Time `json:"start_time"`
    EndTime         time.Time `json:"end_time"`
    DurationMinutes float64   `json:"duration_minutes"`
    DistanceKm      float64   `json:"distance_km"`
}

// TripListResponse represents paginated trip list
type TripListResponse struct {
    Trips      []*TripSummary `json:"trips"`
    Pagination PaginationInfo `json:"pagination"`
}

// TripDetailsResponse represents complete trip information
type TripDetailsResponse struct {
    ID              int64        `json:"id"`
    VehicleID       int64        `json:"vehicle_id"`
    VehicleName     string       `json:"vehicle_name"`
    DriverID        string       `json:"driver_id"`
    DriverName      string       `json:"driver_name"`
    StartTime       time.Time    `json:"start_time"`
    EndTime         time.Time    `json:"end_time"`
    DurationMinutes float64      `json:"duration_minutes"`
    DistanceKm      float64      `json:"distance_km"`
    MaxSpeedKmh     float64      `json:"max_speed_kmh"`
    AvgSpeedKmh     float64      `json:"avg_speed_kmh"`
    IdleTimeMinutes float64      `json:"idle_time_minutes"`
    StartLocation   *Coordinate  `json:"start_location"`
    EndLocation     *Coordinate  `json:"end_location"`
    Route           []Coordinate `json:"route"`
}

// GPSTrackingResponse represents GPS tracking data for a driver
type GPSTrackingResponse struct {
    DriverID    string     `json:"driver_id"`
    DriverName  string     `json:"driver_name"`
    DriverPhone string     `json:"driver_phone"`
    VehicleID   *int64     `json:"vehicle_id"`
    VehicleName *string    `json:"vehicle_name"`
    StartDate   time.Time  `json:"start_date"`
    EndDate     time.Time  `json:"end_date"`
    GPSPoints   []GPSPoint `json:"gps_points"`
}

// GPSPoint represents a GPS coordinate with timestamp
type GPSPoint struct {
    Latitude  float64   `json:"latitude"`
    Longitude float64   `json:"longitude"`
    Timestamp time.Time `json:"timestamp"`
}

// Coordinate represents a simple lat/lng pair
type Coordinate struct {
    Latitude  float64 `json:"latitude"`
    Longitude float64 `json:"longitude"`
}

// PaginationInfo represents pagination metadata
type PaginationInfo struct {
    Page       int `json:"page"`
    PageSize   int `json:"page_size"`
    TotalItems int `json:"total_items"`
    TotalPages int `json:"total_pages"`
}
```

### Database Models

The system uses the existing database schema:

**users table** (drivers):
- id (uuid, PK)
- email, username, full_name, phone_number
- role (varchar) - "driver" or "fleet_manager"
- fleet_id (bigint, FK)
- vehicle_id (bigint, FK, nullable)
- is_active (boolean)
- created_at, updated_at

**vehicles table**:
- id (bigint, PK)
- fleet_id (bigint, FK)
- name, make, model, year, vin
- user_id (uuid, FK, nullable) - assigned driver
- created_at

**trips table**:
- id (bigint, PK)
- vehicle_id (bigint, FK)
- fleet_id (bigint, FK)
- user_id (uuid, FK) - driver
- start_time, end_time, duration_seconds
- route (geometry LINESTRING) - PostGIS geometry
- start_location, end_location (geometry POINT)
- distance_meters, max_speed_kmh, avg_speed_kmh
- idle_time_seconds, ping_count
- created_at, updated_at

**gps_pings table**:
- id (bigint, PK)
- vehicle_id (bigint, FK)
- user_id (uuid, FK) - driver
- latitude, longitude (numeric)
- timestamp
- trip_id (bigint, FK, nullable)
- created_at

### Geometry Handling

PostGIS geometries need special handling:

**LINESTRING to Polyline**:
```sql
SELECT ST_AsText(route) FROM trips WHERE id = $1
-- Returns: "LINESTRING(-74.006 40.7128, -73.9851 40.7589, ...)"
```

Parse in Go:
```go
func parseLineString(wkt string) ([]Coordinate, error) {
    // Remove "LINESTRING(" prefix and ")" suffix
    // Split by ", " to get coordinate pairs
    // Split each pair by " " to get lat/lng
    // Return array of Coordinate structs
}
```

**POINT to Coordinate**:
```sql
SELECT ST_X(start_location) as lng, ST_Y(start_location) as lat 
FROM trips WHERE id = $1
```

## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system-essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

### Pagination Properties

Property 1: Pagination returns correct page subset
*For any* paginated list endpoint (drivers, vehicles, trips) with valid page number and page size, the returned items should correspond to the correct subset of the total dataset based on the page number and size.
**Validates: Requirements 1.3, 3.3, 5.4**

Property 2: Pagination metadata accuracy
*For any* paginated response, the pagination metadata should correctly reflect the current page, page size, total items, and calculated total pages.
**Validates: Requirements 1.5**

Property 3: Page size boundary validation
*For any* page size value outside the range [1, 100], the API should reject the request with an appropriate error.
**Validates: Requirements 1.4, 3.4, 5.5**

### Driver Endpoint Properties

Property 4: Driver list response structure
*For any* driver list response, each driver record should contain all required fields: id, name, phone_number, vehicle_id, and is_active.
**Validates: Requirements 1.1**

Property 5: Driver details response structure
*For any* driver details response, the response should contain all required fields: id, name, phone_number, vehicle_id, is_active, and total_trips.
**Validates: Requirements 2.1, 2.2**

Property 6: Driver vehicle assignment consistency
*For any* driver with a non-null vehicle_id, the driver details response should include a non-null vehicle_name field.
**Validates: Requirements 2.3**

Property 7: Driver null vehicle handling
*For any* driver with a null vehicle_id, the driver details response should have null for vehicle_name.
**Validates: Requirements 2.5**

Property 8: Driver last location presence
*For any* driver with GPS ping records in the database, the driver details response should include a non-null last_location with latitude, longitude, and timestamp.
**Validates: Requirements 2.4**

### Vehicle Endpoint Properties

Property 9: Vehicle list response structure
*For any* vehicle list response, each vehicle record should contain all required fields: id, name, vin, make, model, year, and driver_name (nullable).
**Validates: Requirements 3.1**

Property 10: Vehicle null driver handling
*For any* vehicle with no assigned driver (null user_id), the vehicle list response should have null for driver_name.
**Validates: Requirements 3.5**

Property 11: Vehicle details response structure
*For any* vehicle details response, the response should contain all required fields: id, name, vin, make, model, year, and total_trips.
**Validates: Requirements 4.1, 4.4**

Property 12: Vehicle driver assignment consistency
*For any* vehicle with an assigned driver (non-null user_id), the vehicle details response should include non-null driver_id, driver_name, and driver_phone fields.
**Validates: Requirements 4.2**

Property 13: Vehicle null driver handling in details
*For any* vehicle with no assigned driver, the vehicle details response should have null for driver_id, driver_name, and driver_phone.
**Validates: Requirements 4.5**

Property 14: Vehicle last location presence
*For any* vehicle with GPS ping records in the database, the vehicle details response should include a non-null last_location with latitude, longitude, and timestamp.
**Validates: Requirements 4.3**

### Trip Endpoint Properties

Property 15: Trip list response structure
*For any* trip list response, each trip record should contain all required fields: id, vehicle_name, driver_name, start_time, end_time, duration_minutes, and distance_km.
**Validates: Requirements 5.1**

Property 16: Trip list ordering
*For any* trip list response, the trips should be ordered by start_time in descending order (most recent first).
**Validates: Requirements 5.2**

Property 17: Trip details response structure
*For any* trip details response, the response should contain all required metric fields: distance_km, duration_minutes, max_speed_kmh, avg_speed_kmh, and idle_time_minutes.
**Validates: Requirements 6.1**

Property 18: Trip details vehicle information
*For any* trip details response, the response should include vehicle_id and vehicle_name fields.
**Validates: Requirements 6.2**

Property 19: Trip details driver information
*For any* trip details response, the response should include driver_id and driver_name fields.
**Validates: Requirements 6.3**

Property 20: Trip route geometry conversion
*For any* trip with a non-null route geometry in the database, the trip details response should include a route field containing an array of coordinate objects, each with latitude and longitude fields.
**Validates: Requirements 6.4**

Property 21: Trip location geometry conversion
*For any* trip details response, the start_location and end_location fields should be coordinate objects with latitude and longitude fields.
**Validates: Requirements 6.5**

### GPS Tracking Properties

Property 22: GPS tracking date range filtering
*For any* GPS tracking request with a valid date range, all returned GPS pings should have timestamps within the specified start_date and end_date (inclusive).
**Validates: Requirements 7.1**

Property 23: GPS tracking date range limit
*For any* GPS tracking request where the date range exceeds 5 days, the API should reject the request with an error indicating the maximum allowed range.
**Validates: Requirements 7.2**

Property 24: GPS tracking driver information
*For any* GPS tracking response, the response should include driver_id, driver_name, and driver_phone fields.
**Validates: Requirements 7.3**

Property 25: GPS tracking vehicle information
*For any* GPS tracking response, the response should include vehicle_id and vehicle_name fields (nullable if driver has no vehicle).
**Validates: Requirements 7.4**

Property 26: GPS tracking point structure
*For any* GPS tracking response, each GPS point in the gps_points array should contain latitude, longitude, and timestamp fields.
**Validates: Requirements 7.5**

Property 27: GPS tracking point ordering
*For any* GPS tracking response with GPS points, the points should be ordered by timestamp in ascending order (chronological).
**Validates: Requirements 7.6**

Property 28: GPS tracking date validation
*For any* GPS tracking request where end_date is before or equal to start_date, the API should reject the request with a validation error.
**Validates: Requirements 7.8**

### Authentication and Authorization Properties

Property 29: JWT token validation
*For any* request to a protected endpoint without a valid JWT token in the Authorization header, the API should return a 401 Unauthorized error.
**Validates: Requirements 9.5**

Property 30: JWT claims extraction
*For any* request with a valid JWT token, the system should successfully extract user_id, role, and fleet_id from the token claims.
**Validates: Requirements 9.2**

Property 31: Fleet manager role requirement
*For any* request to a dashboard endpoint with a valid JWT token where the role is not "fleet_manager", the API should return a 403 Forbidden error.
**Validates: Requirements 9.3, 9.4**

Property 32: Fleet data isolation
*For any* request to a list or details endpoint, the returned data should only include records where the fleet_id matches the fleet_id from the authenticated user's JWT claims.
**Validates: Requirements 9.7**




## Error Handling

### Error Response Format

All errors follow a consistent JSON structure:

```json
{
  "error": "Error message describing what went wrong",
  "code": "ERROR_CODE"
}
```

### Error Categories

**Authentication Errors (401)**:
- Missing Authorization header
- Invalid JWT token format
- Expired JWT token
- Invalid JWT signature

**Authorization Errors (403)**:
- User role is not "fleet_manager"
- Attempting to access another fleet's data

**Validation Errors (400)**:
- Invalid pagination parameters (page < 1, page_size < 1 or > 100)
- Invalid date range (end_date before start_date)
- Date range exceeds maximum (> 5 days for GPS tracking)
- Missing required query parameters

**Not Found Errors (404)**:
- Driver ID not found
- Vehicle ID not found
- Trip ID not found
- Resource exists but belongs to different fleet

**Server Errors (500)**:
- Database connection failures
- Query execution errors
- Geometry parsing errors

### Error Handling Strategy

**Middleware Level**:
- JWT validation errors caught by auth middleware
- Return 401 for authentication failures
- Return 403 for authorization failures

**Handler Level**:
- Validate request parameters
- Return 400 for validation failures
- Handle service layer errors

**Service Level**:
- Validate business logic constraints
- Return domain-specific errors

**Repository Level**:
- Handle database errors
- Convert sql.ErrNoRows to domain NotFound errors
- Log database errors for debugging

### Geometry Error Handling

PostGIS geometry operations can fail:
- Invalid WKT format from database
- Null geometry values
- Coordinate parsing errors

Strategy:
- Check for null geometries before parsing
- Validate WKT format before conversion
- Return empty arrays for null routes
- Return null for missing location points
- Log geometry errors for investigation

## Testing Strategy

### Unit Testing

Unit tests verify specific functionality of individual components:

**Repository Tests**:
- Test SQL query construction
- Test parameter binding
- Test result scanning
- Mock database connections using sqlmock
- Test geometry parsing functions

**Service Tests**:
- Test business logic
- Test data aggregation
- Test pagination calculations
- Mock repository dependencies
- Test error handling paths

**Handler Tests**:
- Test request parsing
- Test response formatting
- Test parameter validation
- Mock service dependencies
- Test HTTP status codes

**Middleware Tests**:
- Test JWT validation
- Test role checking
- Test fleet_id extraction
- Test error responses

### Property-Based Testing

Property-based tests verify universal properties across many inputs using a Go PBT library such as `gopter` or `rapid`.

**Configuration**:
- Each property test should run a minimum of 100 iterations
- Use random data generators for entities (drivers, vehicles, trips, GPS pings)
- Generate edge cases (null values, empty arrays, boundary values)

**Test Tagging**:
Each property-based test must include a comment tag referencing the design document property:
```go
// Feature: enhanced-dashboard-endpoints, Property 1: Pagination returns correct page subset
func TestPaginationSubset(t *testing.T) { ... }
```

**Property Test Categories**:

1. **Pagination Properties** (Properties 1-3):
   - Generate random datasets of varying sizes
   - Test with random page numbers and page sizes
   - Verify correct subset returned
   - Verify metadata accuracy
   - Test boundary conditions

2. **Response Structure Properties** (Properties 4-5, 9, 11, 15, 17-19, 24-26):
   - Generate random entities
   - Call endpoint handlers
   - Verify all required fields present
   - Verify correct field types

3. **Conditional Field Properties** (Properties 6-8, 10, 12-14):
   - Generate entities with and without related data
   - Verify conditional fields populated correctly
   - Verify null handling

4. **Ordering Properties** (Properties 16, 27):
   - Generate random datasets
   - Verify sort order maintained
   - Test with duplicate timestamps

5. **Geometry Conversion Properties** (Properties 20-21):
   - Generate trips with PostGIS geometries
   - Verify conversion to coordinate arrays
   - Test with various route complexities

6. **Date Range Properties** (Properties 22-23, 28):
   - Generate random date ranges
   - Verify filtering correctness
   - Test boundary conditions
   - Verify validation errors

7. **Authentication Properties** (Properties 29-32):
   - Generate valid and invalid JWT tokens
   - Test with different roles
   - Test with different fleet_ids
   - Verify data isolation

### Integration Testing

Integration tests verify end-to-end functionality with a real database:

**Database Setup**:
- Use test database with schema migrations
- Seed test data for each test
- Clean up after each test

**Test Scenarios**:
- Full request/response cycle
- JWT authentication flow
- Multi-fleet data isolation
- Pagination across large datasets
- Geometry storage and retrieval

**Test Data**:
- Multiple fleets with drivers, vehicles, trips
- GPS pings for various date ranges
- Edge cases (drivers without vehicles, vehicles without drivers)

### Manual Testing

**API Testing**:
- Use Postman or curl to test endpoints
- Verify response formats match OpenAPI spec
- Test with real JWT tokens from auth service
- Verify error messages are clear

**Performance Testing**:
- Test pagination with large datasets (1000+ records)
- Test GPS tracking with maximum date range
- Monitor query performance
- Verify database indexes are used

## Implementation Notes

### Database Indexes

Ensure the following indexes exist for optimal query performance:

```sql
-- Users (drivers) table
CREATE INDEX idx_users_fleet_id ON users(fleet_id);
CREATE INDEX idx_users_role ON users(role);
CREATE INDEX idx_users_vehicle_id ON users(vehicle_id);

-- Vehicles table
CREATE INDEX idx_vehicles_fleet_id ON vehicles(fleet_id);
CREATE INDEX idx_vehicles_user_id ON vehicles(user_id);

-- Trips table
CREATE INDEX idx_trips_fleet_id ON trips(fleet_id);
CREATE INDEX idx_trips_vehicle_id ON trips(vehicle_id);
CREATE INDEX idx_trips_user_id ON trips(user_id);
CREATE INDEX idx_trips_start_time ON trips(start_time DESC);

-- GPS pings table
CREATE INDEX idx_gps_pings_user_id_timestamp ON gps_pings(user_id, timestamp);
CREATE INDEX idx_gps_pings_vehicle_id_timestamp ON gps_pings(vehicle_id, timestamp);
```

### PostGIS Query Examples

**Extract route as coordinate array**:
```sql
SELECT 
  ST_X(geom) as longitude,
  ST_Y(geom) as latitude
FROM (
  SELECT (ST_DumpPoints(route)).geom
  FROM trips
  WHERE id = $1
) points
ORDER BY path;
```

**Extract point coordinates**:
```sql
SELECT 
  ST_X(start_location) as start_lng,
  ST_Y(start_location) as start_lat,
  ST_X(end_location) as end_lng,
  ST_Y(end_location) as end_lat
FROM trips
WHERE id = $1;
```

**Get last GPS location**:
```sql
SELECT latitude, longitude, timestamp
FROM gps_pings
WHERE user_id = $1
ORDER BY timestamp DESC
LIMIT 1;
```

### JWT Claims Structure

Expected JWT claims:
```json
{
  "user_id": "uuid-string",
  "role": "fleet_manager",
  "fleet_id": 123,
  "exp": 1234567890,
  "iat": 1234567890
}
```

### Pagination Calculation

```go
func calculatePagination(page, pageSize, totalItems int) PaginationInfo {
    totalPages := (totalItems + pageSize - 1) / pageSize
    return PaginationInfo{
        Page:       page,
        PageSize:   pageSize,
        TotalItems: totalItems,
        TotalPages: totalPages,
    }
}

func calculateOffset(page, pageSize int) int {
    return (page - 1) * pageSize
}
```

### Default Values

- Default page: 1
- Default page_size: 20
- Maximum page_size: 100
- Maximum GPS tracking date range: 5 days

### API Endpoint Summary

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | /api/drivers | List all drivers (paginated) |
| GET | /api/drivers/{id} | Get driver details |
| GET | /api/vehicles | List all vehicles (paginated) |
| GET | /api/vehicles/{id} | Get vehicle details |
| GET | /api/trips | List all trips (paginated) |
| GET | /api/trips/{id} | Get trip details with route |
| GET | /api/drivers/{id}/gps-tracking | Get GPS tracking for driver |
| GET | /health | Health check (no auth required) |

All endpoints except `/health` require JWT authentication with `fleet_manager` role.
