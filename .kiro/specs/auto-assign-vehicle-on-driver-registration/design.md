# Design Document

## Overview

This design extends the driver registration functionality in the Fleet Auth Service to automatically create and assign a dummy vehicle to each newly registered driver. The feature ensures that drivers have an associated vehicle immediately upon account creation, eliminating the need for manual vehicle assignment as a separate administrative step.

The implementation will modify two existing registration flows:
1. `RegisterDriver` endpoint in `auth_service.go` - Simple driver registration
2. `CreateDriverAccount` endpoint in `user_management_service.go` - Fleet manager-initiated driver creation

Both flows will be enhanced with vehicle creation logic that executes within the same transaction context as user creation, ensuring data consistency through proper rollback mechanisms.

## Architecture

### Component Overview

```
┌─────────────────────────────────────────────────────────────┐
│                    HTTP Handler Layer                        │
│  ┌──────────────────┐      ┌──────────────────────────┐    │
│  │  AuthHandler     │      │ UserManagementHandler    │    │
│  │  RegisterDriver  │      │ CreateDriverAccount      │    │
│  └────────┬─────────┘      └────────┬─────────────────┘    │
└───────────┼──────────────────────────┼──────────────────────┘
            │                          │
            ▼                          ▼
┌─────────────────────────────────────────────────────────────┐
│                    Service Layer                             │
│  ┌──────────────────┐      ┌──────────────────────────┐    │
│  │  AuthService     │      │ UserManagementService    │    │
│  │  - RegisterDriver│      │ - CreateDriverAccount    │    │
│  │  - createVehicle │      │ - createVehicle          │    │
│  └────────┬─────────┘      └────────┬─────────────────┘    │
└───────────┼──────────────────────────┼──────────────────────┘
            │                          │
            └──────────┬───────────────┘
                       ▼
            ┌──────────────────────┐
            │  VehicleService      │
            │  (New Component)     │
            │  - CreateDummyVehicle│
            │  - GenerateVIN       │
            └──────────┬───────────┘
                       ▼
            ┌──────────────────────┐
            │  Supabase Client     │
            │  - vehicles table    │
            │  - users table       │
            └──────────────────────┘
```

### Data Flow

1. **Driver Registration Request** → Handler receives registration request
2. **User Creation** → Service creates user in Supabase Auth and users table
3. **Vehicle Creation** → Service creates dummy vehicle in vehicles table
4. **Vehicle Assignment** → Service updates user record with vehicle_id
5. **Response** → Handler returns user details including vehicle information

### Transaction Management

The implementation will use a pseudo-transaction pattern with explicit rollback steps:
- Create user in Supabase Auth
- Create user in database
- Create vehicle in database
- Update user with vehicle_id
- If any step fails, rollback all previous steps in reverse order

## Components and Interfaces

### New Component: VehicleService

A new service component will be created to handle vehicle-related operations within the auth service.

```go
// VehicleService handles vehicle operations for the auth service
type VehicleService interface {
    CreateDummyVehicle(fleetID int64, driverUsername string) (*Vehicle, error)
    DeleteVehicle(vehicleID int64) error
}

type vehicleService struct {
    supabaseClient *client.SupabaseClient
}

// Vehicle represents a vehicle record
type Vehicle struct {
    ID      int64
    FleetID int64
    Name    string
    Make    string
    Model   string
    Year    int
    VIN     string
}
```

### Modified Components

#### AuthService

Add vehicle creation to `RegisterDriver` method:

```go
func (s *authService) RegisterDriver(username, password string, fleetID int64) (*models.User, error) {
    // Existing user creation logic...
    
    // NEW: Create dummy vehicle
    vehicle, err := s.vehicleService.CreateDummyVehicle(fleetID, username)
    if err != nil {
        s.rollbackAuthUser(authResp.User.ID)
        s.rollbackDatabaseUser(user.ID)
        return nil, fmt.Errorf("failed to create vehicle: %w", err)
    }
    
    // NEW: Update user with vehicle_id
    err = s.assignVehicleToUser(user.ID, vehicle.ID)
    if err != nil {
        s.rollbackVehicle(vehicle.ID)
        s.rollbackAuthUser(authResp.User.ID)
        s.rollbackDatabaseUser(user.ID)
        return nil, fmt.Errorf("failed to assign vehicle: %w", err)
    }
    
    user.VehicleID = &vehicle.ID
    return user, nil
}
```

#### UserManagementService

Add vehicle creation to `CreateDriverAccount` method with similar logic.

## Data Models

### Vehicle Table Schema (Existing)

```sql
CREATE TABLE vehicles (
    id BIGINT PRIMARY KEY,
    fleet_id BIGINT NOT NULL REFERENCES fleets(id),
    name VARCHAR NOT NULL,
    make VARCHAR NOT NULL,
    model VARCHAR NOT NULL,
    year INTEGER NOT NULL,
    vin VARCHAR NOT NULL UNIQUE,
    created_at TIMESTAMP DEFAULT NOW(),
    user_id UUID REFERENCES users(id)
);
```

### Dummy Vehicle Data Format

```go
Vehicle{
    ID:      <generated_random_id>,
    FleetID: <driver_fleet_id>,
    Name:    "Dummy Vehicle - <driver_username>",
    Make:    "Generic",
    Model:   "Placeholder",
    Year:    <current_year>,
    VIN:     <generated_unique_vin>,
}
```

### VIN Generation Algorithm

```
Format: DUMMY<timestamp><random_chars>
Example: DUMMY1700000000ABC

Components:
- Prefix: "DUMMY" (5 chars)
- Timestamp: Unix timestamp in seconds (10 chars)
- Random: 2 random uppercase letters (2 chars)
Total: 17 characters (standard VIN length)
```

## Error Handling

### Error Scenarios and Responses

| Scenario | HTTP Status | Error Code | Rollback Actions |
|----------|-------------|------------|------------------|
| Vehicle creation fails | 500 | VEHICLE_CREATION_FAILED | Delete auth user, delete database user |
| Vehicle assignment fails | 500 | VEHICLE_ASSIGNMENT_FAILED | Delete vehicle, delete auth user, delete database user |
| VIN generation collision | 500 | VEHICLE_CREATION_FAILED | Retry with new VIN (max 3 attempts) |
| Database connection error | 500 | DATABASE_ERROR | Delete auth user if created |

### Rollback Methods

```go
// rollbackVehicle deletes a vehicle from the database
func (s *authService) rollbackVehicle(vehicleID int64) {
    _, _, err := s.supabaseClient.Client().From("vehicles").
        Delete("", "").
        Eq("id", fmt.Sprintf("%d", vehicleID)).
        Execute()
    if err != nil {
        fmt.Printf("Warning: Failed to rollback vehicle %d: %v\n", vehicleID, err)
    }
}

// rollbackDatabaseUser deletes a user from the users table
func (s *authService) rollbackDatabaseUser(userID string) {
    _, _, err := s.supabaseClient.Client().From("users").
        Delete("", "").
        Eq("id", userID).
        Execute()
    if err != nil {
        fmt.Printf("Warning: Failed to rollback database user %s: %v\n", userID, err)
    }
}
```

### Audit Logging

All vehicle creation operations will be logged through the existing audit service:

```go
s.auditService.LogAccountManagement(
    userID, 
    "create_dummy_vehicle", 
    fmt.Sprintf("Created dummy vehicle %d for driver %s", vehicleID, username)
)
```

## Testing Strategy

### Unit Tests

1. **VehicleService Tests**
   - Test dummy vehicle creation with valid inputs
   - Test VIN generation uniqueness
   - Test vehicle deletion for rollback
   - Test error handling for database failures

2. **AuthService Tests**
   - Test RegisterDriver with successful vehicle creation
   - Test RegisterDriver rollback on vehicle creation failure
   - Test RegisterDriver rollback on vehicle assignment failure

3. **UserManagementService Tests**
   - Test CreateDriverAccount with successful vehicle creation
   - Test CreateDriverAccount rollback scenarios

### Integration Tests

1. **End-to-End Registration Flow**
   - Register driver and verify vehicle is created
   - Verify vehicle is assigned to driver (vehicle_id set)
   - Verify vehicle appears in driver_vehicles view
   - Verify vehicle data matches expected dummy format

2. **Rollback Scenarios**
   - Simulate vehicle creation failure and verify user rollback
   - Simulate vehicle assignment failure and verify complete rollback
   - Verify no orphaned records remain after failures

3. **Concurrent Registration**
   - Test multiple simultaneous driver registrations
   - Verify VIN uniqueness across concurrent operations
   - Verify no race conditions in vehicle creation

### Manual Testing

1. Register driver via RegisterDriver endpoint
2. Verify response includes vehicle details
3. Query driver_vehicles view to confirm assignment
4. Register driver via CreateDriverAccount endpoint
5. Verify consistent behavior across both endpoints
6. Attempt to register driver with invalid fleet_id
7. Verify proper error handling and rollback

## Implementation Notes

### Dependencies

- Existing: `internal/client/supabase.go` - Supabase client for database operations
- Existing: `internal/util/id.go` - Random ID generation utility
- New: `internal/service/vehicle_service.go` - Vehicle operations service

### Configuration

No new configuration required. Uses existing Supabase connection settings.

### Database Migrations

No schema changes required. The vehicles table already exists with the necessary structure.

### API Response Changes

Both registration endpoints will include vehicle information in their responses:

```json
{
  "message": "Driver registered successfully",
  "user": {
    "id": "uuid",
    "username": "driver123",
    "role": "driver",
    "fleet_id": 12345,
    "vehicle_id": 67890
  },
  "vehicle": {
    "id": 67890,
    "name": "Dummy Vehicle - driver123",
    "make": "Generic",
    "model": "Placeholder",
    "year": 2025,
    "vin": "DUMMY1700000000ABC"
  }
}
```

### Performance Considerations

- Vehicle creation adds ~50-100ms to registration time
- VIN generation is lightweight (timestamp + random chars)
- Rollback operations are asynchronous and don't block response
- No additional database indexes required

### Security Considerations

- Vehicle creation uses same authentication as user creation
- VIN format prevents collision with real VINs (DUMMY prefix)
- Rollback operations use service key authentication
- No sensitive data in dummy vehicle records
