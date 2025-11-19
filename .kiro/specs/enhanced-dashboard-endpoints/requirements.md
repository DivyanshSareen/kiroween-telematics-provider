# Requirements Document

## Introduction

This feature enhances the Fleet Dashboard API with comprehensive endpoints for displaying driver, vehicle, and trip information in a frontend dashboard. The enhancement adds paginated list views, detailed single-entity views with aggregate metrics, and a GPS tracking view for monitoring driver movements over time ranges.

## Glossary

- **Dashboard API**: The Fleet Dashboard API service that provides RESTful endpoints for fleet management
- **Driver**: A user with the role "driver" who operates vehicles in the fleet
- **Vehicle**: A physical vehicle in the fleet with associated metadata (VIN, make, model, year)
- **Trip**: A completed journey by a vehicle with a driver, containing GPS data and calculated metrics
- **GPS Ping**: A single GPS coordinate with timestamp recorded during a trip
- **Pagination**: The process of dividing large result sets into discrete pages
- **Aggregate Data**: Computed summary statistics derived from multiple records
- **Polyline**: A sequence of GPS coordinates representing a route or path
- **Active Status**: Indicates whether a driver or vehicle is currently operational in the system
- **Last Known Location**: The most recent GPS coordinate recorded for a vehicle or driver

## Requirements

### Requirement 1

**User Story:** As a fleet manager, I want to view a paginated list of all drivers with their basic information and status, so that I can quickly scan my driver roster and identify active/inactive drivers.

#### Acceptance Criteria

1. WHEN a fleet manager requests the driver list THEN the Dashboard API SHALL return driver records including driver ID, driver name, phone number, vehicle ID, and active status
2. WHEN the driver list contains more records than the page size THEN the Dashboard API SHALL return paginated results with page metadata
3. WHEN pagination parameters are provided THEN the Dashboard API SHALL return the requested page with the specified page size
4. THE Dashboard API SHALL support page sizes between 1 and 100 records per page
5. THE Dashboard API SHALL include pagination metadata showing current page, page size, total items, and total pages

### Requirement 2

**User Story:** As a fleet manager, I want to view detailed information about a single driver including aggregate statistics, so that I can assess driver performance and current status at a glance.

#### Acceptance Criteria

1. WHEN a fleet manager requests details for a specific driver THEN the Dashboard API SHALL return all basic driver information including ID, name, phone number, vehicle ID, and active status
2. WHEN driver details are requested THEN the Dashboard API SHALL include aggregate metrics for total trips completed by the driver
3. WHEN the driver is assigned to a vehicle THEN the Dashboard API SHALL include the vehicle name in the response
4. WHEN GPS data exists for the driver THEN the Dashboard API SHALL include the last known GPS location with timestamp
5. IF the driver has no associated vehicle THEN the Dashboard API SHALL return null for vehicle-related fields

### Requirement 3

**User Story:** As a fleet manager, I want to view a paginated list of all vehicles with their specifications and assigned drivers, so that I can monitor my fleet inventory and vehicle assignments.

#### Acceptance Criteria

1. WHEN a fleet manager requests the vehicle list THEN the Dashboard API SHALL return vehicle records including vehicle ID, vehicle name, VIN, make, model, year, and assigned driver name
2. WHEN the vehicle list contains more records than the page size THEN the Dashboard API SHALL return paginated results with page metadata
3. WHEN pagination parameters are provided THEN the Dashboard API SHALL return the requested page with the specified page size
4. THE Dashboard API SHALL support page sizes between 1 and 100 records per page
5. IF a vehicle has no assigned driver THEN the Dashboard API SHALL return null for the driver name field

### Requirement 4

**User Story:** As a fleet manager, I want to view detailed information about a single vehicle including its driver and location data, so that I can track vehicle status and usage.

#### Acceptance Criteria

1. WHEN a fleet manager requests details for a specific vehicle THEN the Dashboard API SHALL return all vehicle information including ID, name, VIN, make, model, and year
2. WHEN the vehicle has an assigned driver THEN the Dashboard API SHALL include driver ID, driver name, and phone number
3. WHEN GPS data exists for the vehicle THEN the Dashboard API SHALL include the last known GPS location with timestamp
4. WHEN trip data exists for the vehicle THEN the Dashboard API SHALL include aggregate metrics for total trips
5. IF the vehicle has no assigned driver THEN the Dashboard API SHALL return null for driver-related fields

### Requirement 5

**User Story:** As a fleet manager, I want to view a paginated list of trips sorted by most recent first, so that I can monitor recent fleet activity and identify current operations.

#### Acceptance Criteria

1. WHEN a fleet manager requests the trip list THEN the Dashboard API SHALL return trip records including trip ID, vehicle name, driver name, start time, end time, duration, and distance
2. WHEN the trip list is returned THEN the Dashboard API SHALL sort trips by start time in descending order with most recent trips first
3. WHEN the trip list contains more records than the page size THEN the Dashboard API SHALL return paginated results with page metadata
4. WHEN pagination parameters are provided THEN the Dashboard API SHALL return the requested page with the specified page size
5. THE Dashboard API SHALL support page sizes between 1 and 100 records per page

### Requirement 6

**User Story:** As a fleet manager, I want to view complete details about a single trip including all metrics and the GPS route, so that I can analyze trip performance and verify routes taken.

#### Acceptance Criteria

1. WHEN a fleet manager requests details for a specific trip THEN the Dashboard API SHALL return all trip metrics including distance, duration, speeds, and idle time
2. WHEN trip details are requested THEN the Dashboard API SHALL include vehicle information with vehicle ID and vehicle name
3. WHEN trip details are requested THEN the Dashboard API SHALL include driver information with driver ID and driver name
4. WHEN trip details are requested THEN the Dashboard API SHALL extract the route geometry from the database and convert it to a polyline array of coordinate pairs
5. WHEN trip details are requested THEN the Dashboard API SHALL extract start and end location geometries and convert them to coordinate objects with latitude and longitude

### Requirement 7

**User Story:** As a fleet manager, I want to view live GPS tracking data for a specific driver over a date range, so that I can monitor driver movements in real-time and verify routes for compliance or investigation purposes.

#### Acceptance Criteria

1. WHEN a fleet manager requests GPS tracking for a driver with a date range THEN the Dashboard API SHALL query the gps_pings table and return all GPS pings within the specified time period
2. WHEN the date range exceeds 5 days THEN the Dashboard API SHALL reject the request and return an error indicating the maximum allowed range is 5 days
3. WHEN GPS tracking data is requested THEN the Dashboard API SHALL include basic driver information including driver ID, driver name, and phone number
4. WHEN GPS tracking data is requested THEN the Dashboard API SHALL include basic vehicle information including vehicle ID and vehicle name
5. WHEN GPS tracking data is requested THEN the Dashboard API SHALL return individual GPS ping records as an ordered sequence with latitude, longitude, and timestamp for each point
6. WHEN GPS tracking data is requested THEN the Dashboard API SHALL order GPS pings by timestamp in ascending order
7. WHEN no GPS data exists for the specified date range THEN the Dashboard API SHALL return an empty GPS points array with driver and vehicle information
8. THE Dashboard API SHALL validate that the end date is after the start date and return an error if invalid

### Requirement 8

**User Story:** As a system administrator, I want to remove deprecated endpoints from the Dashboard API, so that the API surface is clean and only exposes the endpoints needed by the frontend.

#### Acceptance Criteria

1. WHEN the Dashboard API is deployed THEN the system SHALL remove all endpoints that are not required by the new frontend dashboard
2. WHEN endpoints are removed THEN the system SHALL maintain backward compatibility for any endpoints still in use
3. WHEN the API documentation is updated THEN the system SHALL reflect only the active endpoints in the OpenAPI specification
4. THE Dashboard API SHALL retain only the health check endpoint and the seven new dashboard endpoints

### Requirement 9

**User Story:** As a system administrator, I want all Dashboard API endpoints to require fleet manager authentication, so that only authorized fleet managers can access fleet data.

#### Acceptance Criteria

1. WHEN any Dashboard API endpoint is called THEN the system SHALL validate the JWT token from the Authorization header
2. WHEN a JWT token is validated THEN the system SHALL extract user claims including user ID, role, and fleet ID
3. WHEN a request is made to any Dashboard API endpoint THEN the system SHALL verify the user has the fleet_manager role
4. WHEN a user without fleet_manager role attempts to access an endpoint THEN the system SHALL return a 403 Forbidden error with message "Fleet manager role required"
5. WHEN a request is made without a valid JWT token THEN the system SHALL return a 401 Unauthorized error
6. THE Dashboard API SHALL use JWT validation middleware similar to the vehicle telematics service but require fleet_manager role instead of driver role
7. THE Dashboard API SHALL extract fleet_id from the JWT token claims and use it to filter data to the authenticated user's fleet
