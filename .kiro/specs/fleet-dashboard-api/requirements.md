# Requirements Document

## Introduction

The Fleet Dashboard API provides RESTful endpoints for a web-based fleet management dashboard. It enables fleet managers to monitor vehicle activity, analyze trip data, track driver performance, and gain operational insights. The API aggregates data from the existing trips, vehicles, drivers, and GPS pings tables to deliver actionable information based on historical trip data. This Phase 1 implementation focuses on completed trip analysis without real-time location tracking, which is planned for Phase 2 along with query caching for performance optimization.

## Glossary

- **Dashboard API**: The RESTful API service that provides fleet management data to frontend applications
- **Fleet Manager**: A user who monitors and manages fleet operations through the dashboard
- **Trip Analytics**: Computed metrics from completed trips including distance, speed, idle time, and duration
- **Vehicle Status**: The current operational state of a vehicle based on recent trip data
- **Driver Performance**: Aggregated metrics showing driver behavior and efficiency
- **Time Range Filter**: A date/time boundary used to filter historical data for analysis

## Requirements

### Requirement 1: Fleet Overview

**User Story:** As a fleet manager, I want to see a high-level overview of my fleet's current status, so that I can quickly assess operational health

#### Acceptance Criteria

1. WHEN the Fleet Manager requests fleet overview data, THE Dashboard API SHALL return the total count of vehicles in the fleet
2. WHEN the Fleet Manager requests fleet overview data, THE Dashboard API SHALL return the count of vehicles that completed trips within the last 24 hours
3. WHEN the Fleet Manager requests fleet overview data, THE Dashboard API SHALL return the count of vehicles with no trip activity within the last 24 hours
4. WHEN the Fleet Manager requests fleet overview data, THE Dashboard API SHALL return the total count of active drivers
5. WHEN the Fleet Manager requests fleet overview data, THE Dashboard API SHALL return the total trip count for a specified time range

### Requirement 2: Vehicle List and Details

**User Story:** As a fleet manager, I want to view all vehicles in my fleet with their current status, so that I can identify which vehicles need attention

#### Acceptance Criteria

1. WHEN the Fleet Manager requests the vehicle list, THE Dashboard API SHALL return all vehicles with their basic information including name, make, model, year, and VIN
2. WHEN the Fleet Manager requests the vehicle list, THE Dashboard API SHALL include the assigned driver name for each vehicle
3. WHEN the Fleet Manager requests the vehicle list, THE Dashboard API SHALL include the timestamp of each vehicle's most recent trip
4. WHEN the Fleet Manager requests the vehicle list, THE Dashboard API SHALL support pagination with configurable page size
5. WHEN the Fleet Manager requests details for a specific vehicle, THE Dashboard API SHALL return the vehicle's complete trip history for a specified time range

### Requirement 3: Trip Analytics

**User Story:** As a fleet manager, I want to analyze trip data across my fleet, so that I can identify trends and optimize operations

#### Acceptance Criteria

1. WHEN the Fleet Manager requests trip analytics for a time range, THE Dashboard API SHALL return the total distance traveled across all trips in kilometers
2. WHEN the Fleet Manager requests trip analytics for a time range, THE Dashboard API SHALL return the total duration of all trips in hours
3. WHEN the Fleet Manager requests trip analytics for a time range, THE Dashboard API SHALL return the average trip distance in kilometers
4. WHEN the Fleet Manager requests trip analytics for a time range, THE Dashboard API SHALL return the average trip duration in minutes
5. WHEN the Fleet Manager requests trip analytics for a time range, THE Dashboard API SHALL return the fleet-wide average speed in kilometers per hour
6. WHEN the Fleet Manager requests trip analytics for a time range, THE Dashboard API SHALL return the total idle time across all trips in hours

### Requirement 4: Driver Performance Metrics

**User Story:** As a fleet manager, I want to see performance metrics for each driver, so that I can identify training needs and recognize top performers

#### Acceptance Criteria

1. WHEN the Fleet Manager requests driver performance data for a time range, THE Dashboard API SHALL return each driver's total trip count
2. WHEN the Fleet Manager requests driver performance data for a time range, THE Dashboard API SHALL return each driver's total distance traveled in kilometers
3. WHEN the Fleet Manager requests driver performance data for a time range, THE Dashboard API SHALL return each driver's average speed in kilometers per hour
4. WHEN the Fleet Manager requests driver performance data for a time range, THE Dashboard API SHALL return each driver's maximum recorded speed in kilometers per hour
5. WHEN the Fleet Manager requests driver performance data for a time range, THE Dashboard API SHALL return each driver's total idle time in hours
6. WHEN the Fleet Manager requests driver performance data for a time range, THE Dashboard API SHALL support sorting by any performance metric

### Requirement 5: Individual Trip Details

**User Story:** As a fleet manager, I want to view detailed information about specific trips, so that I can investigate incidents or verify route compliance

#### Acceptance Criteria

1. WHEN the Fleet Manager requests a specific trip by identifier, THE Dashboard API SHALL return the trip's start and end timestamps
2. WHEN the Fleet Manager requests a specific trip by identifier, THE Dashboard API SHALL return the trip's start and end location coordinates
3. WHEN the Fleet Manager requests a specific trip by identifier, THE Dashboard API SHALL return the trip's total distance in kilometers
4. WHEN the Fleet Manager requests a specific trip by identifier, THE Dashboard API SHALL return the trip's duration in minutes
5. WHEN the Fleet Manager requests a specific trip by identifier, THE Dashboard API SHALL return the trip's maximum speed, average speed, and idle time
6. WHEN the Fleet Manager requests a specific trip by identifier, THE Dashboard API SHALL return the vehicle and driver information associated with the trip
7. WHEN the Fleet Manager requests a specific trip by identifier, THE Dashboard API SHALL return the complete route as an ordered array of GPS coordinates

### Requirement 6: Recent Activity Feed

**User Story:** As a fleet manager, I want to see recent trip activity across my fleet, so that I can monitor ongoing operations

#### Acceptance Criteria

1. WHEN the Fleet Manager requests recent activity, THE Dashboard API SHALL return the most recent 50 completed trips ordered by end time
2. WHEN the Fleet Manager requests recent activity, THE Dashboard API SHALL include vehicle name, driver name, and trip duration for each trip
3. WHEN the Fleet Manager requests recent activity, THE Dashboard API SHALL include start and end timestamps for each trip
4. WHEN the Fleet Manager requests recent activity, THE Dashboard API SHALL include distance traveled for each trip
5. WHERE the Fleet Manager specifies a vehicle filter, THE Dashboard API SHALL return recent trips for only that vehicle
6. WHERE the Fleet Manager specifies a driver filter, THE Dashboard API SHALL return recent trips for only that driver

### Requirement 7: Time-Based Filtering

**User Story:** As a fleet manager, I want to filter all analytics and reports by custom date ranges, so that I can analyze specific time periods

#### Acceptance Criteria

1. WHEN the Fleet Manager provides a start date and end date, THE Dashboard API SHALL filter all trip-based queries to only include trips that ended within that range
2. WHEN the Fleet Manager provides only a start date, THE Dashboard API SHALL filter to include trips from that date to the current time
3. WHEN the Fleet Manager provides no date filters, THE Dashboard API SHALL default to the last 30 days of data
4. IF the Fleet Manager provides an end date before the start date, THEN THE Dashboard API SHALL return a validation error with HTTP status 400
5. THE Dashboard API SHALL accept date-time values in ISO 8601 format

### Requirement 8: API Response Standards

**User Story:** As a frontend developer, I want consistent API responses with proper error handling, so that I can build a reliable user interface

#### Acceptance Criteria

1. WHEN any request succeeds, THE Dashboard API SHALL return HTTP status 200 with the requested data in JSON format
2. IF a requested resource does not exist, THEN THE Dashboard API SHALL return HTTP status 404 with an error message
3. IF request parameters are invalid, THEN THE Dashboard API SHALL return HTTP status 400 with a descriptive error message
4. IF a server error occurs, THEN THE Dashboard API SHALL return HTTP status 500 with a generic error message
5. THE Dashboard API SHALL include appropriate CORS headers to allow requests from the frontend domain
6. THE Dashboard API SHALL return timestamps in ISO 8601 format with UTC timezone
7. THE Dashboard API SHALL return numeric values with consistent precision (distances to 2 decimal places, speeds to 1 decimal place)

### Requirement 9: Performance and Scalability

**User Story:** As a fleet manager, I want the dashboard to load quickly even with large amounts of historical data, so that I can work efficiently

#### Acceptance Criteria

1. WHEN the Fleet Manager requests any endpoint, THE Dashboard API SHALL respond within 2 seconds for datasets up to 10,000 trips
2. WHEN the Fleet Manager requests paginated data, THE Dashboard API SHALL limit response size to a maximum of 100 items per page
3. THE Dashboard API SHALL use database indexes on frequently queried fields including fleet_id, vehicle_id, driver_id, and trip end_time
4. THE Dashboard API SHALL execute aggregation queries using efficient SQL operations rather than in-memory processing
5. WHERE analytics queries span more than 90 days, THE Dashboard API SHALL suggest narrowing the time range in the response metadata
