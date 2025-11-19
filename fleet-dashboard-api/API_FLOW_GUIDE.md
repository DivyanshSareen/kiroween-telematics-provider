# Fleet Dashboard API - API Flow Guide

This guide demonstrates the complete API flow for the Fleet Dashboard API, including all seven endpoints for driver management, vehicle monitoring, trip tracking, and GPS location tracking.

## Base URL

```
http://localhost:8080
```

## Prerequisites

Before using the Fleet Dashboard API, ensure:

1. **Fleet Auth Service is configured:** Set `AUTH_SERVICE_URL` in your `.env` file
   - Development: `http://localhost:8081` (if running locally)
   - Production: `https://fleet-auth-service.onrender.com`

2. **You have a valid JWT token:** Obtain by logging in through the Fleet Auth Service as a fleet manager

3. **Restart the service** after updating the `.env`

---

## API Flows

### 0. Health Check

Check API and database connectivity status. No authentication required.

**Endpoint:** `GET /health`

**Request:**
```bash
curl --location 'http://localhost:8080/health'
```

**Response:**
```json
{
  "status": "healthy",
  "database": "connected",
  "timestamp": "2024-01-15T12:00:00Z"
}
```

---

## Driver Management

### 1. List Drivers (Paginated)

Get a paginated list of all drivers in your fleet with basic information and active status.

**Endpoint:** `GET /api/drivers`

**Query Parameters:**
- `page` (optional): Page number, default 1, minimum 1
- `page_size` (optional): Items per page, default 20, range 1-100

**Request:**
```bash
curl --location 'http://localhost:8080/api/drivers?page=1&page_size=20' \
--header 'Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...'
```

**Response:**
```json
{
  "drivers": [
    {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "name": "John Doe",
      "phone_number": "+1-555-0123",
      "vehicle_id": 1,
      "is_active": true
    },
    {
      "id": "660e8400-e29b-41d4-a716-446655440001",
      "name": "Jane Smith",
      "phone_number": "+1-555-0124",
      "vehicle_id": null,
      "is_active": true
    }
  ],
  "pagination": {
    "page": 1,
    "page_size": 20,
    "total_items": 45,
    "total_pages": 3
  }
}
```

---

### 2. Get Driver Details

Get detailed information about a specific driver including aggregate metrics, assigned vehicle, and last known GPS location.

**Endpoint:** `GET /api/drivers/{id}`

**Path Parameters:**
- `id` (required): Driver UUID

**Request:**
```bash
curl --location 'http://localhost:8080/api/drivers/550e8400-e29b-41d4-a716-446655440000' \
--header 'Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...'
```

**Response:**
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "name": "John Doe",
  "phone_number": "+1-555-0123",
  "vehicle_id": 1,
  "vehicle_name": "Truck-001",
  "is_active": true,
  "total_trips": 45,
  "last_location": {
    "latitude": 40.7128,
    "longitude": -74.0060,
    "timestamp": "2024-01-15T14:30:00Z"
  }
}
```

**Response (Driver without vehicle):**
```json
{
  "id": "660e8400-e29b-41d4-a716-446655440001",
  "name": "Jane Smith",
  "phone_number": "+1-555-0124",
  "vehicle_id": null,
  "vehicle_name": null,
  "is_active": true,
  "total_trips": 12,
  "last_location": null
}
```

---

## Vehicle Management

### 3. List Vehicles (Paginated)

Get a paginated list of all vehicles in your fleet with specifications and assigned driver information.

**Endpoint:** `GET /api/vehicles`

**Query Parameters:**
- `page` (optional): Page number, default 1, minimum 1
- `page_size` (optional): Items per page, default 20, range 1-100

**Request:**
```bash
curl --location 'http://localhost:8080/api/vehicles?page=1&page_size=20' \
--header 'Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...'
```

**Response:**
```json
{
  "vehicles": [
    {
      "id": 1,
      "name": "Truck-001",
      "vin": "1FTFW1E84MFA12345",
      "make": "Ford",
      "model": "F-150",
      "year": 2022,
      "driver_name": "John Doe"
    },
    {
      "id": 2,
      "name": "Van-002",
      "vin": "2FTFW1E84MFA12346",
      "make": "Mercedes",
      "model": "Sprinter",
      "year": 2023,
      "driver_name": null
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

### 4. Get Vehicle Details

Get detailed information about a specific vehicle including assigned driver, aggregate trip metrics, and last known GPS location.

**Endpoint:** `GET /api/vehicles/{id}`

**Path Parameters:**
- `id` (required): Vehicle ID

**Request:**
```bash
curl --location 'http://localhost:8080/api/vehicles/1' \
--header 'Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...'
```

**Response:**
```json
{
  "id": 1,
  "name": "Truck-001",
  "vin": "1FTFW1E84MFA12345",
  "make": "Ford",
  "model": "F-150",
  "year": 2022,
  "driver_id": "550e8400-e29b-41d4-a716-446655440000",
  "driver_name": "John Doe",
  "driver_phone": "+1-555-0123",
  "total_trips": 45,
  "last_location": {
    "latitude": 40.7128,
    "longitude": -74.0060,
    "timestamp": "2024-01-15T14:30:00Z"
  }
}
```

**Response (Vehicle without driver):**
```json
{
  "id": 2,
  "name": "Van-002",
  "vin": "2FTFW1E84MFA12346",
  "make": "Mercedes",
  "model": "Sprinter",
  "year": 2023,
  "driver_id": null,
  "driver_name": null,
  "driver_phone": null,
  "total_trips": 0,
  "last_location": null
}
```

---

## Trip Tracking

### 5. List Trips (Paginated)

Get a paginated list of trips sorted by most recent first. Shows trip summaries with basic metrics.

**Endpoint:** `GET /api/trips`

**Query Parameters:**
- `page` (optional): Page number, default 1, minimum 1
- `page_size` (optional): Items per page, default 20, range 1-100

**Request:**
```bash
curl --location 'http://localhost:8080/api/trips?page=1&page_size=20' \
--header 'Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...'
```

**Response:**
```json
{
  "trips": [
    {
      "id": 123,
      "vehicle_name": "Truck-001",
      "driver_name": "John Doe",
      "start_time": "2024-01-15T08:00:00Z",
      "end_time": "2024-01-15T10:30:00Z",
      "duration_minutes": 150.0,
      "distance_km": 85.5
    },
    {
      "id": 122,
      "vehicle_name": "Van-002",
      "driver_name": "Jane Smith",
      "start_time": "2024-01-15T07:00:00Z",
      "end_time": "2024-01-15T09:15:00Z",
      "duration_minutes": 135.0,
      "distance_km": 72.3
    }
  ],
  "pagination": {
    "page": 1,
    "page_size": 20,
    "total_items": 1250,
    "total_pages": 63
  }
}
```

---

### 6. Get Trip Details

Get complete information about a specific trip including all metrics, vehicle and driver information, and the complete GPS route as a polyline.

**Endpoint:** `GET /api/trips/{id}`

**Path Parameters:**
- `id` (required): Trip ID

**Request:**
```bash
curl --location 'http://localhost:8080/api/trips/123' \
--header 'Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...'
```

**Response:**
```json
{
  "id": 123,
  "vehicle_id": 1,
  "vehicle_name": "Truck-001",
  "driver_id": "550e8400-e29b-41d4-a716-446655440000",
  "driver_name": "John Doe",
  "start_time": "2024-01-15T08:00:00Z",
  "end_time": "2024-01-15T10:30:00Z",
  "duration_minutes": 150.0,
  "distance_km": 85.5,
  "max_speed_kmh": 95.2,
  "avg_speed_kmh": 34.2,
  "idle_time_minutes": 15.5,
  "start_location": {
    "latitude": 40.7128,
    "longitude": -74.0060
  },
  "end_location": {
    "latitude": 40.7589,
    "longitude": -73.9851
  },
  "route": [
    {
      "latitude": 40.7128,
      "longitude": -74.0060
    },
    {
      "latitude": 40.7200,
      "longitude": -74.0000
    },
    {
      "latitude": 40.7300,
      "longitude": -73.9950
    },
    {
      "latitude": 40.7589,
      "longitude": -73.9851
    }
  ]
}
```

---

## GPS Tracking

### 7. Get Driver GPS Tracking

Get GPS tracking data for a specific driver over a date range (maximum 5 days). Returns individual GPS pings ordered chronologically.

**Endpoint:** `GET /api/drivers/{id}/gps-tracking`

**Path Parameters:**
- `id` (required): Driver UUID

**Query Parameters:**
- `start_date` (required): Start date in ISO 8601 format
- `end_date` (required): End date in ISO 8601 format (must be after start_date, max 5 days range)

**Request:**
```bash
curl --location 'http://localhost:8080/api/drivers/550e8400-e29b-41d4-a716-446655440000/gps-tracking?start_date=2024-01-15T00:00:00Z&end_date=2024-01-20T23:59:59Z' \
--header 'Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...'
```

**Response:**
```json
{
  "driver_id": "550e8400-e29b-41d4-a716-446655440000",
  "driver_name": "John Doe",
  "driver_phone": "+1-555-0123",
  "vehicle_id": 1,
  "vehicle_name": "Truck-001",
  "start_date": "2024-01-15T00:00:00Z",
  "end_date": "2024-01-20T23:59:59Z",
  "gps_points": [
    {
      "latitude": 40.7128,
      "longitude": -74.0060,
      "timestamp": "2024-01-15T08:00:00Z"
    },
    {
      "latitude": 40.7200,
      "longitude": -74.0000,
      "timestamp": "2024-01-15T08:05:00Z"
    },
    {
      "latitude": 40.7300,
      "longitude": -73.9950,
      "timestamp": "2024-01-15T08:10:00Z"
    }
  ]
}
```

**Response (No GPS data for date range):**
```json
{
  "driver_id": "550e8400-e29b-41d4-a716-446655440000",
  "driver_name": "John Doe",
  "driver_phone": "+1-555-0123",
  "vehicle_id": 1,
  "vehicle_name": "Truck-001",
  "start_date": "2024-01-15T00:00:00Z",
  "end_date": "2024-01-20T23:59:59Z",
  "gps_points": []
}
```

---

## Error Responses

### 400 Bad Request - Invalid Pagination

```json
{
  "error": "Invalid page size. Must be between 1 and 100"
}
```

### 400 Bad Request - Invalid Date Range

```json
{
  "error": "End date must be after start date"
}
```

### 400 Bad Request - Date Range Too Large

```json
{
  "error": "Date range exceeds maximum allowed range of 5 days"
}
```

### 401 Unauthorized - Missing Token

```json
{
  "error": "Authorization header required"
}
```

### 401 Unauthorized - Invalid Token

```json
{
  "error": "Invalid or expired JWT token"
}
```

### 403 Forbidden - Wrong Role

```json
{
  "error": "Fleet manager role required"
}
```

### 403 Forbidden - Wrong Fleet

```json
{
  "error": "Access denied to resource from different fleet"
}
```

### 404 Not Found - Driver

```json
{
  "error": "Driver not found"
}
```

### 404 Not Found - Vehicle

```json
{
  "error": "Vehicle not found"
}
```

### 404 Not Found - Trip

```json
{
  "error": "Trip not found"
}
```

### 500 Internal Server Error

```json
{
  "error": "An unexpected error occurred"
}
```

---

## Complete Workflow Example

### Scenario: Fleet Manager Monitors Fleet Operations

1. **Authenticate as Fleet Manager**
   - Login through Fleet Auth Service
   - Receive JWT access token with `fleet_manager` role
   - Token contains `fleet_id` for data isolation

2. **View Driver Roster**
   - List all drivers with pagination
   - See which drivers have assigned vehicles
   - Check driver active status

3. **Check Driver Details**
   - Get detailed info for specific driver
   - View total trips completed
   - See last known GPS location
   - Check assigned vehicle information

4. **Monitor Vehicle Fleet**
   - List all vehicles with pagination
   - See which vehicles have assigned drivers
   - Check vehicle specifications

5. **View Vehicle Details**
   - Get detailed info for specific vehicle
   - View assigned driver information
   - See total trips completed
   - Check last known GPS location

6. **Review Recent Trips**
   - List trips sorted by most recent
   - See trip summaries with duration and distance
   - Identify active operations

7. **Analyze Trip Details**
   - Get complete trip information
   - View all metrics (speed, idle time, distance)
   - See complete GPS route as polyline
   - Verify start and end locations

8. **Track Driver in Real-Time**
   - Get GPS tracking for specific driver
   - Specify date range (up to 5 days)
   - View chronological GPS pings
   - Monitor driver movements

---

## Pagination Best Practices

- **Default Values:** page=1, page_size=20
- **Page Size Limits:** Minimum 1, Maximum 100
- **Response Metadata:** Always includes total_items and total_pages
- **Navigation:** Use pagination metadata to build UI controls

**Example - Get Second Page:**
```bash
curl --location 'http://localhost:8080/api/drivers?page=2&page_size=20' \
--header 'Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...'
```

**Example - Large Page Size:**
```bash
curl --location 'http://localhost:8080/api/vehicles?page=1&page_size=100' \
--header 'Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...'
```

---

## GPS Tracking Best Practices

- **Date Range Limit:** Maximum 5 days between start_date and end_date
- **Date Format:** ISO 8601 format with timezone (e.g., 2024-01-15T00:00:00Z)
- **Date Validation:** end_date must be after start_date
- **Empty Results:** Returns empty gps_points array if no data exists
- **Ordering:** GPS points always ordered chronologically (ascending)

**Example - Single Day:**
```bash
curl --location 'http://localhost:8080/api/drivers/550e8400-e29b-41d4-a716-446655440000/gps-tracking?start_date=2024-01-15T00:00:00Z&end_date=2024-01-15T23:59:59Z' \
--header 'Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...'
```

**Example - Maximum Range (5 days):**
```bash
curl --location 'http://localhost:8080/api/drivers/550e8400-e29b-41d4-a716-446655440000/gps-tracking?start_date=2024-01-15T00:00:00Z&end_date=2024-01-20T00:00:00Z' \
--header 'Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...'
```

---

## Data Isolation and Security

- **Fleet Isolation:** All queries automatically filter by fleet_id from JWT claims
- **Role Requirement:** Only users with `fleet_manager` role can access endpoints
- **Token Validation:** JWT signature and expiration checked on every request
- **Cross-Fleet Protection:** Cannot access data from other fleets (returns 403 or 404)

---

## Key Features

1. **Pagination:** All list endpoints support pagination (1-100 items per page)
2. **Fleet Data Isolation:** Automatic filtering by fleet_id from JWT claims
3. **Null Handling:** Graceful handling of unassigned vehicles/drivers
4. **GPS Route Data:** Complete trip routes stored as PostGIS geometries
5. **Real-Time Tracking:** GPS tracking with configurable date ranges
6. **Aggregate Metrics:** Total trips, last locations, and performance data
7. **Chronological Ordering:** Trips sorted by most recent, GPS points chronological

---

## Response Format Standards

- **Timestamps:** ISO 8601 format with UTC timezone
- **Distances:** Kilometers with 2 decimal places
- **Speeds:** Kilometers per hour with 1 decimal place
- **Durations:** Minutes as specified in field names
- **Coordinates:** Latitude/longitude as decimal degrees
- **Nullable Fields:** Explicitly null when data doesn't exist
