# Implementation Plan

- [x] 1. Set up project structure and dependencies
  - Create `gps-ping-generator` directory at workspace root
  - Initialize Go module with `go mod init`
  - Add polyline decoding dependency (`github.com/twpayne/go-polyline`)
  - Create directory structure: `cmd/generator/`, `internal/client/`, `internal/service/`, `internal/models/`
  - _Requirements: 1.1, 1.2, 1.3_

- [x] 2. Implement data models and configuration
  - [x] 2.1 Create models for OSRM API responses
    - Define `OSRMResponse`, `OSRMRoute`, `OSRMLeg`, `OSRMStep` structs in `internal/models/osrm.go`
    - Add JSON tags for proper unmarshaling
    - Include distance, duration, and geometry fields
    - _Requirements: 1.1_
  
  - [x] 2.2 Create GPS ping model
    - Define `GPSPing` struct in `internal/models/ping.go`
    - Match the telematics API format (vehicle_id, driver_id, latitude, longitude, timestamp)
    - Add JSON tags for proper marshaling
    - _Requirements: 4.1_
  
  - [x] 2.3 Create configuration struct and CLI parser
    - Define `Config` struct in `internal/config/config.go`
    - Implement flag parsing for vehicle_id, driver_id, start_lat, start_lon, end_lat, end_lon
    - Add validation functions for coordinate ranges and IDs
    - Set hard-coded telematics API URL constant
    - _Requirements: 3.1, 3.2, 5.1, 5.2, 5.5, 5.6_

- [x] 3. Implement OSRM client
  - [x] 3.1 Create OSRM HTTP client
    - Implement `OSRMClient` struct in `internal/client/osrm.go`
    - Add method to construct route request URL with coordinates
    - Implement HTTP GET request with proper query parameters (steps=true, alternatives=true)
    - Parse JSON response into OSRM models
    - _Requirements: 1.1_
  
  - [x] 3.2 Add error handling for OSRM requests
    - Handle network errors with descriptive messages
    - Handle non-200 HTTP responses
    - Handle JSON parsing errors
    - Log request details for debugging
    - _Requirements: 6.5_

- [x] 4. Implement route processing service
  - [x] 4.1 Create polyline decoder
    - Implement `RouteService` in `internal/service/route.go`
    - Add method to decode polyline strings using go-polyline library
    - Convert decoded coordinates to internal Coordinate struct
    - _Requirements: 1.2, 1.3_
  
  - [x] 4.2 Implement route coordinate extraction
    - Add method to extract all steps from OSRM route
    - Decode geometry for each step
    - Return ordered list of coordinates with step metadata
    - _Requirements: 1.2, 1.3_

- [x] 5. Implement GPS ping generation service
  - [x] 5.1 Create ping service with timestamp calculation
    - Implement `PingService` in `internal/service/ping.go`
    - Add method to generate pings from route steps
    - Decode each step's polyline to get coordinates
    - Distribute step duration evenly across step coordinates
    - Calculate cumulative timestamps starting from provided start time
    - _Requirements: 2.1, 2.2, 2.3, 2.4, 2.5_
  
  - [x] 5.2 Add vehicle and driver ID assignment
    - Include vehicle_id and driver_id in each generated ping
    - Ensure all pings have consistent IDs
    - _Requirements: 3.3, 3.4_

- [x] 6. Implement telematics API client
  - [x] 6.1 Create HTTP client for telematics API
    - Implement `TelematicsClient` in `internal/client/telematics.go`
    - Add method to submit GPS ping array via POST request
    - Set Content-Type header to application/json
    - Marshal pings to JSON array format
    - _Requirements: 4.1, 4.2, 4.3_
  
  - [x] 6.2 Add response handling and error logging
    - Parse success response with count and IDs
    - Handle HTTP error responses (4xx, 5xx)
    - Log detailed error information including status code and response body
    - Return structured result with success status
    - _Requirements: 4.4, 4.5_

- [x] 7. Implement main orchestrator and logging
  - [x] 7.1 Create main entry point
    - Implement `main.go` in `cmd/generator/`
    - Parse CLI flags and validate configuration
    - Initialize all service components (OSRM client, route service, ping service, telematics client)
    - Orchestrate the complete flow from route fetch to ping submission
    - _Requirements: 1.1, 1.2, 1.3, 2.1, 2.2, 2.3, 2.4, 2.5, 3.1, 3.2, 3.3, 3.4, 4.1, 4.2, 4.3, 4.4, 4.5_
  
  - [x] 7.2 Add comprehensive logging
    - Log input parameters at start
    - Log route distance and duration after OSRM fetch
    - Log number of GPS pings generated
    - Log submission success with count
    - Log all errors with context
    - _Requirements: 6.1, 6.2, 6.3, 6.4, 6.5_

- [x] 8. Create build and execution scripts
  - Create `build.sh` script to compile the binary
  - Create example usage script showing how to run with sample parameters
  - Add README with usage instructions and examples
  - _Requirements: 5.1, 5.2, 3.1, 3.2_
