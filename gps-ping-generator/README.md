# GPS Ping Generator

A Go microservice that generates realistic GPS tracking data for testing vehicle telematics systems. The service creates GPS pings that follow actual road routes using the OSRM (Open Source Routing Machine) API and automatically submits them to a vehicle telematics API.

## Features

- **Realistic Routes**: Uses OSRM API to generate routes on real roads
- **Accurate Timestamps**: Calculates timestamps based on actual route distance and duration
- **Automatic Submission**: Submits generated GPS pings directly to the telematics API
- **Configurable Parameters**: Specify vehicle ID, driver ID, and start/end coordinates
- **Comprehensive Logging**: Detailed logs for debugging and verification

## Prerequisites

- Go 1.21 or higher
- Internet connection (for OSRM API access)
- Running instance of the vehicle telematics API (default: `http://localhost:8080`)

## Installation

1. Clone the repository or navigate to the `gps-ping-generator` directory

2. Install dependencies:
```bash
go mod download
```

3. Build the binary:
```bash
./build.sh
```

The binary will be created at `bin/gps-ping-generator`.

## Usage

### Basic Usage

```bash
./bin/gps-ping-generator \
    -vehicle_id <vehicle_id> \
    -driver_id <driver_id> \
    -start_lat <start_latitude> \
    -start_lon <start_longitude> \
    -end_lat <end_latitude> \
    -end_lon <end_longitude>
```

### Command-Line Flags

| Flag | Type | Required | Description | Valid Range |
|------|------|----------|-------------|-------------|
| `-vehicle_id` | int | Yes | Vehicle identifier | Positive integer |
| `-driver_id` | int | Yes | Driver identifier | Positive integer |
| `-start_lat` | float | Yes | Starting latitude | -90 to 90 |
| `-start_lon` | float | Yes | Starting longitude | -180 to 180 |
| `-end_lat` | float | Yes | Ending latitude | -90 to 90 |
| `-end_lon` | float | Yes | Ending longitude | -180 to 180 |
| `-telematics_url` | string | No | Telematics API URL | Default: `http://localhost:8080` |

### Examples

#### Example 1: San Francisco to Oakland
```bash
./bin/gps-ping-generator \
    -vehicle_id 1001 \
    -driver_id 2001 \
    -start_lat 37.7749 \
    -start_lon -122.4194 \
    -end_lat 37.8044 \
    -end_lon -122.2712
```

#### Example 2: New York to Brooklyn
```bash
./bin/gps-ping-generator \
    -vehicle_id 1002 \
    -driver_id 2002 \
    -start_lat 40.7128 \
    -start_lon -74.0060 \
    -end_lat 40.6782 \
    -end_lon -73.9442
```

#### Example 3: Custom Telematics API URL
```bash
./bin/gps-ping-generator \
    -vehicle_id 1003 \
    -driver_id 2003 \
    -start_lat 34.0522 \
    -start_lon -118.2437 \
    -end_lat 34.0195 \
    -end_lon -118.4912 \
    -telematics_url http://api.example.com:8080
```

#### Quick Start with Example Script
```bash
./example-usage.sh
```

This runs a pre-configured example from San Francisco to Oakland.

## How It Works

1. **Route Fetching**: Queries the OSRM API to get a realistic driving route between start and end coordinates
2. **Polyline Decoding**: Decodes the route geometry into individual GPS coordinates
3. **Timestamp Calculation**: Distributes timestamps across coordinates based on route distance and duration
4. **Ping Generation**: Creates GPS ping objects with vehicle ID, driver ID, coordinates, and timestamps
5. **API Submission**: Submits the generated pings to the telematics API via HTTP POST

## Output

The generator provides detailed logging throughout the process:

```
2024/01/15 10:30:00 Starting GPS Ping Generator
2024/01/15 10:30:00 Input parameters:
2024/01/15 10:30:00   Vehicle ID: 1001
2024/01/15 10:30:00   Driver ID: 2001
2024/01/15 10:30:00   Start coordinates: (37.774900, -122.419400)
2024/01/15 10:30:00   End coordinates: (37.804400, -122.271200)
2024/01/15 10:30:00   Telematics API URL: http://localhost:8080
2024/01/15 10:30:00 Fetching route from OSRM...
2024/01/15 10:30:01 Route fetched successfully:
2024/01/15 10:30:01   Distance: 15234.50 meters (15.23 km)
2024/01/15 10:30:01   Duration: 1245.00 seconds (20.75 minutes)
2024/01/15 10:30:01   Number of steps: 23
2024/01/15 10:30:01 Generating GPS pings...
2024/01/15 10:30:01 Generated 156 GPS pings
2024/01/15 10:30:01   First ping timestamp: 2024-01-15T10:30:01-08:00
2024/01/15 10:30:01   Last ping timestamp: 2024-01-15T10:50:46-08:00
2024/01/15 10:30:01   Total duration: 1245.00 seconds
2024/01/15 10:30:01 Submitting GPS pings to telematics API...
2024/01/15 10:30:02 Successfully submitted GPS pings:
2024/01/15 10:30:02   Count: 156
2024/01/15 10:30:02   Message: GPS pings received successfully
2024/01/15 10:30:02   First ID: 1001, Last ID: 1156
2024/01/15 10:30:02 GPS Ping Generator completed successfully
```

## Project Structure

```
gps-ping-generator/
├── cmd/
│   └── generator/
│       └── main.go              # Main entry point
├── internal/
│   ├── client/
│   │   ├── osrm.go             # OSRM API client
│   │   └── telematics.go       # Telematics API client
│   ├── config/
│   │   └── config.go           # Configuration and CLI parsing
│   ├── models/
│   │   ├── osrm.go             # OSRM data models
│   │   └── ping.go             # GPS ping data model
│   └── service/
│       ├── ping.go             # GPS ping generation service
│       └── route.go            # Route processing service
├── bin/                         # Compiled binaries (created by build)
├── build.sh                     # Build script
├── example-usage.sh             # Example usage script
├── go.mod                       # Go module definition
├── go.sum                       # Go module checksums
└── README.md                    # This file
```

## Error Handling

The generator handles various error conditions:

- **Invalid Input**: Validates coordinate ranges and required parameters
- **OSRM API Errors**: Handles network failures and invalid routes
- **Telematics API Errors**: Logs detailed error information for submission failures
- **Polyline Decoding Errors**: Handles corrupted or invalid geometry data

All errors are logged with context and the program exits with a non-zero status code.

## Configuration

### Default Values

- **OSRM API URL**: `https://router.project-osrm.org`
- **Telematics API URL**: `http://localhost:8080`
- **HTTP Timeout**: 30 seconds

### Environment Variables

You can override the telematics API URL using the `-telematics_url` flag:

```bash
./bin/gps-ping-generator \
    -vehicle_id 1001 \
    -driver_id 2001 \
    -start_lat 37.7749 \
    -start_lon -122.4194 \
    -end_lat 37.8044 \
    -end_lon -122.2712 \
    -telematics_url http://production-api.example.com:8080
```

## Testing

The generator can be tested with the vehicle telematics API:

1. Start the telematics API server:
```bash
cd ../vehicle-telematics-api
go run cmd/server/main.go
```

2. Run the GPS ping generator:
```bash
./example-usage.sh
```

3. Verify the data was stored by querying the telematics API:
```bash
curl http://localhost:8080/api/gps/vehicle/1001
```

## Troubleshooting

### "Failed to fetch route" Error

- Check your internet connection
- Verify the coordinates are valid (lat: -90 to 90, lon: -180 to 180)
- Ensure OSRM can find a route between the coordinates (they should be on roads)

### "Failed to submit GPS pings" Error

- Verify the telematics API is running
- Check the telematics API URL is correct
- Review the telematics API logs for error details

### "Configuration error" Message

- Ensure all required flags are provided
- Verify coordinate values are within valid ranges
- Check that vehicle_id and driver_id are positive integers

## License

See the LICENSE file in the repository root.

## Related Projects

- [Vehicle Telematics API](../vehicle-telematics-api/README.md) - The API that receives the generated GPS pings
- [OSRM](http://project-osrm.org/) - Open Source Routing Machine for route generation
