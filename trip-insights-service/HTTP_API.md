# Trip Insights Service - HTTP API

The Trip Insights Service now supports HTTP API mode for triggering trip processing on-demand.

## Running the HTTP Server

```bash
# Build the server
go build -o bin/trip-insights-server cmd/server/main.go

# Run the server (default port: 8082)
./bin/trip-insights-server

# Or with custom port
PORT=8083 ./bin/trip-insights-server
```

## API Endpoints

### Health Check

Check if the service is running.

**Endpoint:** `GET /health`

**Response:**
```json
{
  "status": "healthy",
  "service": "trip-insights-service",
  "time": "2025-11-19T08:30:00Z"
}
```

### Reprocess Trips

Delete existing trips in a time range and reprocess all GPS pings to detect trips again.

**Endpoint:** `POST /api/v1/trips/reprocess`

**Request Body:**
```json
{
  "start_time": "2025-11-01T00:00:00Z",
  "end_time": "2025-11-19T23:59:59Z"
}
```

- `start_time` and `end_time` are required in RFC3339 format
- All trips within this time range will be deleted
- All pings within this time range will be unassigned
- Trips will be re-detected from the unassigned pings

**Response:**
```json
{
  "success": true,
  "message": "Reprocessing completed successfully",
  "pings_unassigned": 1523,
  "trips_created": 12,
  "pings_assigned": 1498,
  "duration_seconds": 3.456
}
```

**Error Response:**
```json
{
  "error": "INVALID_TIME_RANGE",
  "message": "end_time must be after start_time"
}
```

**⚠️ Warning:** Reprocessing is a destructive operation that deletes existing trips. Use with caution!

### Trigger Trip Processing

Process GPS pings and detect trips for all vehicles or a specific vehicle.

**Endpoint:** `POST /api/v1/trips/process`

**Request Body (Optional):**
```json
{
  "vehicle_id": 6060499489208700781
}
```

- If `vehicle_id` is provided, only that vehicle will be processed
- If no body or empty body, all vehicles with unassigned pings will be processed

**Response:**
```json
{
  "success": true,
  "message": "Trip processing completed successfully",
  "trips_created": 5,
  "pings_assigned": 342,
  "vehicles_processed": 3,
  "vehicles_failed": 0,
  "duration_seconds": 1.234
}
```

**Error Response:**
```json
{
  "error": "PROCESSING_FAILED",
  "message": "Failed to process vehicle: database error"
}
```

## Example Usage

### Process All Vehicles

```bash
curl -X POST http://localhost:8082/api/v1/trips/process \
  -H "Content-Type: application/json"
```

### Process Specific Vehicle

```bash
curl -X POST http://localhost:8082/api/v1/trips/process \
  -H "Content-Type: application/json" \
  -d '{"vehicle_id": 6060499489208700781}'
```

### Reprocess Time Range

```bash
curl -X POST http://localhost:8082/api/v1/trips/reprocess \
  -H "Content-Type: application/json" \
  -d '{
    "start_time": "2025-11-01T00:00:00Z",
    "end_time": "2025-11-19T23:59:59Z"
  }'
```

### Health Check

```bash
curl http://localhost:8082/health
```

## Configuration

The HTTP server uses the same configuration as the CLI version:

- **PORT**: Server port (default: 8082)
- **DATABASE_URL**: PostgreSQL connection string
- **TIME_GAP_THRESHOLD_MINUTES**: Time gap to split trips (default: 30)
- **STATIONARY_DISTANCE_METERS**: Distance threshold for stationary detection (default: 50)
- **STATIONARY_DURATION_MINUTES**: Duration threshold for trip end (default: 10)
- **MINIMUM_TRIP_DISTANCE_METERS**: Minimum distance for valid trip (default: 500)
- **PROCESSING_WINDOW_MINUTES**: Exclude recent pings (default: 5)
- **LOG_LEVEL**: Logging level (default: INFO)

## Deployment

The HTTP server can be deployed as a long-running service:

```bash
# Using systemd
sudo systemctl start trip-insights-server

# Using Docker
docker run -p 8082:8082 -e DATABASE_URL=... trip-insights-server

# Using process manager
pm2 start bin/trip-insights-server --name trip-insights
```

## Integration

The HTTP API can be integrated with:

- **Cron jobs**: Schedule periodic processing
- **Webhooks**: Trigger processing when new GPS data arrives
- **Admin dashboards**: Manual trigger from UI
- **CI/CD pipelines**: Automated testing and processing

## Differences from CLI Mode

| Feature | CLI Mode | HTTP Mode |
|---------|----------|-----------|
| Execution | One-time run | Long-running server |
| Triggering | Manual/cron | HTTP API calls |
| Reprocessing | Supported (env vars) | Supported (API endpoint) |
| Logging | Stdout | Stdout (structured JSON) |
| Exit codes | Yes | N/A |
| Async processing | No | No (synchronous) |
