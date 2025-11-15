# Fleet Dashboard API

A RESTful API service for fleet management dashboards, providing endpoints for vehicle monitoring, trip analytics, and driver performance tracking.

## Setup

### Prerequisites

- Go 1.21 or higher
- PostgreSQL database (Supabase)
- Access to existing fleet management database with tables: fleets, vehicles, drivers, trips, gps_pings

### Installation

1. Clone the repository and navigate to the project directory:
```bash
cd fleet-dashboard-api
```

2. Install dependencies:
```bash
go mod download
```

3. Create a `.env` file based on `.env.example`:
```bash
cp .env.example .env
```

4. Update the `.env` file with your database credentials and configuration.

5. Apply database migrations to create required indexes:
```bash
psql $DATABASE_URL -f migrations/001_add_performance_indexes.sql
```

See `migrations/README.md` for more details on database migrations.

### Running the Application

```bash
go run cmd/server/main.go
```

The server will start on the port specified in your `.env` file (default: 8080).

### Building

```bash
go build -o bin/fleet-dashboard-api cmd/server/main.go
```

## Configuration

All configuration is managed through environment variables. See `.env.example` for available options:

- `PORT`: HTTP server port (default: 8080)
- `ENVIRONMENT`: Application environment (development/production)
- `DATABASE_URL`: PostgreSQL connection string
- `DB_MAX_CONNECTIONS`: Maximum database connections (default: 25)
- `DB_CONNECTION_TIMEOUT`: Database connection timeout (default: 10s)
- `ALLOWED_ORIGINS`: Comma-separated list of allowed CORS origins
- `DEFAULT_FLEET_ID`: Default fleet ID for development

## API Documentation

### Base URL

```
http://localhost:8080
```

### Endpoints

#### Health Check

Check API and database connectivity.

```bash
GET /health
```

Example:
```bash
curl http://localhost:8080/health
```

Response:
```json
{
  "status": "healthy",
  "database": "connected",
  "timestamp": "2024-01-15T12:00:00Z"
}
```

---

#### Fleet Overview

Get high-level fleet statistics and metrics.

```bash
GET /api/fleet/overview?fleet_id={fleet_id}&start_date={start_date}&end_date={end_date}
```

Query Parameters:
- `fleet_id` (required): Fleet identifier
- `start_date` (optional): ISO 8601 date-time (defaults to 30 days ago)
- `end_date` (optional): ISO 8601 date-time (defaults to now)

Example:
```bash
curl "http://localhost:8080/api/fleet/overview?fleet_id=1&start_date=2024-01-01T00:00:00Z&end_date=2024-01-31T23:59:59Z"
```

Response:
```json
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

---

#### Vehicle List

Get paginated list of all vehicles in the fleet.

```bash
GET /api/vehicles?fleet_id={fleet_id}&page={page}&page_size={page_size}
```

Query Parameters:
- `fleet_id` (required): Fleet identifier
- `page` (optional): Page number (default: 1)
- `page_size` (optional): Items per page (default: 20, max: 100)

Example:
```bash
curl "http://localhost:8080/api/vehicles?fleet_id=1&page=1&page_size=20"
```

Response:
```json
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

---

#### Vehicle Details

Get detailed information about a specific vehicle including trip history.

```bash
GET /api/vehicles/{id}?start_date={start_date}&end_date={end_date}
```

Path Parameters:
- `id` (required): Vehicle ID

Query Parameters:
- `start_date` (optional): ISO 8601 date-time (defaults to 30 days ago)
- `end_date` (optional): ISO 8601 date-time (defaults to now)

Example:
```bash
curl "http://localhost:8080/api/vehicles/1?start_date=2024-01-01T00:00:00Z&end_date=2024-01-31T23:59:59Z"
```

Response:
```json
{
  "vehicle": {
    "id": 1,
    "name": "Truck-001",
    "make": "Ford",
    "model": "F-150",
    "year": 2022,
    "vin": "1FTFW1E84MFA12345",
    "driver_name": "John Doe",
    "last_trip_time": "2024-01-15T14:30:00Z"
  },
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

---

#### Trip Analytics

Get aggregated trip statistics and metrics for the fleet.

```bash
GET /api/trips/analytics?fleet_id={fleet_id}&start_date={start_date}&end_date={end_date}
```

Query Parameters:
- `fleet_id` (required): Fleet identifier
- `start_date` (optional): ISO 8601 date-time (defaults to 30 days ago)
- `end_date` (optional): ISO 8601 date-time (defaults to now)

Example:
```bash
curl "http://localhost:8080/api/trips/analytics?fleet_id=1&start_date=2024-01-01T00:00:00Z&end_date=2024-01-31T23:59:59Z"
```

Response:
```json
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

---

#### Trip Details

Get detailed information about a specific trip including the complete route.

```bash
GET /api/trips/{id}
```

Path Parameters:
- `id` (required): Trip ID

Example:
```bash
curl http://localhost:8080/api/trips/123
```

Response:
```json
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
  ]
}
```

---

#### Recent Trips

Get a list of recent completed trips with optional filtering.

```bash
GET /api/trips/recent?fleet_id={fleet_id}&limit={limit}&vehicle_id={vehicle_id}&driver_id={driver_id}
```

Query Parameters:
- `fleet_id` (required): Fleet identifier
- `limit` (optional): Number of trips to return (default: 50, max: 100)
- `vehicle_id` (optional): Filter by specific vehicle
- `driver_id` (optional): Filter by specific driver

Examples:
```bash
# Get 50 most recent trips
curl "http://localhost:8080/api/trips/recent?fleet_id=1"

# Get recent trips for a specific vehicle
curl "http://localhost:8080/api/trips/recent?fleet_id=1&vehicle_id=1&limit=20"

# Get recent trips for a specific driver
curl "http://localhost:8080/api/trips/recent?fleet_id=1&driver_id=5&limit=20"
```

Response:
```json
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

---

#### Driver Performance

Get performance metrics for all drivers in the fleet.

```bash
GET /api/drivers/performance?fleet_id={fleet_id}&start_date={start_date}&end_date={end_date}&sort_by={sort_by}&order={order}
```

Query Parameters:
- `fleet_id` (required): Fleet identifier
- `start_date` (optional): ISO 8601 date-time (defaults to 30 days ago)
- `end_date` (optional): ISO 8601 date-time (defaults to now)
- `sort_by` (optional): Sort field - `trip_count`, `distance`, `avg_speed`, `max_speed`, `idle_time` (default: `trip_count`)
- `order` (optional): Sort order - `asc` or `desc` (default: `desc`)

Examples:
```bash
# Get driver performance sorted by trip count
curl "http://localhost:8080/api/drivers/performance?fleet_id=1&start_date=2024-01-01T00:00:00Z&end_date=2024-01-31T23:59:59Z"

# Get driver performance sorted by distance
curl "http://localhost:8080/api/drivers/performance?fleet_id=1&sort_by=distance&order=desc"

# Get driver performance sorted by average speed
curl "http://localhost:8080/api/drivers/performance?fleet_id=1&sort_by=avg_speed&order=asc"
```

Response:
```json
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

---

### Error Responses

All endpoints return consistent error responses with appropriate HTTP status codes.

#### 400 Bad Request

Invalid parameters or validation errors.

```json
{
  "error": "invalid_parameters",
  "message": "End date must be after start date",
  "details": {
    "end_date": "Must be greater than or equal to start_date"
  }
}
```

#### 404 Not Found

Requested resource doesn't exist.

```json
{
  "error": "not_found",
  "message": "Vehicle with ID 999 not found"
}
```

#### 500 Internal Server Error

Server-side error occurred.

```json
{
  "error": "internal_error",
  "message": "An unexpected error occurred"
}
```

---

### Response Format Standards

- All timestamps are in ISO 8601 format with UTC timezone
- Distances are in kilometers with 2 decimal places
- Speeds are in kilometers per hour with 1 decimal place
- Durations are in minutes or hours as specified in the field name
- All numeric values use consistent precision formatting

## Example Usage Scenarios

### Scenario 1: Daily Fleet Status Check

Check overall fleet health and activity for today:

```bash
# Get fleet overview for the last 24 hours
curl "http://localhost:8080/api/fleet/overview?fleet_id=1"

# Check which vehicles are active
curl "http://localhost:8080/api/vehicles?fleet_id=1&page=1&page_size=50"

# View recent trip activity
curl "http://localhost:8080/api/trips/recent?fleet_id=1&limit=20"
```

### Scenario 2: Monthly Performance Report

Generate monthly analytics and driver performance metrics:

```bash
# Get trip analytics for January 2024
curl "http://localhost:8080/api/trips/analytics?fleet_id=1&start_date=2024-01-01T00:00:00Z&end_date=2024-01-31T23:59:59Z"

# Get driver performance rankings
curl "http://localhost:8080/api/drivers/performance?fleet_id=1&start_date=2024-01-01T00:00:00Z&end_date=2024-01-31T23:59:59Z&sort_by=distance&order=desc"

# Get fleet overview for the month
curl "http://localhost:8080/api/fleet/overview?fleet_id=1&start_date=2024-01-01T00:00:00Z&end_date=2024-01-31T23:59:59Z"
```

### Scenario 3: Vehicle Investigation

Investigate a specific vehicle's activity and trip history:

```bash
# Get vehicle details and trip history
curl "http://localhost:8080/api/vehicles/1?start_date=2024-01-01T00:00:00Z&end_date=2024-01-31T23:59:59Z"

# Get recent trips for this vehicle
curl "http://localhost:8080/api/trips/recent?fleet_id=1&vehicle_id=1&limit=10"

# Get detailed route information for a specific trip
curl "http://localhost:8080/api/trips/123"
```

### Scenario 4: Driver Performance Review

Review a specific driver's performance and trips:

```bash
# Get all driver performance metrics
curl "http://localhost:8080/api/drivers/performance?fleet_id=1&start_date=2024-01-01T00:00:00Z&end_date=2024-01-31T23:59:59Z"

# Get recent trips for a specific driver
curl "http://localhost:8080/api/trips/recent?fleet_id=1&driver_id=5&limit=20"

# Sort drivers by average speed to identify training needs
curl "http://localhost:8080/api/drivers/performance?fleet_id=1&sort_by=avg_speed&order=desc"
```

### Scenario 5: Trip Route Analysis

Analyze a specific trip's route and performance:

```bash
# Get complete trip details including GPS route
curl "http://localhost:8080/api/trips/123"

# The response includes:
# - Trip metrics (distance, duration, speeds, idle time)
# - Vehicle and driver information
# - Start and end locations
# - Complete GPS route with timestamps
```

### Using with jq for Pretty Output

For better readability, pipe curl output through jq:

```bash
# Pretty print fleet overview
curl -s "http://localhost:8080/api/fleet/overview?fleet_id=1" | jq '.'

# Extract specific fields
curl -s "http://localhost:8080/api/vehicles?fleet_id=1" | jq '.vehicles[] | {name, driver_name, last_trip_time}'

# Filter drivers by trip count
curl -s "http://localhost:8080/api/drivers/performance?fleet_id=1" | jq '.[] | select(.trip_count > 40)'
```

## Testing

The API includes comprehensive test scripts to validate all endpoints.

### Quick Test

Run a fast smoke test of all endpoints:

```bash
./quick-test.sh
```

### Comprehensive Test Suite

Run detailed tests with response validation:

```bash
./test-api.sh
```

See [TESTING.md](TESTING.md) for detailed testing documentation.

## Development

Project structure follows standard Go layout:

```
fleet-dashboard-api/
├── cmd/
│   └── server/          # Application entry point
├── internal/
│   ├── config/          # Configuration management
│   ├── handler/         # HTTP handlers
│   ├── service/         # Business logic
│   ├── repository/      # Data access layer
│   ├── models/          # Domain models
│   └── middleware/      # HTTP middleware
├── .env.example         # Example environment variables
├── go.mod              # Go module definition
└── README.md           # This file
```

## License

See LICENSE file for details.
