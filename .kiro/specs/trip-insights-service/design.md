# Design Document

## Overview

The Trip Insights Service is a batch processing application that analyzes GPS ping data to identify logical trips and calculate comprehensive trip metrics. The service processes unassigned GPS pings, applies configurable trip detection algorithms, and populates the trips table with enriched data including distance, speed, duration, idle time, and route geometry.

The service is designed as a standalone command-line application that can be executed periodically via cron or a scheduler. It processes data in batches per vehicle to ensure memory efficiency and uses database transactions to maintain data integrity.

## Architecture

### High-Level Flow

```
Unassigned GPS Pings → Trip Detector → Trip Calculator → Database Writer → Updated Trips & Pings
```

### Component Diagram

```
┌─────────────────────────────────────────────────────────────────┐
│                   Trip Insights Service                          │
│                                                                  │
│  ┌──────────────┐    ┌──────────────┐    ┌──────────────┐     │
│  │   CLI Input  │───▶│ Trip Detector│───▶│ Trip Builder │     │
│  │   Handler    │    │   Service    │    │   Service    │     │
│  └──────────────┘    └──────┬───────┘    └──────┬───────┘     │
│                             │                    │              │
│                             ▼                    ▼              │
│                      ┌──────────────┐    ┌──────────────┐     │
│                      │ GPS Ping     │    │ Trip Metrics │     │
│                      │ Repository   │    │ Calculator   │     │
│                      └──────┬───────┘    └──────┬───────┘     │
│                             │                    │              │
│                             ▼                    ▼              │
│                      ┌──────────────────────────────┐          │
│                      │   Trip Repository            │          │
│                      └──────────┬───────────────────┘          │
└─────────────────────────────────┼──────────────────────────────┘
                                  ▼
                          ┌──────────────┐
                          │  PostgreSQL  │
                          │  (Supabase)  │
                          └──────────────┘
```

### Technology Stack

- **Language**: Go 1.21+
- **Database Driver**: `github.com/lib/pq` (PostgreSQL driver)
- **Geospatial**: PostGIS functions via SQL
- **CLI Framework**: `flag` package (standard library)
- **Configuration**: Environment variables + CLI flags

## Components and Interfaces

### 1. CLI Handler

**Responsibility**: Parse command-line arguments, load configuration, and orchestrate the processing flow

**Interface**:
```go
type Config struct {
    DatabaseURL                    string
    TimeGapThresholdMinutes       int     // Default: 15
    StationaryDistanceMeters      float64 // Default: 50
    StationaryDurationMinutes     int     // Default: 10
    MinimumTripDistanceMeters     float64 // Default: 100
    BatchSize                     int     // Default: 1000 pings per batch
    ProcessingWindowMinutes       int     // Default: 15 (exclude recent pings)
    ReprocessMode                 bool    // Default: false
    ReprocessStartTime            *time.Time
    ReprocessEndTime              *time.Time
}

func LoadConfig() (*Config, error)
func (c *Config) Validate() error
```

### 2. GPS Ping Repository

**Responsibility**: Fetch and update GPS ping records from the database

**Interface**:
```go
type GPSPingRepository interface {
    // Fetch unassigned pings for a specific vehicle, ordered by timestamp
    GetUnassignedPings(vehicleID int64, excludeAfter time.Time) ([]GPSPing, error)
    
    // Get list of vehicles with unassigned pings
    GetVehiclesWithUnassignedPings(excludeAfter time.Time) ([]int64, error)
    
    // Update trip_id for a batch of pings
    AssignPingsToTrip(pingIDs []int64, tripID int64, tx *sql.Tx) error
    
    // Clear trip assignments for reprocessing
    ClearTripAssignments(startTime, endTime time.Time) error
}

type GPSPing struct {
    ID        int64
    VehicleID int64
    DriverID  int64
    Latitude  float64
    Longitude float64
    Timestamp time.Time
    TripID    *int64 // Nullable
}
```

### 3. Trip Detector Service

**Responsibility**: Apply trip detection logic to identify trip boundaries

**Interface**:
```go
type TripDetectorService interface {
    // Detect trips from a sequence of GPS pings
    DetectTrips(pings []GPSPing, config *Config) ([]TripCandidate, error)
}

type TripCandidate struct {
    VehicleID  int64
    DriverID   int64
    FleetID    int64      // Derived from vehicle lookup
    Pings      []GPSPing  // Ordered pings belonging to this trip
    StartTime  time.Time
    EndTime    time.Time
}

type TripDetector struct {
    config *Config
}

func NewTripDetector(config *Config) *TripDetector
func (d *TripDetector) DetectTrips(pings []GPSPing) ([]TripCandidate, error)
```

**Trip Detection Algorithm**:
1. Iterate through pings in chronological order
2. Start a new trip with the first ping
3. For each subsequent ping:
   - Calculate time gap from previous ping
   - Calculate distance from previous ping
   - If time gap > threshold: finalize current trip, start new trip
   - If stationary for > duration threshold: finalize current trip, start new trip
   - Otherwise: add ping to current trip
4. Filter out trips with < 2 pings or < minimum distance

### 4. Trip Metrics Calculator

**Responsibility**: Calculate all trip metrics from GPS ping sequences

**Interface**:
```go
type TripMetricsCalculator interface {
    CalculateMetrics(candidate TripCandidate) (*TripMetrics, error)
}

type TripMetrics struct {
    DurationSeconds   int
    DistanceMeters    float64
    MaxSpeedKmh       float64
    AvgSpeedKmh       float64
    IdleTimeSeconds   int
    PingCount         int
    StartLocation     *PostGISPoint
    EndLocation       *PostGISPoint
    Route             *PostGISLineString
}

type PostGISPoint struct {
    Lat float64
    Lon float64
}

type PostGISLineString struct {
    Coordinates []PostGISPoint
}
```

**Calculation Methods**:

**Distance Calculation** (Haversine Formula):
```go
func CalculateDistance(lat1, lon1, lat2, lon2 float64) float64 {
    const earthRadius = 6371000 // meters
    
    dLat := toRadians(lat2 - lat1)
    dLon := toRadians(lon2 - lon1)
    
    a := math.Sin(dLat/2)*math.Sin(dLat/2) +
         math.Cos(toRadians(lat1))*math.Cos(toRadians(lat2))*
         math.Sin(dLon/2)*math.Sin(dLon/2)
    
    c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
    
    return earthRadius * c
}
```

**Speed Calculation**:
```go
func CalculateSpeed(distanceMeters float64, durationSeconds float64) float64 {
    if durationSeconds == 0 {
        return 0
    }
    metersPerSecond := distanceMeters / durationSeconds
    return metersPerSecond * 3.6 // Convert to km/h
}
```

**Idle Time Detection**:
```go
func CalculateIdleTime(pings []GPSPing, stationaryThreshold float64) int {
    idleSeconds := 0
    for i := 1; i < len(pings); i++ {
        distance := CalculateDistance(
            pings[i-1].Latitude, pings[i-1].Longitude,
            pings[i].Latitude, pings[i].Longitude,
        )
        if distance < stationaryThreshold {
            duration := pings[i].Timestamp.Sub(pings[i-1].Timestamp)
            idleSeconds += int(duration.Seconds())
        }
    }
    return idleSeconds
}
```

### 5. Trip Repository

**Responsibility**: Persist trip records and manage trip-ping associations

**Interface**:
```go
type TripRepository interface {
    // Create a new trip record and return the trip ID
    CreateTrip(trip *Trip, tx *sql.Tx) (int64, error)
    
    // Update an existing trip with new metrics
    UpdateTrip(tripID int64, metrics *TripMetrics, tx *sql.Tx) error
    
    // Delete trips in a time range (for reprocessing)
    DeleteTrips(startTime, endTime time.Time) error
    
    // Get fleet_id for a vehicle
    GetFleetIDForVehicle(vehicleID int64) (int64, error)
}

type Trip struct {
    ID              int64
    VehicleID       int64
    DriverID        int64
    FleetID         int64
    StartTime       time.Time
    EndTime         time.Time
    DurationSeconds int
    DistanceMeters  float64
    MaxSpeedKmh     float64
    AvgSpeedKmh     float64
    IdleTimeSeconds int
    PingCount       int
    StartLocation   string // PostGIS POINT WKT
    EndLocation     string // PostGIS POINT WKT
    Route           string // PostGIS LINESTRING WKT
}
```

### 6. Trip Builder Service

**Responsibility**: Orchestrate trip creation with transactional integrity

**Interface**:
```go
type TripBuilderService interface {
    BuildAndSaveTrip(candidate TripCandidate) error
}

type TripBuilder struct {
    tripRepo       TripRepository
    pingRepo       GPSPingRepository
    metricsCalc    TripMetricsCalculator
    db             *sql.DB
}

func NewTripBuilder(
    tripRepo TripRepository,
    pingRepo GPSPingRepository,
    metricsCalc TripMetricsCalculator,
    db *sql.DB,
) *TripBuilder

func (b *TripBuilder) BuildAndSaveTrip(candidate TripCandidate) error {
    // 1. Begin transaction
    // 2. Calculate metrics
    // 3. Create trip record
    // 4. Update ping records with trip_id
    // 5. Commit transaction
    // Handle rollback on any error
}
```

### 7. Main Orchestrator

**Responsibility**: Coordinate the end-to-end processing flow

**Flow**:
```go
func main() {
    // 1. Load configuration
    config := LoadConfig()
    
    // 2. Initialize database connection
    db := InitDatabase(config.DatabaseURL)
    
    // 3. Initialize repositories and services
    pingRepo := NewGPSPingRepository(db)
    tripRepo := NewTripRepository(db)
    metricsCalc := NewTripMetricsCalculator(config)
    tripDetector := NewTripDetector(config)
    tripBuilder := NewTripBuilder(tripRepo, pingRepo, metricsCalc, db)
    
    // 4. Handle reprocessing mode if enabled
    if config.ReprocessMode {
        HandleReprocessing(config, pingRepo, tripRepo)
    }
    
    // 5. Calculate processing window cutoff
    cutoffTime := time.Now().Add(-time.Duration(config.ProcessingWindowMinutes) * time.Minute)
    
    // 6. Get list of vehicles with unassigned pings
    vehicles := pingRepo.GetVehiclesWithUnassignedPings(cutoffTime)
    
    // 7. Process each vehicle
    for _, vehicleID := range vehicles {
        ProcessVehicle(vehicleID, cutoffTime, pingRepo, tripDetector, tripBuilder)
    }
    
    // 8. Log summary statistics
    LogProcessingSummary()
}

func ProcessVehicle(
    vehicleID int64,
    cutoffTime time.Time,
    pingRepo GPSPingRepository,
    detector TripDetectorService,
    builder TripBuilderService,
) error {
    // 1. Fetch unassigned pings for vehicle
    pings := pingRepo.GetUnassignedPings(vehicleID, cutoffTime)
    
    // 2. Detect trips
    candidates := detector.DetectTrips(pings)
    
    // 3. Build and save each trip
    for _, candidate := range candidates {
        builder.BuildAndSaveTrip(candidate)
    }
    
    return nil
}
```

## Data Models

### Configuration Model
```go
type Config struct {
    DatabaseURL                    string
    TimeGapThresholdMinutes       int
    StationaryDistanceMeters      float64
    StationaryDurationMinutes     int
    MinimumTripDistanceMeters     float64
    BatchSize                     int
    ProcessingWindowMinutes       int
    ReprocessMode                 bool
    ReprocessStartTime            *time.Time
    ReprocessEndTime              *time.Time
}
```

### GPS Ping Model
```go
type GPSPing struct {
    ID        int64
    VehicleID int64
    DriverID  int64
    Latitude  float64
    Longitude float64
    Timestamp time.Time
    TripID    *int64
    CreatedAt time.Time
}
```

### Trip Model
```go
type Trip struct {
    ID              int64
    VehicleID       int64
    DriverID        int64
    FleetID         int64
    StartTime       time.Time
    EndTime         time.Time
    DurationSeconds int
    DistanceMeters  float64
    MaxSpeedKmh     float64
    AvgSpeedKmh     float64
    IdleTimeSeconds int
    PingCount       int
    StartLocation   string // WKT format: POINT(lon lat)
    EndLocation     string // WKT format: POINT(lon lat)
    Route           string // WKT format: LINESTRING(lon1 lat1, lon2 lat2, ...)
    CreatedAt       time.Time
    UpdatedAt       time.Time
}
```

## Error Handling

### Error Categories

1. **Configuration Errors**
   - Invalid environment variables
   - Missing required configuration
   - Invalid threshold values
   - Action: Log error and exit with usage message

2. **Database Connection Errors**
   - Connection failures
   - Authentication errors
   - Network timeouts
   - Action: Log error, retry with exponential backoff (max 3 attempts), exit on failure

3. **Data Processing Errors**
   - Invalid GPS coordinates
   - Corrupted ping data
   - Calculation errors (division by zero, etc.)
   - Action: Log error with context, skip problematic data, continue processing

4. **Transaction Errors**
   - Deadlocks
   - Constraint violations
   - Rollback failures
   - Action: Rollback transaction, log error, continue with next vehicle

### Error Handling Strategy

```go
type ErrorHandler struct {
    logger *log.Logger
}

func (h *ErrorHandler) HandleDatabaseError(err error, context string) {
    // Log error with full context
    // Determine if retryable
    // Return appropriate error type
}

func (h *ErrorHandler) HandleProcessingError(err error, vehicleID int64) {
    // Log error with vehicle context
    // Continue processing other vehicles
}
```

### Logging Strategy

- Structured JSON logging for easy parsing
- Log levels: DEBUG, INFO, WARN, ERROR
- Include context: vehicle_id, trip_id, ping_count, etc.
- Log processing statistics at INFO level
- Log errors with full stack traces at ERROR level

## Database Operations

### SQL Queries

**Get Vehicles with Unassigned Pings**:
```sql
SELECT DISTINCT vehicle_id
FROM gps_pings
WHERE trip_id IS NULL
  AND timestamp < $1
ORDER BY vehicle_id;
```

**Get Unassigned Pings for Vehicle**:
```sql
SELECT id, vehicle_id, driver_id, latitude, longitude, timestamp
FROM gps_pings
WHERE vehicle_id = $1
  AND trip_id IS NULL
  AND timestamp < $2
ORDER BY timestamp ASC;
```

**Create Trip Record**:
```sql
INSERT INTO trips (
    vehicle_id, driver_id, fleet_id,
    start_time, end_time, duration_seconds,
    distance_meters, max_speed_kmh, avg_speed_kmh,
    idle_time_seconds, ping_count,
    start_location, end_location, route
)
VALUES (
    $1, $2, $3,
    $4, $5, $6,
    $7, $8, $9,
    $10, $11,
    ST_SetSRID(ST_GeomFromText($12), 4326),
    ST_SetSRID(ST_GeomFromText($13), 4326),
    ST_SetSRID(ST_GeomFromText($14), 4326)
)
RETURNING id;
```

**Assign Pings to Trip**:
```sql
UPDATE gps_pings
SET trip_id = $1
WHERE id = ANY($2);
```

**Get Fleet ID for Vehicle**:
```sql
SELECT fleet_id
FROM vehicles
WHERE id = $1;
```

**Clear Trip Assignments (Reprocessing)**:
```sql
UPDATE gps_pings
SET trip_id = NULL
WHERE timestamp BETWEEN $1 AND $2;
```

**Delete Trips (Reprocessing)**:
```sql
DELETE FROM trips
WHERE start_time >= $1 AND end_time <= $2;
```

### Transaction Management

All trip creation operations must be wrapped in transactions:

```go
func (b *TripBuilder) BuildAndSaveTrip(candidate TripCandidate) error {
    tx, err := b.db.Begin()
    if err != nil {
        return fmt.Errorf("failed to begin transaction: %w", err)
    }
    defer tx.Rollback() // Rollback if not committed
    
    // Calculate metrics
    metrics, err := b.metricsCalc.CalculateMetrics(candidate)
    if err != nil {
        return fmt.Errorf("failed to calculate metrics: %w", err)
    }
    
    // Create trip
    tripID, err := b.tripRepo.CreateTrip(buildTrip(candidate, metrics), tx)
    if err != nil {
        return fmt.Errorf("failed to create trip: %w", err)
    }
    
    // Assign pings
    pingIDs := extractPingIDs(candidate.Pings)
    err = b.pingRepo.AssignPingsToTrip(pingIDs, tripID, tx)
    if err != nil {
        return fmt.Errorf("failed to assign pings: %w", err)
    }
    
    // Commit transaction
    if err := tx.Commit(); err != nil {
        return fmt.Errorf("failed to commit transaction: %w", err)
    }
    
    return nil
}
```

## Testing Strategy

### Unit Tests

1. **Trip Detection Logic Tests**
   - Test time gap detection
   - Test stationary detection
   - Test minimum distance filtering
   - Test edge cases (single ping, two pings, etc.)

2. **Metrics Calculation Tests**
   - Test Haversine distance calculation with known coordinates
   - Test speed calculations
   - Test idle time detection
   - Test edge cases (zero duration, identical coordinates)

3. **Configuration Validation Tests**
   - Test valid configurations
   - Test invalid threshold values
   - Test missing required fields

### Integration Tests

1. **Database Operations Tests**
   - Test ping retrieval
   - Test trip creation
   - Test ping assignment
   - Test transaction rollback

2. **End-to-End Flow Tests**
   - Test with sample GPS ping data
   - Verify trip detection accuracy
   - Verify metric calculations
   - Verify database state after processing

### Test Data

Create realistic test scenarios:
- Short trip (2-3 pings, 5 minutes)
- Medium trip (20 pings, 1 hour)
- Long trip (100+ pings, 4 hours)
- Trip with idle periods
- Multiple trips for same vehicle
- Edge case: stationary vehicle
- Edge case: very fast movement

## Configuration

### Environment Variables

```bash
DATABASE_URL="postgresql://user:pass@host:5432/dbname"
TIME_GAP_THRESHOLD_MINUTES=15
STATIONARY_DISTANCE_METERS=50
STATIONARY_DURATION_MINUTES=10
MINIMUM_TRIP_DISTANCE_METERS=100
BATCH_SIZE=1000
PROCESSING_WINDOW_MINUTES=15
LOG_LEVEL=info
```

### CLI Flags

```bash
./trip-insights-service \
  --reprocess \
  --start-time="2024-01-01T00:00:00Z" \
  --end-time="2024-01-31T23:59:59Z"
```

## Performance Considerations

1. **Batch Processing**
   - Process vehicles sequentially to avoid memory issues
   - Fetch pings in batches if vehicle has many unassigned pings
   - Use connection pooling for database operations

2. **Query Optimization**
   - Index on `gps_pings(vehicle_id, timestamp)` for efficient retrieval
   - Index on `gps_pings(trip_id)` for updates
   - Use prepared statements for repeated queries

3. **Memory Management**
   - Process one vehicle at a time
   - Release memory after each vehicle
   - Limit batch sizes for large datasets

4. **Execution Time**
   - Expected: 1000 pings/second processing rate
   - For 100,000 unassigned pings: ~2 minutes
   - Suitable for 5-minute cron schedule

## Deployment Strategy

### Execution Methods

**Option 1: Cron Job**
```bash
*/5 * * * * /usr/local/bin/trip-insights-service >> /var/log/trip-insights.log 2>&1
```

**Option 2: Kubernetes CronJob**
```yaml
apiVersion: batch/v1
kind: CronJob
metadata:
  name: trip-insights-service
spec:
  schedule: "*/5 * * * *"
  jobTemplate:
    spec:
      template:
        spec:
          containers:
          - name: trip-insights
            image: trip-insights-service:latest
            env:
            - name: DATABASE_URL
              valueFrom:
                secretKeyRef:
                  name: db-credentials
                  key: url
          restartPolicy: OnFailure
```

**Option 3: Systemd Timer**
```ini
[Unit]
Description=Trip Insights Service Timer

[Timer]
OnCalendar=*:0/5
Persistent=true

[Install]
WantedBy=timers.target
```

### Monitoring

- Log processing statistics (trips created, pings processed, duration)
- Alert on processing failures
- Track processing duration trends
- Monitor database connection health

## Security Considerations

1. **Database Access**
   - Use read/write credentials with minimal privileges
   - Store credentials in environment variables or secrets manager
   - Use SSL/TLS for database connections

2. **Input Validation**
   - Validate GPS coordinates before processing
   - Sanitize all database inputs
   - Handle malformed data gracefully

3. **Logging**
   - Don't log sensitive data (if any)
   - Rotate logs regularly
   - Secure log files with appropriate permissions

## Future Enhancements

1. **Advanced Trip Detection**
   - Machine learning-based trip detection
   - Geofencing for trip start/end points
   - Integration with ignition status data

2. **Performance Optimizations**
   - Parallel processing of multiple vehicles
   - Incremental trip updates instead of full recalculation
   - Caching of fleet_id lookups

3. **Additional Metrics**
   - Harsh braking/acceleration detection
   - Route deviation analysis
   - Fuel consumption estimates

4. **Real-time Processing**
   - Stream processing mode for real-time trip detection
   - WebSocket notifications for trip completion
