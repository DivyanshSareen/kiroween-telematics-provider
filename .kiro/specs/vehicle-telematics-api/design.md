# Design Document

## Overview

The Vehicle Telematics API is a lightweight Go-based webhook service designed to receive GPS location data from external telematics systems and store it in a PostgreSQL database. The service follows a simple request-validation-storage pattern with robust error handling and logging.

## Architecture

### High-Level Architecture

```mermaid
graph TD
    A[External Telematics Device] -->|HTTP POST| B[Webhook Endpoint]
    B --> C[Request Validation]
    C --> D[Data Transformation]
    D --> E[PostgreSQL Storage]
    E --> F[Response]
    F --> A
    
    G[Logging System] --> H[Application Logs]
    C --> G
    D --> G
    E --> G
```

### Service Structure

The service will be organized using a clean architecture pattern:

- **Handler Layer**: HTTP request handling and response formatting
- **Service Layer**: Business logic and validation
- **Repository Layer**: Database operations and data persistence
- **Model Layer**: Data structures and validation rules

## Components and Interfaces

### 1. HTTP Handler

**Purpose**: Handle incoming webhook requests and coordinate response

**Key Responsibilities**:
- Parse incoming JSON requests
- Coordinate validation and storage operations
- Format HTTP responses
- Handle CORS headers if needed

**Interface**:
```go
type WebhookHandler interface {
    HandleGPSPing(w http.ResponseWriter, r *http.Request)
    HandleHealthCheck(w http.ResponseWriter, r *http.Request)
}
```

### 2. GPS Service

**Purpose**: Validate GPS ping data and coordinate storage

**Key Responsibilities**:
- Validate GPS coordinates (latitude/longitude bounds)
- Validate required fields
- Validate data types and formats
- Coordinate with repository for storage

**Interface**:
```go
type GPSService interface {
    ProcessGPSPing(ping GPSPingRequest) error
    ValidateGPSPing(ping GPSPingRequest) error
}
```

### 3. GPS Repository

**Purpose**: Handle database operations for GPS ping data

**Key Responsibilities**:
- Insert GPS ping records into PostgreSQL
- Handle database connection management
- Execute prepared statements for performance
- Handle database errors gracefully

**Interface**:
```go
type GPSRepository interface {
    InsertGPSPing(ping GPSPing) error
    Close() error
}
```

### 4. Database Connection Manager

**Purpose**: Manage PostgreSQL database connections

**Key Responsibilities**:
- Initialize database connection pool
- Handle connection retries
- Provide health check capabilities
- Manage connection lifecycle

## Data Models

### GPS Ping Request Model

```go
type GPSPingRequest struct {
    VehicleID int64     `json:"vehicle_id" validate:"required,min=1"`
    DriverID  int64     `json:"driver_id" validate:"required,min=1"`
    Latitude  float64   `json:"latitude" validate:"required,min=-90,max=90"`
    Longitude float64   `json:"longitude" validate:"required,min=-180,max=180"`
    Timestamp time.Time `json:"timestamp" validate:"required"`
}
```

### GPS Ping Database Model

```go
type GPSPing struct {
    ID        int64     `db:"id"`
    VehicleID int64     `db:"vehicle_id"`
    DriverID  int64     `db:"driver_id"`
    Latitude  float64   `db:"latitude"`
    Longitude float64   `db:"longitude"`
    Timestamp time.Time `db:"timestamp"`
}
```

### Error Response Model

```go
type ErrorResponse struct {
    Error   string            `json:"error"`
    Message string            `json:"message"`
    Details map[string]string `json:"details,omitempty"`
}
```

### Success Response Model

```go
type SuccessResponse struct {
    Message string `json:"message"`
    ID      int64  `json:"id,omitempty"`
}
```

## Error Handling

### Validation Errors (HTTP 400)

- Missing required fields
- Invalid GPS coordinates (out of bounds)
- Invalid data types
- Malformed JSON
- Invalid timestamp format

### Server Errors (HTTP 500)

- Database connection failures
- Database insertion failures
- Internal processing errors

### Error Response Format

All errors will return consistent JSON format:
```json
{
    "error": "validation_error",
    "message": "Invalid GPS coordinates",
    "details": {
        "latitude": "must be between -90 and 90",
        "longitude": "must be between -180 and 180"
    }
}
```

## API Endpoints

### POST /webhook/gps

**Purpose**: Receive GPS ping data from external systems

**Request Body**:
```json
{
    "vehicle_id": 12345,
    "driver_id": 67890,
    "latitude": 40.7128,
    "longitude": -74.0060,
    "timestamp": "2023-11-06T15:30:00Z"
}
```

**Success Response (201)**:
```json
{
    "message": "GPS ping stored successfully",
    "id": 1001
}
```

**Error Response (400)**:
```json
{
    "error": "validation_error",
    "message": "Invalid request data",
    "details": {
        "vehicle_id": "field is required"
    }
}
```

### GET /health

**Purpose**: Health check endpoint for monitoring

**Success Response (200)**:
```json
{
    "status": "healthy",
    "database": "connected",
    "timestamp": "2023-11-06T15:30:00Z"
}
```

## Database Integration

### Connection Configuration

- Use connection pooling for performance
- Configure connection timeouts and retries
- Use prepared statements for GPS ping insertions
- Implement graceful connection handling

### SQL Operations

**Insert GPS Ping**:
```sql
INSERT INTO gps_pings (vehicle_id, driver_id, latitude, longitude, timestamp)
VALUES ($1, $2, $3, $4, $5)
RETURNING id;
```

**Health Check Query**:
```sql
SELECT 1;
```

## Configuration

### Environment Variables

- `DATABASE_URL`: PostgreSQL connection string
- `PORT`: HTTP server port (default: 8080)
- `LOG_LEVEL`: Logging level (default: info)
- `DB_MAX_CONNECTIONS`: Maximum database connections (default: 10)
- `DB_CONNECTION_TIMEOUT`: Database connection timeout (default: 30s)

### Configuration Structure

```go
type Config struct {
    DatabaseURL          string
    Port                string
    LogLevel            string
    DBMaxConnections    int
    DBConnectionTimeout time.Duration
}
```

## Testing Strategy

### Unit Tests

- GPS ping validation logic
- Data transformation functions
- Error handling scenarios
- Configuration parsing

### Integration Tests

- Database insertion operations
- HTTP endpoint functionality
- Error response formatting
- Health check endpoint

### Test Data

- Valid GPS ping samples
- Invalid coordinate samples
- Missing field samples
- Malformed JSON samples

## Logging and Monitoring

### Log Levels

- **INFO**: Successful GPS ping processing
- **WARN**: Validation failures, retryable errors
- **ERROR**: Database failures, system errors
- **DEBUG**: Detailed request/response data

### Log Format

Structured JSON logging for easy parsing:
```json
{
    "timestamp": "2023-11-06T15:30:00Z",
    "level": "info",
    "message": "GPS ping processed successfully",
    "vehicle_id": 12345,
    "driver_id": 67890,
    "request_id": "req-123"
}
```

### Metrics

- Request count and rate
- Response time percentiles
- Error rate by type
- Database connection pool status