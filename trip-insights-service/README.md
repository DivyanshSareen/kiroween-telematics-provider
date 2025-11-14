# Trip Insights Service

A batch processing service that analyzes GPS ping data to identify logical trips and calculate comprehensive trip metrics.

## Overview

The Trip Insights Service processes unassigned GPS pings, applies configurable trip detection algorithms, and populates the trips table with enriched data including distance, speed, duration, idle time, and route geometry.

## Project Structure

```
trip-insights-service/
├── cmd/
│   └── trip-insights-service/    # Main entry point
├── internal/
│   ├── calculator/                # Trip metrics calculations
│   ├── config/                    # Configuration management
│   ├── models/                    # Data models
│   ├── repository/                # Database operations
│   └── service/                   # Business logic
├── go.mod
├── .env.example
└── README.md
```

## Configuration

Copy `.env.example` to `.env` and configure the following parameters:

### Database Configuration
- `DATABASE_URL`: PostgreSQL connection string (required)

### Trip Detection Thresholds
- `TIME_GAP_THRESHOLD_MINUTES`: Maximum time gap between pings before starting a new trip (default: 15)
- `STATIONARY_DISTANCE_METERS`: Maximum distance for a vehicle to be considered stationary (default: 50)
- `STATIONARY_DURATION_MINUTES`: Minimum stationary duration to end a trip (default: 10)
- `MINIMUM_TRIP_DISTANCE_METERS`: Minimum distance for a valid trip (default: 100)

### Processing Configuration
- `BATCH_SIZE`: Number of pings to process per batch (default: 1000)
- `PROCESSING_WINDOW_MINUTES`: Exclude recent pings within this window (default: 15)

### Reprocessing Mode
- `REPROCESS_MODE`: Enable reprocessing of historical data (default: false)
- `REPROCESS_START_TIME`: Start time for reprocessing (RFC3339 format)
- `REPROCESS_END_TIME`: End time for reprocessing (RFC3339 format)

### Logging
- `LOG_LEVEL`: Logging level (debug, info, warn, error) (default: info)

## Building

```bash
cd trip-insights-service
go mod download
go build -o bin/trip-insights-service cmd/trip-insights-service/main.go
```

## Usage

### Normal Mode
```bash
./bin/trip-insights-service
```

### Reprocessing Mode
```bash
REPROCESS_MODE=true \
REPROCESS_START_TIME=2024-01-01T00:00:00Z \
REPROCESS_END_TIME=2024-01-31T23:59:59Z \
./bin/trip-insights-service
```

## Deployment

### Cron Job
```bash
*/5 * * * * /usr/local/bin/trip-insights-service >> /var/log/trip-insights.log 2>&1
```

### Kubernetes CronJob
See deployment documentation for Kubernetes configuration examples.

## Development

This service is part of the vehicle telematics system and requires:
- PostgreSQL with PostGIS extension
- Existing `gps_pings`, `trips`, and `vehicles` tables
- Go 1.21 or higher

## License

See LICENSE file in the root of the repository.
