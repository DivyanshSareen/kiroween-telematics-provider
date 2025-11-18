# Implementation Plan

- [x] 1. Create vehicle model and service infrastructure
  - Create `internal/models/vehicle.go` with Vehicle struct matching database schema
  - Create `internal/service/vehicle_service.go` with VehicleService interface and implementation
  - Implement `CreateDummyVehicle` method that generates vehicle with dummy data
  - Implement `GenerateVIN` method using timestamp and random characters (format: DUMMY<timestamp><random>)
  - Implement `DeleteVehicle` method for rollback scenarios
  - Add VehicleService to service interfaces in `internal/service/interfaces.go`
  - _Requirements: 1.1, 1.5, 3.1, 3.2, 3.3, 3.4, 3.5_

- [x] 2. Integrate vehicle creation into RegisterDriver flow
  - [x] 2.1 Modify AuthService to include VehicleService dependency
    - Update `authService` struct to include `vehicleService VehicleService` field
    - Update `NewAuthService` constructor to accept VehicleService parameter
    - _Requirements: 2.1, 2.2_

  - [x] 2.2 Enhance RegisterDriver method with vehicle creation logic
    - After successful user creation, call `vehicleService.CreateDummyVehicle` with fleet_id and username
    - Update user record with vehicle_id using Supabase client
    - Add rollback logic: if vehicle creation fails, delete auth user and database user
    - Add rollback logic: if vehicle assignment fails, delete vehicle, auth user, and database user
    - Set user.VehicleID in response object
    - _Requirements: 2.1, 2.2, 4.1, 4.2, 4.4_

  - [x] 2.3 Update RegisterDriver handler response to include vehicle details
    - Modify response in `auth_handler.go` to include vehicle information
    - Add vehicle object with id, name, make, model, year, vin fields
    - _Requirements: 2.4_

- [x] 3. Integrate vehicle creation into CreateDriverAccount flow
  - [x] 3.1 Modify UserManagementService to include VehicleService dependency
    - Update `userManagementService` struct to include `vehicleService VehicleService` field
    - Update `NewUserManagementService` constructor to accept VehicleService parameter
    - _Requirements: 1.1, 1.2_

  - [x] 3.2 Enhance CreateDriverAccount method with vehicle creation logic
    - After successful user creation, call `vehicleService.CreateDummyVehicle` with fleet_id and username
    - Update user record with vehicle_id using Supabase client
    - Add rollback logic: if vehicle creation fails, delete auth user and database user
    - Add rollback logic: if vehicle assignment fails, delete vehicle, auth user, and database user
    - Set user.VehicleID in response object
    - _Requirements: 1.1, 1.2, 1.4, 4.1, 4.2, 4.4_

  - [x] 3.3 Update CreateDriverAccount handler response to include vehicle details
    - Modify response in `user_management_handler.go` to include vehicle information
    - Add vehicle object with id, name, make, model, year, vin fields
    - _Requirements: 1.3_

- [x] 4. Wire up services in main application
  - Update `cmd/server/main.go` to instantiate VehicleService
  - Pass VehicleService to AuthService and UserManagementService constructors
  - Ensure proper dependency injection order
  - _Requirements: 1.1, 2.1_

- [x] 5. Add audit logging for vehicle operations
  - Add audit log entry when dummy vehicle is created successfully
  - Add audit log entry when vehicle creation fails
  - Use existing AuditService.LogAccountManagement method
  - _Requirements: 4.3_

- [ ]* 6. Add error handling and validation tests
  - Write unit tests for VehicleService.CreateDummyVehicle
  - Write unit tests for VehicleService.GenerateVIN to verify uniqueness
  - Write unit tests for RegisterDriver rollback scenarios
  - Write unit tests for CreateDriverAccount rollback scenarios
  - _Requirements: 4.1, 4.2, 4.4_
