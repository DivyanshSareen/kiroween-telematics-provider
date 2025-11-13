# Design Document

## Overview

The GPS Ping Generator is a standalone Go microservice that generates realistic GPS tracking data for testing purposes. The service orchestrates three main operations: fetching real-world routes from the OSRM API, transforming route geometry into timestamped GPS pings, and submitting the data to the vehicle telematics API.

The service is designed as a command-line tool that accepts input parameters and executes a single generation cycle per invocation. This design keeps the service simple, stateless, and easy to integrate into testing workflows or scripts.

## Architecture

### High-Level Flow

```
User Input (CLI) → Route Fetcher → Polyline Decoder → Timestamp Calculator → Ping Formatter → API Submitter
```

### Component Diagram

```
┌─────────────────────────────────────────────────────────────┐
│                    GPS Ping Generator                        │
│                                                              │
│  ┌──────────────┐    ┌──────────────┐    ┌──────────────┐ │
│  │   CLI Input  │───▶│ Route Service│───▶│ Ping Service │ │
│  │   Handler    │    │              │    │              │ │
│  └──────────────┘    └──────┬───────┘    └──────┬───────┘ │
│                             │                    │          │
│                             ▼                    ▼          │
│                      ┌──────────────┐    ┌──────────────┐ │
│                      │ OSRM Client  │    │ Telematics   │ │
│                      │              │    │ API Client   │ │
│                      └──────────────┘    └──────────────┘ │
└─────────────────────────────────────────────────────────────┘
         │                                          │
         ▼                                          ▼
  ┌──────────────┐                          ┌──────────────┐
  │  OSRM API    │                          │ Telematics   │
  │  (External)  │                          │ API          │
  └──────────────┘                          └──────────────┘
```

### Technology Stack

- **Language**: Go 1.21+
- **HTTP Client**: Standard library `net/http`
- **JSON Processing**: Standard library `encoding/json`
- **CLI Framework**: `flag` package (standard library)
- **Polyline Decoding**: Third-party library (e.g., `github.com/twpayne/go-polyline`)

## Components and Interfaces

### 1. CLI Handler

**Responsibility**: Parse command-line arguments and validate input parameters

**Interface**:
```go
type Config struct {
    VehicleID     int64
    DriverID      int64
    StartLat      float64
    StartLon      float64
    EndLat        float64
    EndLon        float64
    TelematicsURL string // Hard-coded default with override option
    PingInterval  int    // Optional: seconds between pings (affects sampling)
}

func ParseFlags() (*Config, error)
func (c *Config) Validate() error
```

**Validation Rules**:
- Vehicle ID and Driver ID must be positive integers
- Latitude must be between -90 and 90
- Longitude must be between -180 and 180
- Telematics URL must be a valid HTTP/HTTPS URL

### 2. OSRM Client

**Responsibility**: Communicate with OSRM API to fetch route data

**Interface**:
```go
type OSRMClient struct {
    baseURL string
    client  *http.Client
}

type OSRMRoute struct {
    Distance float64      // meters
    Duration float64      // seconds
    Geometry string       // encoded polyline
    Steps    []OSRMStep
}

type OSRMStep struct {
    Distance float64 // meters - provided by OSRM
    Duration float64 // seconds - provided by OSRM
    Geometry string  // encoded polyline for this step
    Name     string  // street name
}

func NewOSRMClient() *OSRMClient
func (c *OSRMClient) GetRoute(startLat, startLon, endLat, endLon float64) (*OSRMRoute, error)
```

**API Details**:
- Base URL: `https://router.project-osrm.org`
- Endpoint: `/route/v1/driving/{lon1},{lat1};{lon2},{lat2}`
- Query Parameters: `steps=true&alternatives=true`
- Response Format: JSON with encoded polyline geometry

### 3. Route Service

**Responsibility**: Process OSRM route data and decode polylines into coordinates

**Interface**:
```go
type RouteService struct {
    osrmClient *OSRMClient
}

type Coordinate struct {
    Lat float64
    Lon float64
}

func NewRouteService(client *OSRMClient) *RouteService
func (s *RouteService) FetchRoute(startLat, startLon, endLat, endLon float64) (*OSRMRoute, error)
func (s *RouteService) DecodePolyline(encoded string) ([]Coordinate, error)
func (s *RouteService) GetRouteCoordinates(route *OSRMRoute) ([]Coordinate, error)
```

**Polyline Decoding**:
- OSRM uses Google's polyline encoding format (precision 5)
- Decode the main route geometry to get all coordinate points
- Return coordinates in order from start to end

### 4. Ping Service

**Responsibility**: Generate GPS pings with realistic timestamps

**Interface**:
```go
type PingService struct{}

type GPSPing struct {
    VehicleID int64     `json:"vehicle_id"`
    DriverID  int64     `json:"driver_id"`
    Latitude  float64   `json:"latitude"`
    Longitude float64   `json:"longitude"`
    Timestamp time.Time `json:"timestamp"`
}

func NewPingService() *PingService
func (s *PingService) GeneratePings(
    steps []OSRMStep,
    vehicleID, driverID int64,
    startTime time.Time,
) ([]GPSPing, error)
```

**Timestamp Calculation Algorithm**:
1. Use OSRM's provided distance and duration for each step
2. Decode each step's polyline to get coordinates
3. Distribute the step's duration evenly across its coordinates
4. Calculate time per coordinate: `timePerCoord = stepDuration / numberOfCoordinates`
5. Assign timestamp: `timestamp = startTime + cumulativeDuration`
6. Ensure monotonically increasing timestamps

**Note**: We rely on OSRM's distance and duration calculations rather than computing our own, as OSRM accounts for road types, speed limits, and traffic patterns.

### 5. Telematics API Client

**Responsibility**: Submit GPS pings to the vehicle telematics API

**Interface**:
```go
type TelematicsClient struct {
    baseURL string
    client  *http.Client
}

type SubmissionResult struct {
    Success bool
    Message string
    Count   int
    IDs     []int64
}

func NewTelematicsClient(baseURL string) *TelematicsClient
func (c *TelematicsClient) SubmitPings(pings []GPSPing) (*SubmissionResult, error)
```

**API Details**:
- Endpoint: `POST /api/gps`
- Content-Type: `application/json`
- Request Body: JSON array of GPS pings
- Expected Response: `{"message": "...", "count": N, "ids": [...]}`

### 6. Main Orchestrator

**Responsibility**: Coordinate all components and handle the end-to-end flow

**Flow**:
```go
func main() {
    // 1. Parse and validate CLI arguments
    config, err := ParseFlags()
    
    // 2. Initialize services
    osrmClient := NewOSRMClient()
    routeService := NewRouteService(osrmClient)
    pingService := NewPingService()
    telematicsClient := NewTelematicsClient(config.TelematicsURL)
    
    // 3. Fetch route from OSRM
    route, err := routeService.FetchRoute(
        config.StartLat, config.StartLon,
        config.EndLat, config.EndLon,
    )
    
    // 4. Generate GPS pings with timestamps from route steps
    // Each step contains distance, duration, and geometry
    pings, err := pingService.GeneratePings(
        route.Legs[0].Steps,
        config.VehicleID,
        config.DriverID,
        time.Now(),
    )
    
    // 6. Submit to telematics API
    result, err := telematicsClient.SubmitPings(pings)
    
    // 7. Log results
    log.Printf("Successfully submitted %d GPS pings", result.Count)
}
```

## Data Models

### Input Parameters
```go
type GeneratorInput struct {
    VehicleID    int64   // Required: Target vehicle identifier
    DriverID     int64   // Required: Target driver identifier
    StartLat     float64 // Required: Starting latitude (-90 to 90)
    StartLon     float64 // Required: Starting longitude (-180 to 180)
    EndLat       float64 // Required: Ending latitude (-90 to 90)
    EndLon       float64 // Required: Ending longitude (-180 to 180)
    PingInterval int     // Optional: Desired seconds between pings
}
```

### OSRM Response Model
```go
type OSRMResponse struct {
    Code   string       `json:"code"`
    Routes []OSRMRoute  `json:"routes"`
}

type OSRMRoute struct {
    Distance float64     `json:"distance"` // meters
    Duration float64     `json:"duration"` // seconds
    Geometry string      `json:"geometry"` // encoded polyline
    Legs     []OSRMLeg   `json:"legs"`
}

type OSRMLeg struct {
    Steps []OSRMStep `json:"steps"`
}

type OSRMStep struct {
    Distance float64 `json:"distance"` // meters
    Duration float64 `json:"duration"` // seconds
    Geometry string  `json:"geometry"` // encoded polyline
    Name     string  `json:"name"`     // street name
}
```

### GPS Ping Model
```go
type GPSPing struct {
    VehicleID int64     `json:"vehicle_id"`
    DriverID  int64     `json:"driver_id"`
    Latitude  float64   `json:"latitude"`
    Longitude float64   `json:"longitude"`
    Timestamp time.Time `json:"timestamp"`
}
```

## Error Handling

### Error Categories

1. **Input Validation Errors**
   - Invalid coordinate ranges
   - Missing required parameters
   - Invalid vehicle/driver IDs
   - Action: Log error and exit with usage message

2. **OSRM API Errors**
   - Network failures
   - Invalid route (no path found)
   - API rate limiting
   - Malformed responses
   - Action: Log detailed error, retry once for network errors, exit on persistent failure

3. **Polyline Decoding Errors**
   - Invalid polyline format
   - Corrupted geometry data
   - Action: Log error with route details, exit

4. **Telematics API Errors**
   - Network failures
   - HTTP 4xx errors (validation failures)
   - HTTP 5xx errors (server errors)
   - Action: Log full request/response details, exit with error code

### Error Response Handling

```go
type ErrorHandler struct {
    logger *log.Logger
}

func (h *ErrorHandler) HandleOSRMError(err error) {
    // Log error with context
    // Determine if retryable
    // Exit with appropriate code
}

func (h *ErrorHandler) HandleTelematicsError(statusCode int, body []byte) {
    // Parse error response
    // Log detailed information
    // Exit with appropriate code
}
```

### Logging Strategy

- Use structured logging with context
- Log levels: INFO, WARN, ERROR
- Include timestamps, operation names, and relevant IDs
- Log all HTTP requests/responses at DEBUG level
- Log summary statistics at INFO level

## Testing Strategy

### Unit Tests

1. **Config Validation Tests**
   - Test valid input acceptance
   - Test boundary conditions for lat/lon
   - Test invalid vehicle/driver IDs
   - Test missing required parameters

2. **Polyline Decoder Tests**
   - Test with known encoded polylines
   - Verify decoded coordinates match expected values
   - Test error handling for invalid input

3. **Timestamp Calculator Tests**
   - Test timestamp distribution across coordinates
   - Verify monotonically increasing timestamps
   - Test edge cases (single coordinate, two coordinates)
   - Verify total duration matches route duration

4. **Ping Generation Tests**
   - Test timestamp distribution across steps
   - Verify timestamps align with OSRM duration data
   - Test with single-step and multi-step routes

### Integration Tests

1. **OSRM Client Tests**
   - Test with real OSRM API (or mock server)
   - Verify request format
   - Verify response parsing
   - Test error handling for various HTTP status codes

2. **End-to-End Flow Tests**
   - Test complete flow with mock OSRM and Telematics APIs
   - Verify data transformation at each stage
   - Test with various route complexities
   - Verify final payload matches expected format

### Manual Testing

1. **Real Route Testing**
   - Generate pings for known routes
   - Verify coordinates follow actual roads
   - Verify timestamps are realistic
   - Submit to actual telematics API and verify storage

2. **Edge Case Testing**
   - Very short routes (< 100m)
   - Very long routes (> 100km)
   - Routes with many turns
   - Routes with highway segments

## Configuration

### Hard-Coded Values

```go
const (
    OSRMBaseURL       = "https://router.project-osrm.org"
    TelematicsBaseURL = "http://localhost:8080" // Default, can be overridden
    DefaultPingInterval = 30 // seconds
    HTTPTimeout       = 30 * time.Second
    MaxRetries        = 1
)
```

### Environment Variables (Optional)

- `TELEMATICS_API_URL`: Override default telematics API URL
- `OSRM_API_URL`: Override default OSRM API URL (for testing)
- `LOG_LEVEL`: Set logging verbosity

## Performance Considerations

1. **Route Sampling**
   - OSRM routes may contain hundreds of coordinates per step
   - All coordinates from decoded polylines will be used
   - Sampling can be added later if needed to reduce ping density

2. **HTTP Timeouts**
   - Set reasonable timeouts for external API calls
   - OSRM: 10 seconds
   - Telematics: 30 seconds

3. **Memory Usage**
   - Process all coordinates in memory (acceptable for typical routes)
   - OSRM routes typically contain 100-500 total coordinates

## Security Considerations

1. **Input Validation**
   - Strictly validate all numeric inputs
   - Prevent injection attacks in URL construction
   - Validate URL schemes (only http/https)

2. **API Communication**
   - Use HTTPS for production telematics API
   - Consider API authentication if required
   - Don't log sensitive data (if any)

3. **Error Messages**
   - Don't expose internal system details in errors
   - Log detailed errors internally
   - Return generic errors to users

## Future Enhancements

1. **Multiple Routes**
   - Support generating pings for multiple vehicle/driver pairs
   - Batch processing from CSV input

2. **Route Variations**
   - Use OSRM alternatives for variety
   - Add random deviations to simulate GPS inaccuracy

3. **Continuous Generation**
   - Run as a service generating pings at intervals
   - Simulate real-time vehicle movement

4. **Replay Historical Routes**
   - Accept GPX files as input
   - Replay with adjusted timestamps
