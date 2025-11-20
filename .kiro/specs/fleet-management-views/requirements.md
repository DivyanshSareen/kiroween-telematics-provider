# Requirements Document

## Introduction

This document specifies the requirements for implementing comprehensive fleet management views in the Fleet Manager Dashboard. The feature will integrate with the Fleet Dashboard API to display vehicles, drivers, trips, and GPS tracking data. The system will provide fleet managers with complete visibility into their fleet operations through dedicated list and detail views, with geolocation data visualized on interactive maps using Leaflet.

## Glossary

- **Fleet Manager Dashboard**: The Next.js web application that provides the user interface for fleet managers
- **Fleet Dashboard API**: The backend API service that exposes endpoints for vehicle, driver, trip, and GPS data
- **Vehicle**: A fleet asset with specifications (VIN, make, model, year) that can be assigned to drivers
- **Driver**: A person who operates vehicles and is tracked via GPS
- **Trip**: A recorded journey with start/end times, distance, speed metrics, and GPS route data
- **GPS Ping**: A single geolocation data point with latitude, longitude, and timestamp
- **Leaflet**: An open-source JavaScript library for interactive maps
- **JWT Token**: JSON Web Token used for authentication with the Fleet Dashboard API

## Requirements

### Requirement 1

**User Story:** As a fleet manager, I want to view a list of all vehicles in my fleet, so that I can see an overview of my vehicle inventory and their assignment status.

#### Acceptance Criteria

1. WHEN a fleet manager navigates to the vehicles page THEN the Fleet Manager Dashboard SHALL display a paginated table showing all vehicles
2. WHEN displaying the vehicle list THEN the Fleet Manager Dashboard SHALL show vehicle name, VIN, make, model, year, and assigned driver name for each vehicle
3. WHEN the vehicle list loads THEN the Fleet Manager Dashboard SHALL fetch data from the GET /api/vehicles endpoint with pagination parameters
4. WHEN a vehicle has no assigned driver THEN the Fleet Manager Dashboard SHALL display a null or empty state indicator in the driver name column
5. WHEN pagination controls are used THEN the Fleet Manager Dashboard SHALL update the displayed vehicles and maintain the page state

### Requirement 2

**User Story:** As a fleet manager, I want to view detailed information about a specific vehicle, so that I can see its complete specifications, assigned driver, trip history, and last known location.

#### Acceptance Criteria

1. WHEN a fleet manager clicks on a vehicle in the list THEN the Fleet Manager Dashboard SHALL display the vehicle details view
2. WHEN displaying vehicle details THEN the Fleet Manager Dashboard SHALL show all vehicle specifications, assigned driver information, total trips count, and last known GPS location
3. WHEN the vehicle details view loads THEN the Fleet Manager Dashboard SHALL fetch data from the GET /api/vehicles/{id} endpoint
4. WHEN a vehicle has a last known location THEN the Fleet Manager Dashboard SHALL display the coordinates on an interactive Leaflet map with a marker
5. WHEN a vehicle has no last known location THEN the Fleet Manager Dashboard SHALL display a message indicating no location data is available

### Requirement 3

**User Story:** As a fleet manager, I want to view a list of all drivers in my fleet, so that I can see an overview of my driver roster and their assignment status.

#### Acceptance Criteria

1. WHEN a fleet manager navigates to the drivers page THEN the Fleet Manager Dashboard SHALL display a paginated table showing all drivers
2. WHEN displaying the driver list THEN the Fleet Manager Dashboard SHALL show driver name, phone number, assigned vehicle name, and active status for each driver
3. WHEN the driver list loads THEN the Fleet Manager Dashboard SHALL fetch data from the GET /api/drivers endpoint with pagination parameters
4. WHEN a driver has no assigned vehicle THEN the Fleet Manager Dashboard SHALL display a null or empty state indicator in the vehicle name column
5. WHEN pagination controls are used THEN the Fleet Manager Dashboard SHALL update the displayed drivers and maintain the page state

### Requirement 4

**User Story:** As a fleet manager, I want to view detailed information about a specific driver, so that I can see their complete profile, assigned vehicle, trip history, and last known location.

#### Acceptance Criteria

1. WHEN a fleet manager clicks on a driver in the list THEN the Fleet Manager Dashboard SHALL display the driver details view
2. WHEN displaying driver details THEN the Fleet Manager Dashboard SHALL show driver name, phone number, assigned vehicle information, total trips count, and last known GPS location
3. WHEN the driver details view loads THEN the Fleet Manager Dashboard SHALL fetch data from the GET /api/drivers/{id} endpoint
4. WHEN a driver has a last known location THEN the Fleet Manager Dashboard SHALL display the coordinates on an interactive Leaflet map with a marker
5. WHEN a driver has no last known location THEN the Fleet Manager Dashboard SHALL display a message indicating no location data is available

### Requirement 5

**User Story:** As a fleet manager, I want to view a list of all trips, so that I can monitor fleet activity and review trip summaries.

#### Acceptance Criteria

1. WHEN a fleet manager navigates to the trips page THEN the Fleet Manager Dashboard SHALL display a paginated table showing all trips sorted by most recent first
2. WHEN displaying the trip list THEN the Fleet Manager Dashboard SHALL show trip ID, vehicle name, driver name, start time, end time, duration, and distance for each trip
3. WHEN the trip list loads THEN the Fleet Manager Dashboard SHALL fetch data from the GET /api/trips endpoint with pagination parameters
4. WHEN displaying timestamps THEN the Fleet Manager Dashboard SHALL format them in a human-readable format
5. WHEN pagination controls are used THEN the Fleet Manager Dashboard SHALL update the displayed trips and maintain the page state

### Requirement 6

**User Story:** As a fleet manager, I want to view detailed information about a specific trip, so that I can analyze the complete journey including route, speed metrics, and idle time.

#### Acceptance Criteria

1. WHEN a fleet manager clicks on a trip in the list THEN the Fleet Manager Dashboard SHALL navigate to a dedicated trip details page
2. WHEN displaying trip details THEN the Fleet Manager Dashboard SHALL show all trip metrics including vehicle name, driver name, start/end times, duration, distance, max speed, average speed, and idle time
3. WHEN the trip details page loads THEN the Fleet Manager Dashboard SHALL fetch data from the GET /api/trips/{id} endpoint
4. WHEN a trip has route data THEN the Fleet Manager Dashboard SHALL display the complete GPS route as a polyline on an interactive Leaflet map
5. WHEN a trip has start and end locations THEN the Fleet Manager Dashboard SHALL display markers on the map for both locations
6. WHEN the route polyline is displayed THEN the Fleet Manager Dashboard SHALL automatically fit the map bounds to show the entire route

### Requirement 7

**User Story:** As a fleet manager, I want to view GPS tracking data for a specific driver over a date range, so that I can monitor driver movements and verify their locations.

#### Acceptance Criteria

1. WHEN a fleet manager navigates to the driver GPS tracking page THEN the Fleet Manager Dashboard SHALL display a date range selector and a map
2. WHEN a fleet manager selects a start date and end date THEN the Fleet Manager Dashboard SHALL validate that the date range does not exceed 5 days
3. WHEN the date range is valid and submitted THEN the Fleet Manager Dashboard SHALL fetch data from the GET /api/drivers/{id}/gps-tracking endpoint with the specified date parameters
4. WHEN GPS tracking data is received THEN the Fleet Manager Dashboard SHALL display all GPS pings as markers on an interactive Leaflet map
5. WHEN GPS pings are displayed THEN the Fleet Manager Dashboard SHALL show a polyline connecting the points in chronological order
6. WHEN a GPS marker is clicked THEN the Fleet Manager Dashboard SHALL display a popup showing the timestamp of that ping
7. WHEN no GPS data exists for the date range THEN the Fleet Manager Dashboard SHALL display a message indicating no tracking data is available
8. WHEN the date range exceeds 5 days THEN the Fleet Manager Dashboard SHALL display an error message and prevent the API request

### Requirement 8

**User Story:** As a fleet manager, I want all API requests to be authenticated with my JWT token, so that my fleet data remains secure and isolated from other fleets.

#### Acceptance Criteria

1. WHEN any API request is made to the Fleet Dashboard API THEN the Fleet Manager Dashboard SHALL include the JWT token in the Authorization header
2. WHEN the JWT token is missing or invalid THEN the Fleet Manager Dashboard SHALL handle 401 Unauthorized errors and redirect to the login page
3. WHEN the user lacks the fleet_manager role THEN the Fleet Manager Dashboard SHALL handle 403 Forbidden errors and display an appropriate error message
4. WHEN a resource belongs to a different fleet THEN the Fleet Manager Dashboard SHALL handle 403 or 404 errors gracefully
5. WHEN any API error occurs THEN the Fleet Manager Dashboard SHALL display user-friendly error messages without exposing technical details

### Requirement 9

**User Story:** As a fleet manager, I want the driver registration page to display the list of existing drivers, so that I can see all drivers in one place after creating new ones.

#### Acceptance Criteria

1. WHEN a fleet manager is on the driver registration page THEN the Fleet Manager Dashboard SHALL display the driver list component below the registration form
2. WHEN a new driver is successfully created THEN the Fleet Manager Dashboard SHALL refresh the driver list to include the newly created driver
3. WHEN the driver list is displayed on the registration page THEN the Fleet Manager Dashboard SHALL use the same driver list component used on the drivers page
4. WHEN the driver list loads THEN the Fleet Manager Dashboard SHALL fetch data from the GET /api/drivers endpoint
5. WHEN the driver list is empty THEN the Fleet Manager Dashboard SHALL display an appropriate empty state message

### Requirement 10

**User Story:** As a fleet manager, I want consistent navigation between list and detail views, so that I can easily explore my fleet data.

#### Acceptance Criteria

1. WHEN a fleet manager clicks on a vehicle row in the vehicle list THEN the Fleet Manager Dashboard SHALL navigate to the vehicle details view
2. WHEN a fleet manager clicks on a driver row in the driver list THEN the Fleet Manager Dashboard SHALL navigate to the driver details view
3. WHEN a fleet manager clicks on a trip row in the trip list THEN the Fleet Manager Dashboard SHALL navigate to the trip details page
4. WHEN viewing any detail page THEN the Fleet Manager Dashboard SHALL provide a back button or breadcrumb navigation to return to the list view
5. WHEN navigation occurs THEN the Fleet Manager Dashboard SHALL maintain the user's authentication state
