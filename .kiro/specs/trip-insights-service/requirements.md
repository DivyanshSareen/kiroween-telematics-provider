# Requirements Document

## Introduction

The Trip Insights Service is a batch processing system that analyzes GPS ping data to identify logical trips, calculate trip metrics, and populate the trips table. The service processes unassigned GPS pings, groups them into coherent trips based on temporal and spatial patterns, and enriches trip records with calculated statistics such as distance, speed, duration, and idle time.

## Glossary

- **Trip Insights Service**: The batch processing system that analyzes GPS pings and generates trip records
- **GPS Ping**: A single location data point containing vehicle position, timestamp, and identifiers
- **Trip**: A logical journey from start to end, represented by a sequence of GPS pings
- **Unassigned Ping**: A GPS ping record where trip_id is NULL
- **Time Gap Threshold**: The maximum time interval between consecutive pings before a new trip is detected (default: 15 minutes)
- **Stationary Threshold**: The maximum distance a vehicle can move while being considered stationary (default: 50 meters)
- **Idle Period**: A duration where the vehicle remains stationary during a trip (default: 10 minutes minimum)
- **Batch Processing Window**: The time range of GPS pings processed in a single execution cycle

## Requirements

### Requirement 1

**User Story:** As a fleet manager, I want GPS pings to be automatically grouped into logical trips, so that I can analyze vehicle usage patterns and driver behavior.

#### Acceptance Criteria

1. WHEN the Trip Insights Service executes, THE Trip Insights Service SHALL retrieve all unassigned GPS pings ordered by vehicle_id and timestamp
2. WHEN consecutive GPS pings from the same vehicle have a time gap exceeding the Time Gap Threshold, THE Trip Insights Service SHALL create a new trip record
3. WHEN a vehicle remains within the Stationary Threshold for a duration exceeding the Idle Period, THE Trip Insights Service SHALL terminate the current trip
4. WHEN GPS pings are grouped into a trip, THE Trip Insights Service SHALL update each GPS ping record with the assigned trip_id
5. WHERE a trip contains fewer than 2 GPS pings, THE Trip Insights Service SHALL discard the trip and leave those pings unassigned

### Requirement 2

**User Story:** As a fleet manager, I want trip records to include calculated metrics like distance, speed, and duration, so that I can evaluate trip efficiency and vehicle performance.

#### Acceptance Criteria

1. WHEN creating a trip record, THE Trip Insights Service SHALL calculate the total distance in meters using the Haversine formula between consecutive GPS ping coordinates
2. WHEN creating a trip record, THE Trip Insights Service SHALL calculate the duration in seconds as the difference between the last and first ping timestamps
3. WHEN creating a trip record, THE Trip Insights Service SHALL calculate the average speed in km/h as total distance divided by total duration
4. WHEN creating a trip record, THE Trip Insights Service SHALL identify the maximum speed in km/h from consecutive ping intervals
5. WHEN creating a trip record, THE Trip Insights Service SHALL count the total number of GPS pings associated with the trip

### Requirement 3

**User Story:** As a fleet manager, I want trips to include start and end location information, so that I can understand route patterns and common destinations.

#### Acceptance Criteria

1. WHEN creating a trip record, THE Trip Insights Service SHALL set the start_location as a PostGIS POINT using the first GPS ping coordinates
2. WHEN creating a trip record, THE Trip Insights Service SHALL set the end_location as a PostGIS POINT using the last GPS ping coordinates
3. WHEN creating a trip record, THE Trip Insights Service SHALL set the start_time from the first GPS ping timestamp
4. WHEN creating a trip record, THE Trip Insights Service SHALL set the end_time from the last GPS ping timestamp
5. WHEN creating a trip record, THE Trip Insights Service SHALL construct the route as a PostGIS LINESTRING from all GPS ping coordinates in chronological order

### Requirement 4

**User Story:** As a fleet manager, I want to identify idle time during trips, so that I can optimize routes and reduce fuel waste.

#### Acceptance Criteria

1. WHEN analyzing GPS pings within a trip, THE Trip Insights Service SHALL identify periods where the vehicle moves less than the Stationary Threshold between consecutive pings
2. WHEN consecutive stationary periods are detected, THE Trip Insights Service SHALL accumulate the total idle time in seconds
3. WHEN creating a trip record, THE Trip Insights Service SHALL store the total idle_time_seconds in the trips table
4. WHERE no idle periods are detected, THE Trip Insights Service SHALL set idle_time_seconds to 0

### Requirement 5

**User Story:** As a system administrator, I want the Trip Insights Service to run periodically without manual intervention, so that trip data is continuously updated as new GPS pings arrive.

#### Acceptance Criteria

1. THE Trip Insights Service SHALL support execution as a standalone command-line application
2. THE Trip Insights Service SHALL accept configuration parameters for Time Gap Threshold, Stationary Threshold, and Idle Period via environment variables
3. WHEN the Trip Insights Service completes processing, THE Trip Insights Service SHALL log the number of trips created and GPS pings processed
4. WHEN the Trip Insights Service encounters database errors, THE Trip Insights Service SHALL log the error details and exit with a non-zero status code
5. THE Trip Insights Service SHALL process GPS pings in batches to limit memory usage and database load

### Requirement 6

**User Story:** As a system administrator, I want the Trip Insights Service to handle concurrent executions safely, so that multiple instances don't create duplicate trips or corrupt data.

#### Acceptance Criteria

1. WHEN the Trip Insights Service begins processing, THE Trip Insights Service SHALL use database transactions to ensure atomicity of trip creation and ping updates
2. WHEN multiple service instances attempt to process the same GPS pings, THE Trip Insights Service SHALL use row-level locking to prevent duplicate trip creation
3. WHEN a database transaction fails, THE Trip Insights Service SHALL roll back all changes and leave GPS pings unassigned
4. WHEN the Trip Insights Service completes successfully, THE Trip Insights Service SHALL commit all trip records and ping updates atomically

### Requirement 7

**User Story:** As a fleet manager, I want ongoing trips to be handled correctly, so that trips in progress are not prematurely closed and split into multiple trip records.

#### Acceptance Criteria

1. WHEN processing GPS pings for a vehicle, THE Trip Insights Service SHALL exclude pings from the most recent time window equal to the Time Gap Threshold
2. WHEN the most recent ping for a vehicle is within the Time Gap Threshold from the current time, THE Trip Insights Service SHALL leave those pings unassigned
3. WHEN a previously created trip receives additional GPS pings in subsequent processing runs, THE Trip Insights Service SHALL update the existing trip record with recalculated metrics
4. WHEN updating an existing trip, THE Trip Insights Service SHALL extend the end_time, recalculate distance, speed, duration, and append new coordinates to the route

### Requirement 8

**User Story:** As a developer, I want the Trip Insights Service to support reprocessing historical data, so that I can regenerate trips after adjusting detection parameters.

#### Acceptance Criteria

1. WHERE a reprocessing flag is provided, THE Trip Insights Service SHALL clear existing trip_id values for the specified time range
2. WHERE a reprocessing flag is provided, THE Trip Insights Service SHALL delete existing trip records for the specified time range
3. WHERE a time range is specified, THE Trip Insights Service SHALL process only GPS pings within that range
4. WHERE no time range is specified, THE Trip Insights Service SHALL process all unassigned GPS pings
