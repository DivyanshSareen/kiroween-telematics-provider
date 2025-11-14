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

## How It Works

### Trip Detection Algorithm

The service processes GPS pings in chronological order and identifies trip boundaries based on:
1. **Time Gaps**: A new trip starts when the time gap between consecutive pings exceeds the configured threshold
2. **Stationary Periods**: A trip ends when a vehicle remains stationary (within the distance threshold) for longer than the configured duration
3. **Minimum Requirements**: Trips must have at least 2 pings and meet the minimum distance threshold

### Handling Ongoing Trips

The service is designed to handle ongoing trips correctly to prevent premature trip closure:

**Processing Window**: The service excludes recent GPS pings within the processing window (default: 15 minutes) from analysis. This ensures that:
- Active trips are not prematurely closed
- Vehicles that are still moving have their pings remain unassigned until enough time has passed
- The next processing run will include these pings once they fall outside the processing window

**Example Scenario**:
- Current time: 10:30 AM
- Processing window: 15 minutes
- Cutoff time: 10:15 AM
- A vehicle has pings at: 10:00, 10:05, 10:10, 10:15, 10:20, 10:25
- **Processed**: Pings at 10:00, 10:05, 10:10 (before cutoff)
- **Excluded**: Pings at 10:15, 10:20, 10:25 (within processing window, remain unassigned)
- **Next run** (10:35 AM): The previously excluded pings will be processed if the trip has ended

**Why This Matters**:
- Prevents splitting a single trip into multiple trip records
- Ensures accurate trip end times and metrics
- Allows the system to wait for the time gap threshold to be exceeded before finalizing a trip

**Configuration**: Adjust `PROCESSING_WINDOW_MINUTES` based on your `TIME_GAP_THRESHOLD_MINUTES`. A good rule of thumb is to set the processing window equal to or slightly larger than the time gap threshold.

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

## Logging

The service uses structured JSON logging for easy parsing and monitoring. All log entries include:
- Timestamp (RFC3339 format)
- Log level (DEBUG, INFO, WARN, ERROR)
- Message
- Contextual fields (vehicle_id, trip_id, ping_count, etc.)
- Error details and stack traces (for ERROR level)

### Log Levels
- **DEBUG**: Detailed information for debugging (trip candidates, intermediate calculations)
- **INFO**: General informational messages (processing start/complete, trip creation)
- **WARN**: Warning messages for non-critical issues
- **ERROR**: Error messages with full context and stack traces

### Example Log Output
```json
{"timestamp":"2024-01-15T10:30:45Z","level":"INFO","message":"Trip created successfully","fields":{"trip_id":12345,"vehicle_id":100,"driver_id":50,"fleet_id":10,"ping_count":25,"distance_meters":15420.5,"duration_seconds":1800,"avg_speed_kmh":30.84,"max_speed_kmh":65.2,"idle_time_seconds":120}}
```

### Exit Codes
- `0`: Success
- `1`: Configuration error
- `2`: Database connection error
- `3`: Reprocessing error
- `4`: Processing error

## Building

### Using the Build Script
```bash
cd trip-insights-service
./build.sh
```

### Manual Build
```bash
cd trip-insights-service
go mod download
go build -o bin/trip-insights-service cmd/trip-insights-service/main.go
```

## Usage

### Normal Mode
Process unassigned GPS pings and create trips:
```bash
./bin/trip-insights-service
```

### Reprocessing Mode

Reprocess all historical data:
```bash
./bin/trip-insights-service --reprocess
```

Reprocess specific time range:
```bash
./bin/trip-insights-service \
  --reprocess \
  --start-time=2024-01-01T00:00:00Z \
  --end-time=2024-01-31T23:59:59Z
```

Using environment variables:
```bash
REPROCESS_MODE=true \
REPROCESS_START_TIME=2024-01-01T00:00:00Z \
REPROCESS_END_TIME=2024-01-31T23:59:59Z \
./bin/trip-insights-service
```

### Custom Configuration
Override default thresholds:
```bash
TIME_GAP_THRESHOLD_MINUTES=20 \
STATIONARY_DISTANCE_METERS=100 \
PROCESSING_WINDOW_MINUTES=30 \
./bin/trip-insights-service
```

## Deployment

### Option 1: Cron Job

Add to crontab to run every 5 minutes:
```bash
*/5 * * * * /usr/local/bin/trip-insights-service >> /var/log/trip-insights.log 2>&1
```

With environment variables from file:
```bash
*/5 * * * * cd /opt/trip-insights && source .env && ./bin/trip-insights-service >> /var/log/trip-insights.log 2>&1
```

### Option 2: Kubernetes CronJob

Create a Kubernetes CronJob manifest:

```yaml
apiVersion: batch/v1
kind: CronJob
metadata:
  name: trip-insights-service
  namespace: telematics
spec:
  schedule: "*/5 * * * *"
  successfulJobsHistoryLimit: 3
  failedJobsHistoryLimit: 3
  concurrencyPolicy: Forbid
  jobTemplate:
    spec:
      template:
        spec:
          containers:
          - name: trip-insights
            image: trip-insights-service:latest
            imagePullPolicy: Always
            env:
            - name: DATABASE_URL
              valueFrom:
                secretKeyRef:
                  name: db-credentials
                  key: url
            - name: TIME_GAP_THRESHOLD_MINUTES
              value: "15"
            - name: STATIONARY_DISTANCE_METERS
              value: "50"
            - name: STATIONARY_DURATION_MINUTES
              value: "10"
            - name: MINIMUM_TRIP_DISTANCE_METERS
              value: "100"
            - name: PROCESSING_WINDOW_MINUTES
              value: "15"
            - name: LOG_LEVEL
              value: "info"
            resources:
              requests:
                memory: "256Mi"
                cpu: "100m"
              limits:
                memory: "512Mi"
                cpu: "500m"
          restartPolicy: OnFailure
```

Apply the manifest:
```bash
kubectl apply -f trip-insights-cronjob.yaml
```

### Option 3: Systemd Timer

Create a systemd service file `/etc/systemd/system/trip-insights.service`:

```ini
[Unit]
Description=Trip Insights Service
After=network.target postgresql.service

[Service]
Type=oneshot
User=telematics
WorkingDirectory=/opt/trip-insights
EnvironmentFile=/opt/trip-insights/.env
ExecStart=/opt/trip-insights/bin/trip-insights-service
StandardOutput=journal
StandardError=journal
SyslogIdentifier=trip-insights

[Install]
WantedBy=multi-user.target
```

Create a systemd timer file `/etc/systemd/system/trip-insights.timer`:

```ini
[Unit]
Description=Trip Insights Service Timer
Requires=trip-insights.service

[Timer]
OnCalendar=*:0/5
Persistent=true
Unit=trip-insights.service

[Install]
WantedBy=timers.target
```

Enable and start the timer:
```bash
sudo systemctl daemon-reload
sudo systemctl enable trip-insights.timer
sudo systemctl start trip-insights.timer
sudo systemctl status trip-insights.timer
```

View logs:
```bash
sudo journalctl -u trip-insights.service -f
```

## Monitoring and Alerting

### Recommended Metrics to Monitor
- Processing duration (should complete within 5 minutes)
- Number of trips created per run
- Number of pings processed per run
- Error rate and types
- Database connection health

### Log Monitoring
Use log aggregation tools (e.g., ELK Stack, Splunk, CloudWatch) to:
- Alert on ERROR level logs
- Track processing statistics over time
- Identify vehicles with processing failures
- Monitor database performance

### Health Checks
The service exits with specific codes for different failure types:
- Exit code 0: Success
- Exit code 1: Configuration error
- Exit code 2: Database connection error
- Exit code 3: Reprocessing error
- Exit code 4: Processing error

Use these exit codes in your monitoring system to categorize failures.

## Database Requirements

### Required Tables
- `gps_pings`: GPS ping data with trip_id column
- `trips`: Trip records with PostGIS geometry fields
- `vehicles`: Vehicle information with fleet_id

### Required Indexes
For optimal performance, ensure these indexes exist:
```sql
CREATE INDEX idx_gps_pings_vehicle_timestamp ON gps_pings(vehicle_id, timestamp);
CREATE INDEX idx_gps_pings_trip_id ON gps_pings(trip_id);
CREATE INDEX idx_gps_pings_unassigned ON gps_pings(vehicle_id, timestamp) WHERE trip_id IS NULL;
CREATE INDEX idx_trips_vehicle_time ON trips(vehicle_id, start_time, end_time);
```

### PostGIS Extension
Ensure PostGIS is enabled:
```sql
CREATE EXTENSION IF NOT EXISTS postgis;
```

## Development

This service is part of the vehicle telematics system and requires:
- PostgreSQL with PostGIS extension
- Existing `gps_pings`, `trips`, and `vehicles` tables
- Go 1.21 or higher

## License

See LICENSE file in the root of the repository.
