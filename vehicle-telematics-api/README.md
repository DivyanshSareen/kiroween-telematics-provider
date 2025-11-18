# Vehicle Telematics API

A webhook API service for receiving and storing GPS location data from vehicle telematics devices.

## Features

- Receives GPS ping data via webhook endpoint
- Validates GPS coordinates and required fields
- Stores data in PostgreSQL database
- Health check endpoint for monitoring
- Graceful shutdown handling

## Prerequisites

- Go 1.25.1 or higher
- PostgreSQL database

## Setup

1. Copy the example environment file:
```bash
cp .env.example .env
```

2. Update the `.env` file with your database credentials and JWT secret:
```
DATABASE_URL=postgres://user:password@localhost:5432/telematics?sslmode=disable
PORT=8080
LOG_LEVEL=info
DB_MAX_CONNECTIONS=10
DB_CONNECTION_TIMEOUT=30
JWT_SECRET=your-supabase-jwt-secret-here
```

3. Create the database table:
```sql
CREATE TABLE gps_pings (
    id BIGSERIAL PRIMARY KEY,
    vehicle_id BIGINT NOT NULL,
    driver_id BIGINT NOT NULL,
    latitude DOUBLE PRECISION NOT NULL,
    longitude DOUBLE PRECISION NOT NULL,
    timestamp TIMESTAMP NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

4. Install dependencies:
```bash
go mod download
```

5. Run the server:
```bash
go run cmd/server/main.go
```

## API Endpoints

### POST /api/gps

Receives GPS ping data from telematics devices. Supports both single ping and batch ingestion.

**Single Ping Request:**
```json
{
  "vehicle_id": 12345,
  "driver_id": 67890,
  "latitude": 37.7749,
  "longitude": -122.4194,
  "timestamp": "2025-11-12T10:30:00Z"
}
```

**Single Ping Success Response (201):**
```json
{
  "message": "GPS ping stored successfully",
  "id": 1
}
```

**Batch Request (Array):**
```json
[
  {
    "vehicle_id": 12345,
    "driver_id": 67890,
    "latitude": 37.7749,
    "longitude": -122.4194,
    "timestamp": "2025-11-12T10:30:00Z"
  },
  {
    "vehicle_id": 12345,
    "driver_id": 67890,
    "latitude": 37.7850,
    "longitude": -122.4294,
    "timestamp": "2025-11-12T10:31:00Z"
  }
]
```

**Batch Success Response (201):**
```json
{
  "message": "Successfully stored 2 GPS pings",
  "ids": [1, 2],
  "count": 2
}
```

**Validation Error Response (400):**
```json
{
  "error": "validation_error",
  "message": "GPS ping validation failed",
  "details": {
    "latitude": "Value must be at least -90",
    "vehicle_id": "This field is required"
  }
}
```

**Server Error Response (500):**
```json
{
  "error": "internal_error",
  "message": "Failed to store GPS ping"
}
```

### GET /health

Health check endpoint for monitoring service status.

**Success Response (200):**
```json
{
  "status": "healthy",
  "database": "connected",
  "timestamp": "2025-11-12T10:30:00Z"
}
```

**Unhealthy Response (503):**
```json
{
  "status": "unhealthy",
  "database": "disconnected",
  "timestamp": "2025-11-12T10:30:00Z"
}
```

## Validation Rules

- `vehicle_id`: Required, must be a positive integer (> 0)
- `driver_id`: Required, must be a positive integer (> 0)
- `latitude`: Required, must be between -90 and 90 degrees
- `longitude`: Required, must be between -180 and 180 degrees
- `timestamp`: Required, must be in valid ISO 8601 format

## Project Structure

```
vehicle-telematics-api/
├── cmd/
│   └── server/
│       └── main.go           # Application entry point
├── internal/
│   ├── config/
│   │   └── config.go         # Configuration management
│   ├── handler/
│   │   └── gps_handler.go    # HTTP handlers
│   ├── models/
│   │   └── gps.go            # Data models
│   ├── repository/
│   │   └── repository.go     # Database operations
│   └── service/
│       └── gps_service.go    # Business logic
├── .env.example              # Example environment variables
├── go.mod                    # Go module definition
└── go.sum                    # Go module checksums
```
