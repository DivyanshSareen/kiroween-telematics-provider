# Fleet Dashboard API Design Document

## Overview

The Fleet Dashboard API is a RESTful service built in Go that provides read-only endpoints for fleet management dashboards. It aggregates and serves data from the existing Supabase PostgreSQL database (fleets, vehicles, drivers, trips, gps_pings tables) to enable fleet managers to monitor operations, analyze performance, and gain insights.

The API follows the same architectural patterns as the existing vehicle-telematics-api and trip-insights-service, using a layered architecture with handlers, services, and repositories.

## Architecture

### Technology Stack

- **Language**: Go 1.25+
- **Database**: PostgreSQL (Supabase) with pgx/v5 driver
- **HTTP Framework**: Standard library net/http
- **Validation**: go-playground/validator/v10
- **Configuration**: godotenv for environment variables

### Project Structure

```
fleet-dashboard-api/
├── cmd/
│   └── server/
│       └── main.go                 # Application entry point
├── internal/
│   ├── config/
│   │   └── config.go              # Configuration management
│   ├── handler/
│   │   ├── fleet_handler.go       # Fleet overview endpoints
│   │   ├── vehicle_handler.go     # Vehicle endpoints
│   │   ├── trip_handler.go        # Trip analytics endpoints
│   │   ├── driver_handler.go      # Driver performance endpoints
│   │   └── health_handler.go      # Health check endpoint
│   ├── service/
│   │   ├── fleet_service.go       # Fleet business logic
│   │   ├── vehicle_service.go     # Vehicle business logic
│   │   ├── trip_service.go        # Trip analytics logic
│   │   └── driver_service.go      # Driver performance logic
│   ├── repository/
│   │   ├── fleet_repository.go    # Fleet data access
│   │   ├── vehicle_repository.go  # Vehicle data access
│   │   ├── trip_repository.go     # Trip data access
│   │   └── driver_repository.go   # Driver data access
│   ├── models/
│   │   ├── fleet.go               # Fleet domain models
│   │   ├── vehicle.go             # Vehicle domain models
│   │   ├── trip.go                # Trip domain models
│   │   ├── driver.go              # Driver domain models
│   │   └── response.go            # API response models
│   └── middleware/
│       ├── cors.go                # CORS middleware
│       └── logging.go             # Request logging middleware
├── .env.example
├── go.mod
├── go.sum
└── README.md
```

### Architectural Layers

1. **Handler Layer**: HTTP request/response handling, input validation, error formatting
2. **Service Layer**: Business logic, data aggregation, calculations
3. **Repository Layer**: Database queries, data mapping
4. **Models Layer**: Domain entities and DTOs

## Components and Interfaces

### 1. Handler Layer

#### FleetHandler
Handles fleet overview requests.

```go
type FleetHandler struct {
    fleetService service.FleetService
}

// GET /api/fleet/overview?start_date=2024-01-01&end_date=2024-01-31
func (h *FleetHandler) HandleFleetOverview(w http.ResponseWriter, r *http.Request)
```

#### VehicleHandler
Handles vehicle list and detail requests.

```go
type VehicleHandler struct {
    vehicleService service.VehicleService
}

// GET /api/vehicles?page=1&page_size=20
func (h *VehicleHandler) HandleVehicleList(w http.ResponseWriter, r *http.Request)

// GET /api/vehicles/{id}?start_date=2024-01-01&end_date=2024-01-31
func (h *VehicleHandler) HandleVehicleDetails(w http.ResponseWriter, r *http.Request)
```

#### TripHandler
Handles trip analytics and detail requests.

```go
type TripHandler struct {
    tripService service.TripService
}

// GET /api/trips/analytics?start_date=2024-01-01&end_date=2024-01-31
func (h *TripHandler) HandleTripAnalytics(w http.ResponseWriter, r *http.Request)

// GET /api/trips/{id}
func (h *TripHandler) HandleTripDetails(w http.ResponseWriter, r *http.Request)

// GET /api/trips/recent?limit=50&vehicle_id=123&driver_id=456
func (h *TripHandler) HandleRecentTrips(w http.ResponseWriter, r *http.Request)
```

#### DriverHandler
Handles driver performance requests.

```go
type DriverHandler struct {
    driverService service.DriverService
}

// GET /api/drivers/performance?start_date=2024-01-01&end_date=2024-01-31&sort_by=distance&order=desc
func (h *DriverHandler) HandleDriverPerformance(w http.ResponseWriter, r *http.Request)
```

### 2. Service Layer

#### FleetService Interface
```go
type FleetService interface {
    GetFleetOverview(ctx context.Context, fleetID int64, startDate, endDate time.Time) (*models.FleetOverview, error)
}
```

#### VehicleService Interface
```go
type VehicleService interface {
    GetVehicleList(ctx context.Context, fleetID int64, page, pageSize int) (*models.VehicleListResponse, error)
    GetVehicleDetails(ctx context.Context, vehicleID int64, startDate, endDate time.Time) (*models.VehicleDetails, error)
}
```

#### TripService Interface
```go
type TripService interface {
    GetTripAnalytics(ctx context.Context, fleetID int64, startDate, endDate time.Time) (*models.TripAnalytics, error)
    GetTripDetails(ctx context.Context, tripID int64) (*models.TripDetails, error)
    GetRecentTrips(ctx context.Context, filters models.TripFilters) ([]*models.RecentTrip, error)
}
```

#### DriverService Interface
```go
type DriverService interface {
    GetDriverPerformance(ctx context.Context, fleetID int64, startDate, endDate time.Time, sortBy, order string) ([]*models.DriverPerformance, error)
}
```

### 3. Repository Layer

#### FleetRepository Interface
```go
type FleetRepository interface {
    GetTotalVehicleCount(ctx context.Context, fleetID int64) (int, error)
    GetActiveVehicleCount(ctx context.Context, fleetID int64, since time.Time) (int, error)
    GetInactiveVehicleCount(ctx context.Context, fleetID int64, since time.Time) (int, error)
    GetActiveDriverCount(ctx context.Context, fleetID int64, since time.Time) (int, error)
    GetTripCount(ctx context.Context, fleetID int64, startDate, endDate time.Time) (int, error)
}
```

#### VehicleRepository Interface
```go
type VehicleRepository interface {
    GetVehicles(ctx context.Context, fleetID int64, limit, offset int) ([]*models.Vehicle, error)
    GetVehicleByID(ctx context.Context, vehicleID int64) (*models.Vehicle, error)
    GetVehicleTripHistory(ctx context.Context, vehicleID int64, startDate, endDate time.Time) ([]*models.Trip, error)
    GetVehicleCount(ctx context.Context, fleetID int64) (int, error)
}
```

#### TripRepository Interface
```go
type TripRepository interface {
    GetTripAggregates(ctx context.Context, fleetID int64, startDate, endDate time.Time) (*models.TripAggregates, error)
    GetTripByID(ctx context.Context, tripID int64) (*models.Trip, error)
    GetTripRoute(ctx context.Context, tripID int64) ([]models.GPSPoint, error)
    GetRecentTrips(ctx context.Context, fleetID int64, limit int, vehicleID, driverID *int64) ([]*models.Trip, error)
}
```

#### DriverRepository Interface
```go
type DriverRepository interface {
    GetDriverPerformanceMetrics(ctx context.Context, fleetID int64, startDate, endDate time.Time) ([]*models.DriverMetrics, error)
}
```

## Data Models

### Request Models

```go
// Query parameter models
type DateRangeParams struct {
    StartDate time.Time `validate:"omitempty"`
    EndDate   time.Time `validate:"omitempty,gtefield=StartDate"`
}

type PaginationParams struct {
    Page     int `validate:"min=1"`
    PageSize int `validate:"min=1,max=100"`
}

type TripFilters struct {
    FleetID   int64
    VehicleID *int64
    DriverID  *int64
    Limit     int `validate:"min=1,max=100"`
}

type DriverPerformanceParams struct {
    DateRangeParams
    SortBy string `validate:"oneof=trip_count distance avg_speed max_speed idle_time"`
    Order  string `validate:"oneof=asc desc"`
}
```

### Response Models

```go
type FleetOverview struct {
    TotalVehicles    int       `json:"total_vehicles"`
    ActiveVehicles   int       `json:"active_vehicles"`
    InactiveVehicles int       `json:"inactive_vehicles"`
    ActiveDrivers    int       `json:"active_drivers"`
    TotalTrips       int       `json:"total_trips"`
    TimeRange        TimeRange `json:"time_range"`
}

type VehicleListResponse struct {
    Vehicles   []*VehicleSummary `json:"vehicles"`
    Pagination PaginationInfo    `json:"pagination"`
}

type VehicleSummary struct {
    ID             int64      `json:"id"`
    Name           string     `json:"name"`
    Make           string     `json:"make"`
    Model          string     `json:"model"`
    Year           int        `json:"year"`
    VIN            string     `json:"vin"`
    DriverName     *string    `json:"driver_name"`
    LastTripTime   *time.Time `json:"last_trip_time"`
}

type VehicleDetails struct {
    Vehicle      VehicleSummary `json:"vehicle"`
    TripHistory  []*TripSummary `json:"trip_history"`
    TotalTrips   int            `json:"total_trips"`
}

type TripAnalytics struct {
    TotalDistance    float64   `json:"total_distance_km"`
    TotalDuration    float64   `json:"total_duration_hours"`
    AverageDistance  float64   `json:"average_distance_km"`
    AverageDuration  float64   `json:"average_duration_minutes"`
    AverageSpeed     float64   `json:"average_speed_kmh"`
    TotalIdleTime    float64   `json:"total_idle_time_hours"`
    TripCount        int       `json:"trip_count"`
    TimeRange        TimeRange `json:"time_range"`
}

type TripDetails struct {
    ID              int64        `json:"id"`
    VehicleID       int64        `json:"vehicle_id"`
    VehicleName     string       `json:"vehicle_name"`
    DriverID        int64        `json:"driver_id"`
    DriverName      string       `json:"driver_name"`
    StartTime       time.Time    `json:"start_time"`
    EndTime         time.Time    `json:"end_time"`
    DurationMinutes float64      `json:"duration_minutes"`
    DistanceKm      float64      `json:"distance_km"`
    MaxSpeedKmh     float64      `json:"max_speed_kmh"`
    AvgSpeedKmh     float64      `json:"avg_speed_kmh"`
    IdleTimeMinutes float64      `json:"idle_time_minutes"`
    StartLocation   *GPSPoint    `json:"start_location"`
    EndLocation     *GPSPoint    `json:"end_location"`
    Route           []GPSPoint   `json:"route"`
}

type TripSummary struct {
    ID              int64     `json:"id"`
    VehicleName     string    `json:"vehicle_name"`
    DriverName      string    `json:"driver_name"`
    StartTime       time.Time `json:"start_time"`
    EndTime         time.Time `json:"end_time"`
    DurationMinutes float64   `json:"duration_minutes"`
    DistanceKm      float64   `json:"distance_km"`
}

type DriverPerformance struct {
    DriverID        int64   `json:"driver_id"`
    DriverName      string  `json:"driver_name"`
    TripCount       int     `json:"trip_count"`
    TotalDistanceKm float64 `json:"total_distance_km"`
    AvgSpeedKmh     float64 `json:"avg_speed_kmh"`
    MaxSpeedKmh     float64 `json:"max_speed_kmh"`
    TotalIdleHours  float64 `json:"total_idle_hours"`
}

type GPSPoint struct {
    Latitude  float64   `json:"latitude"`
    Longitude float64   `json:"longitude"`
    Timestamp time.Time `json:"timestamp"`
}

type TimeRange struct {
    StartDate time.Time `json:"start_date"`
    EndDate   time.Time `json:"end_date"`
}

type PaginationInfo struct {
    Page       int `json:"page"`
    PageSize   int `json:"page_size"`
    TotalItems int `json:"total_items"`
    TotalPages int `json:"total_pages"`
}

type ErrorResponse struct {
    Error   string            `json:"error"`
    Message string            `json:"message"`
    Details map[string]string `json:"details,omitempty"`
}
```

## API Endpoints

### Fleet Overview
```
GET /api/fleet/overview
Query Parameters:
  - start_date (optional): ISO 8601 date-time
  - end_date (optional): ISO 8601 date-time
  - fleet_id (required): Fleet identifier

Response: 200 OK
{
  "total_vehicles": 50,
  "active_vehicles": 42,
  "inactive_vehicles": 8,
  "active_drivers": 38,
  "total_trips": 1250,
  "time_range": {
    "start_date": "2024-01-01T00:00:00Z",
    "end_date": "2024-01-31T23:59:59Z"
  }
}
```

### Vehicle List
```
GET /api/vehicles
Query Parameters:
  - fleet_id (required): Fleet identifier
  - page (optional, default: 1): Page number
  - page_size (optional, default: 20, max: 100): Items per page

Response: 200 OK
{
  "vehicles": [
    {
      "id": 1,
      "name": "Truck-001",
      "make": "Ford",
      "model": "F-150",
      "year": 2022,
      "vin": "1FTFW1E84MFA12345",
      "driver_name": "John Doe",
      "last_trip_time": "2024-01-15T14:30:00Z"
    }
  ],
  "pagination": {
    "page": 1,
    "page_size": 20,
    "total_items": 50,
    "total_pages": 3
  }
}
```

### Vehicle Details
```
GET /api/vehicles/{id}
Query Parameters:
  - start_date (optional): ISO 8601 date-time
  - end_date (optional): ISO 8601 date-time

Response: 200 OK
{
  "vehicle": { /* VehicleSummary */ },
  "trip_history": [
    {
      "id": 123,
      "vehicle_name": "Truck-001",
      "driver_name": "John Doe",
      "start_time": "2024-01-15T08:00:00Z",
      "end_time": "2024-01-15T10:30:00Z",
      "duration_minutes": 150,
      "distance_km": 85.5
    }
  ],
  "total_trips": 45
}
```

### Trip Analytics
```
GET /api/trips/analytics
Query Parameters:
  - fleet_id (required): Fleet identifier
  - start_date (optional): ISO 8601 date-time
  - end_date (optional): ISO 8601 date-time

Response: 200 OK
{
  "total_distance_km": 12500.50,
  "total_duration_hours": 850.25,
  "average_distance_km": 45.30,
  "average_duration_minutes": 65.5,
  "average_speed_kmh": 42.8,
  "total_idle_time_hours": 125.5,
  "trip_count": 1250,
  "time_range": {
    "start_date": "2024-01-01T00:00:00Z",
    "end_date": "2024-01-31T23:59:59Z"
  }
}
```

### Trip Details
```
GET /api/trips/{id}

Response: 200 OK
{
  "id": 123,
  "vehicle_id": 1,
  "vehicle_name": "Truck-001",
  "driver_id": 5,
  "driver_name": "John Doe",
  "start_time": "2024-01-15T08:00:00Z",
  "end_time": "2024-01-15T10:30:00Z",
  "duration_minutes": 150,
  "distance_km": 85.5,
  "max_speed_kmh": 95.2,
  "avg_speed_kmh": 34.2,
  "idle_time_minutes": 15.5,
  "start_location": {
    "latitude": 40.7128,
    "longitude": -74.0060,
    "timestamp": "2024-01-15T08:00:00Z"
  },
  "end_location": {
    "latitude": 40.7589,
    "longitude": -73.9851,
    "timestamp": "2024-01-15T10:30:00Z"
  },
  "route": [
    {
      "latitude": 40.7128,
      "longitude": -74.0060,
      "timestamp": "2024-01-15T08:00:00Z"
    }
    // ... more GPS points
  ]
}
```

### Recent Trips
```
GET /api/trips/recent
Query Parameters:
  - fleet_id (required): Fleet identifier
  - limit (optional, default: 50, max: 100): Number of trips
  - vehicle_id (optional): Filter by vehicle
  - driver_id (optional): Filter by driver

Response: 200 OK
[
  {
    "id": 123,
    "vehicle_name": "Truck-001",
    "driver_name": "John Doe",
    "start_time": "2024-01-15T08:00:00Z",
    "end_time": "2024-01-15T10:30:00Z",
    "duration_minutes": 150,
    "distance_km": 85.5
  }
]
```

### Driver Performance
```
GET /api/drivers/performance
Query Parameters:
  - fleet_id (required): Fleet identifier
  - start_date (optional): ISO 8601 date-time
  - end_date (optional): ISO 8601 date-time
  - sort_by (optional): trip_count, distance, avg_speed, max_speed, idle_time
  - order (optional, default: desc): asc or desc

Response: 200 OK
[
  {
    "driver_id": 5,
    "driver_name": "John Doe",
    "trip_count": 45,
    "total_distance_km": 2150.5,
    "avg_speed_kmh": 42.3,
    "max_speed_kmh": 98.5,
    "total_idle_hours": 12.5
  }
]
```

### Health Check
```
GET /health

Response: 200 OK
{
  "status": "healthy",
  "database": "connected",
  "timestamp": "2024-01-15T12:00:00Z"
}
```

## Error Handling

### Error Response Format
All errors follow a consistent JSON structure:

```json
{
  "error": "error_type",
  "message": "Human-readable error message",
  "details": {
    "field_name": "Specific field error"
  }
}
```

### HTTP Status Codes
- **200 OK**: Successful request
- **400 Bad Request**: Invalid parameters or validation errors
- **404 Not Found**: Resource not found
- **500 Internal Server Error**: Server-side errors

### Common Error Types
- `invalid_parameters`: Query parameters are invalid
- `validation_error`: Request validation failed
- `not_found`: Requested resource doesn't exist
- `internal_error`: Server-side error occurred

## Database Queries

### Key Query Patterns

#### Fleet Overview Queries
```sql
-- Total vehicle count
SELECT COUNT(*) FROM vehicles WHERE fleet_id = $1;

-- Active vehicles (trips in last 24 hours)
SELECT COUNT(DISTINCT vehicle_id) 
FROM trips 
WHERE fleet_id = $1 AND end_time >= NOW() - INTERVAL '24 hours';

-- Trip count for date range
SELECT COUNT(*) 
FROM trips 
WHERE fleet_id = $1 AND end_time BETWEEN $2 AND $3;
```

#### Trip Analytics Query
```sql
SELECT 
    COUNT(*) as trip_count,
    SUM(distance_meters) / 1000.0 as total_distance_km,
    SUM(duration_seconds) / 3600.0 as total_duration_hours,
    AVG(distance_meters) / 1000.0 as avg_distance_km,
    AVG(duration_seconds) / 60.0 as avg_duration_minutes,
    AVG(avg_speed_kmh) as avg_speed_kmh,
    SUM(idle_time_seconds) / 3600.0 as total_idle_hours
FROM trips
WHERE fleet_id = $1 AND end_time BETWEEN $2 AND $3;
```

#### Driver Performance Query
```sql
SELECT 
    d.id as driver_id,
    d.name as driver_name,
    COUNT(t.id) as trip_count,
    SUM(t.distance_meters) / 1000.0 as total_distance_km,
    AVG(t.avg_speed_kmh) as avg_speed_kmh,
    MAX(t.max_speed_kmh) as max_speed_kmh,
    SUM(t.idle_time_seconds) / 3600.0 as total_idle_hours
FROM drivers d
LEFT JOIN trips t ON d.id = t.driver_id
WHERE d.fleet_id = $1 AND t.end_time BETWEEN $2 AND $3
GROUP BY d.id, d.name
ORDER BY %s %s;  -- Dynamic sort_by and order
```

#### Trip Route Query
```sql
SELECT latitude, longitude, timestamp
FROM gps_pings
WHERE trip_id = $1
ORDER BY timestamp ASC;
```

### Database Indexes
Required indexes for optimal performance:

```sql
CREATE INDEX idx_trips_fleet_end_time ON trips(fleet_id, end_time);
CREATE INDEX idx_trips_vehicle_end_time ON trips(vehicle_id, end_time);
CREATE INDEX idx_trips_driver_end_time ON trips(driver_id, end_time);
CREATE INDEX idx_gps_pings_trip_timestamp ON gps_pings(trip_id, timestamp);
CREATE INDEX idx_vehicles_fleet ON vehicles(fleet_id);
```

## Middleware

### CORS Middleware
Handles cross-origin requests from the frontend.

```go
func CORSMiddleware(allowedOrigins []string) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            origin := r.Header.Get("Origin")
            if isAllowedOrigin(origin, allowedOrigins) {
                w.Header().Set("Access-Control-Allow-Origin", origin)
                w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
                w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
            }
            
            if r.Method == "OPTIONS" {
                w.WriteHeader(http.StatusOK)
                return
            }
            
            next.ServeHTTP(w, r)
        })
    }
}
```

### Logging Middleware
Logs all incoming requests with timing information.

```go
func LoggingMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        start := time.Now()
        
        log.Printf("Started %s %s from %s", r.Method, r.URL.Path, r.RemoteAddr)
        
        next.ServeHTTP(w, r)
        
        log.Printf("Completed %s %s in %v", r.Method, r.URL.Path, time.Since(start))
    })
}
```

## Configuration

### Environment Variables
```
# Server Configuration
PORT=8080
ENVIRONMENT=development

# Database Configuration
DATABASE_URL=postgresql://user:password@host:5432/database
DB_MAX_CONNECTIONS=25
DB_CONNECTION_TIMEOUT=10s

# CORS Configuration
ALLOWED_ORIGINS=http://localhost:3000,https://dashboard.example.com

# Default Fleet ID (for development)
DEFAULT_FLEET_ID=1
```

## Testing Strategy

### Unit Tests
- Test service layer business logic with mocked repositories
- Test date range calculations and aggregations
- Test pagination logic
- Test sorting and filtering logic

### Integration Tests
- Test repository layer with test database
- Verify SQL queries return correct results
- Test database connection pooling
- Test query performance with realistic data volumes

### API Tests
- Test all endpoints with valid inputs
- Test error handling with invalid inputs
- Test pagination boundaries
- Test date range edge cases
- Test CORS headers

### Performance Tests
- Load test with 10,000+ trips
- Verify response times under 2 seconds
- Test concurrent request handling
- Monitor database connection pool usage

## Deployment Considerations

### Database Connection Pooling
- Max connections: 25 (configurable)
- Idle connections: 12
- Connection lifetime: 1 hour
- Connection timeout: 10 seconds

### Graceful Shutdown
- 30-second timeout for in-flight requests
- Close database connections cleanly
- Log shutdown events

### Health Checks
- Database connectivity check
- Return 503 if database is unavailable
- Include timestamp in health response

### Logging
- Log all incoming requests
- Log database errors
- Log slow queries (>1 second)
- Use structured logging format

## Future Enhancements

### Phase 2 (Planned)
- **Query Caching**: Redis-based caching for heavy aggregation queries (trip analytics, driver performance)
- **Real-time Location Tracking**: WebSocket support for live vehicle positions
- **Live Trip Monitoring**: In-progress trip tracking and updates
- **Push Notifications**: Event-based alerts for fleet managers
- **Geofencing**: Location-based alerts and zone monitoring

### Phase 3 (Future)
- Advanced analytics (fuel efficiency, maintenance predictions)
- Custom report generation and scheduling
- Data export capabilities (CSV, PDF reports)
- Multi-fleet support with role-based access control
- Mobile app API endpoints
