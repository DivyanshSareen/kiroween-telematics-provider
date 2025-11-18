# Requirements Document

## Introduction

This feature enhances the driver registration process by automatically creating and assigning a dummy vehicle to newly registered drivers. Currently, when a driver is registered through either the `RegisterDriver` or `CreateDriverAccount` endpoints, no vehicle is automatically assigned. This creates an incomplete driver profile and requires manual vehicle assignment as a separate step. This feature will streamline the onboarding process by ensuring every driver has an associated vehicle immediately upon registration.

## Glossary

- **Fleet Auth Service**: The authentication and user management service responsible for registering fleet managers and drivers
- **Driver**: A user with role "driver" who operates vehicles within a fleet
- **Dummy Vehicle**: A placeholder vehicle record with generic attributes (make, model, year, VIN) automatically created for testing or initial setup purposes
- **Vehicle Assignment**: The process of linking a vehicle record to a driver user record via the vehicle_id field in the users table
- **Fleet Manager**: A user with role "fleet_manager" who manages drivers and vehicles within their fleet
- **Registration Endpoint**: HTTP API endpoints that create new driver user accounts (RegisterDriver and CreateDriverAccount)

## Requirements

### Requirement 1

**User Story:** As a fleet manager, I want drivers to automatically receive a dummy vehicle when I create their account, so that I don't have to manually assign vehicles as a separate step.

#### Acceptance Criteria

1. WHEN a fleet manager creates a driver account via the CreateDriverAccount endpoint, THE Fleet Auth Service SHALL create a new vehicle record in the vehicles table with dummy data
2. WHEN a fleet manager creates a driver account via the CreateDriverAccount endpoint, THE Fleet Auth Service SHALL assign the newly created vehicle to the driver by setting the vehicle_id field in the users table
3. WHEN the vehicle creation succeeds, THE Fleet Auth Service SHALL include the vehicle details in the API response
4. IF the vehicle creation fails, THEN THE Fleet Auth Service SHALL roll back the driver account creation to maintain data consistency
5. THE Fleet Auth Service SHALL generate a unique VIN for each dummy vehicle to prevent duplicate key violations

### Requirement 2

**User Story:** As a system administrator, I want the RegisterDriver endpoint to also auto-assign dummy vehicles, so that all driver registration paths have consistent behavior.

#### Acceptance Criteria

1. WHEN a driver is registered via the RegisterDriver endpoint, THE Fleet Auth Service SHALL create a new vehicle record with dummy data
2. WHEN a driver is registered via the RegisterDriver endpoint, THE Fleet Auth Service SHALL assign the newly created vehicle to the driver
3. THE Fleet Auth Service SHALL use the same dummy vehicle generation logic for both registration endpoints to ensure consistency
4. THE Fleet Auth Service SHALL include vehicle details in the RegisterDriver API response

### Requirement 3

**User Story:** As a developer, I want dummy vehicles to have realistic placeholder data, so that they can be easily identified and replaced with real vehicle information later.

#### Acceptance Criteria

1. THE Fleet Auth Service SHALL set the vehicle name to "Dummy Vehicle - [driver_username]" to clearly identify it as a placeholder
2. THE Fleet Auth Service SHALL set the vehicle make to "Generic"
3. THE Fleet Auth Service SHALL set the vehicle model to "Placeholder"
4. THE Fleet Auth Service SHALL set the vehicle year to the current year
5. THE Fleet Auth Service SHALL generate a unique VIN using a combination of timestamp and random characters to ensure uniqueness

### Requirement 4

**User Story:** As a fleet manager, I want vehicle creation failures to not leave orphaned driver accounts, so that my database remains consistent.

#### Acceptance Criteria

1. WHEN vehicle creation fails during driver registration, THE Fleet Auth Service SHALL delete the created driver user record
2. WHEN vehicle creation fails, THE Fleet Auth Service SHALL return an error response with status code 500 and error code "VEHICLE_CREATION_FAILED"
3. THE Fleet Auth Service SHALL log vehicle creation failures with sufficient detail for debugging
4. THE Fleet Auth Service SHALL execute vehicle creation and driver creation within a single database transaction to ensure atomicity
