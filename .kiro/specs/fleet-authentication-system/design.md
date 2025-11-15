# Fleet Authentication System Design

## Overview

The Fleet Authentication System provides secure authentication and authorization for the fleet management platform, supporting two distinct user types: fleet managers and drivers. The system leverages Supabase Auth as the authentication provider, implementing JWT-based security with role-based access control (RBAC) to ensure appropriate permissions for each user type.

The design integrates seamlessly with existing services (Dashboard API and GPS Generator) through middleware components, providing centralized authentication without disrupting current functionality.

## Architecture

### High-Level Architecture

```mermaid
graph TB
    FM[Fleet Manager] --> DA[Dashboard App]
    D[Driver] --> GPS[GPS Device/App]
    
    DA --> AM1[Auth Middleware]
    GPS --> AM2[Auth Middleware]
    
    AM1 --> API[Dashboard API]
    AM2 --> GPSG[GPS Generator]
    
    AM1 --> AS[Auth Service]
    AM2 --> AS
    
    AS --> SA[Supabase Auth]
    AS --> DB[(Database)]
    
    API --> DB
    GPSG --> DB
```

### Authentication Flow

1. **Fleet Manager Registration**: Fleet managers self-register through web interface with fleet assignment
2. **Driver Onboarding**: Fleet managers create driver accounts with initial credentials (username/password)
3. **Login Flow**: Both user types authenticate with credentials, receiving JWT tokens
4. **Authorization Flow**: Middleware validates tokens and enforces role-based permissions
5. **Token Refresh**: Automatic token refresh maintains session continuity

### Driver Onboarding Process

1. **Account Creation**: Fleet manager creates driver account through dashboard
2. **Credential Distribution**: Fleet manager provides driver with username and temporary password
3. **First Login**: Driver logs in through GPS device/app interface
4. **Password Change**: Driver can update password after first successful login
5. **Device Association**: GPS device/app stores authentication credentials for automatic login

### Design Decisions

- **Supabase Auth Choice**: Leverages proven authentication infrastructure with built-in JWT handling, reducing implementation complexity and security risks
- **Middleware Integration**: Non-invasive approach preserves existing API functionality while adding security
- **Role-Based Design**: Simple two-role system (fleet_manager, driver) provides clear separation of concerns
- **JWT Token Strategy**: Stateless authentication enables scalability and reduces server-side session management

## Components and Interfaces

### 1. Authentication Service

**Purpose**: Central authentication logic and Supabase integration

**Key Interfaces**:
```go
type AuthService interface {
    RegisterFleetManager(email, password, fleetID string) (*User, error)
    RegisterDriver(username, password, fleetID string) (*User, error)
    Login(credentials LoginRequest) (*AuthResponse, error)
    ValidateToken(token string) (*TokenClaims, error)
    RefreshToken(refreshToken string) (*AuthResponse, error)
    ResetPassword(email string) error
}
```

**Responsibilities**:
- User registration with role assignment
- Credential validation through Supabase
- JWT token generation and validation
- Password reset functionality
- Audit logging for authentication events

### 2. Authorization Middleware

**Purpose**: Request interception and token validation

**Key Interfaces**:
```go
type AuthMiddleware interface {
    ValidateJWT(next http.Handler) http.Handler
    RequireRole(role string) func(http.Handler) http.Handler
    ExtractUserContext(r *http.Request) (*UserContext, error)
}
```

**Integration Points**:
- Dashboard API: Protects all fleet management endpoints
- GPS Generator: Secures GPS ping submission endpoints

### 3. User Management Service

**Purpose**: Fleet manager operations for driver account management

**Key Interfaces**:
```go
type UserManagementService interface {
    CreateDriverAccount(fleetManagerID, driverDetails DriverRequest) (*User, string, error) // returns user and temp password
    ListFleetDrivers(fleetManagerID string) ([]User, error)
    DeactivateDriver(fleetManagerID, driverID string) error
    ResetDriverPassword(fleetManagerID, driverID string) (string, error) // returns new temp password
}

type DriverRequest struct {
    Username    string `json:"username"`
    FullName    string `json:"full_name"`
    PhoneNumber string `json:"phone_number,omitempty"`
    VehicleID   string `json:"vehicle_id,omitempty"`
}
```

**Access Control**: Fleet managers can only manage drivers within their assigned fleet

### 4. Audit Service

**Purpose**: Security event logging and monitoring

**Key Interfaces**:
```go
type AuditService interface {
    LogAuthenticationAttempt(userID, outcome, details string)
    LogAuthorizationFailure(userID, resource, action string)
    LogAccountManagement(managerID, action, targetUserID string)
    QueryAuditTrail(filters AuditFilters) ([]AuditEvent, error)
}
```

## Data Models

### User Model
```go
type User struct {
    ID          string    `json:"id"`
    Email       string    `json:"email,omitempty"`
    Username    string    `json:"username,omitempty"`
    Role        UserRole  `json:"role"`
    FleetID     string    `json:"fleet_id"`
    IsActive    bool      `json:"is_active"`
    CreatedAt   time.Time `json:"created_at"`
    UpdatedAt   time.Time `json:"updated_at"`
}

type UserRole string
const (
    RoleFleetManager UserRole = "fleet_manager"
    RoleDriver       UserRole = "driver"
)
```

### Authentication Models
```go
type LoginRequest struct {
    Email    string `json:"email,omitempty"`
    Username string `json:"username,omitempty"`
    Password string `json:"password"`
}

type AuthResponse struct {
    AccessToken  string `json:"access_token"`
    RefreshToken string `json:"refresh_token"`
    ExpiresIn    int    `json:"expires_in"`
    User         User   `json:"user"`
}

type TokenClaims struct {
    UserID   string   `json:"user_id"`
    Role     UserRole `json:"role"`
    FleetID  string   `json:"fleet_id"`
    jwt.StandardClaims
}
```

### Audit Model
```go
type AuditEvent struct {
    ID        string    `json:"id"`
    UserID    string    `json:"user_id"`
    Action    string    `json:"action"`
    Resource  string    `json:"resource"`
    Outcome   string    `json:"outcome"`
    Details   string    `json:"details"`
    IPAddress string    `json:"ip_address"`
    Timestamp time.Time `json:"timestamp"`
}
```

## Error Handling

### Authentication Errors
- **Invalid Credentials**: Return 401 with generic "authentication failed" message
- **Account Disabled**: Return 401 with account status information
- **Token Expired**: Return 401 with token refresh instructions
- **Invalid Token**: Return 401 with re-authentication requirement

### Authorization Errors
- **Insufficient Permissions**: Return 403 with role requirement information
- **Fleet Access Violation**: Return 403 with fleet boundary explanation
- **Resource Not Found**: Return 404 to prevent information disclosure



### Error Response Format
```go
type ErrorResponse struct {
    Error   string `json:"error"`
    Code    string `json:"code"`
    Message string `json:"message"`
    Details string `json:"details,omitempty"`
}
```

## Testing Strategy

### Unit Testing
- **Authentication Service**: Mock Supabase client for isolated testing
- **Middleware Components**: Test token validation and role enforcement
- **User Management**: Verify fleet boundary enforcement
- **Audit Service**: Validate logging accuracy and query functionality

### Integration Testing
- **Supabase Integration**: Test actual authentication flows with test accounts
- **API Integration**: Verify middleware integration with existing endpoints
- **End-to-End Flows**: Complete user journeys from registration to API access

### Security Testing
- **Token Security**: Validate JWT signature verification and expiration handling
- **Role Enforcement**: Attempt unauthorized access across user types
- **Input Validation**: Test injection attacks and malformed requests
- **Rate Limiting**: Verify brute force protection mechanisms

### Performance Testing
- **Token Validation**: Measure middleware overhead on API requests
- **Concurrent Authentication**: Test system behavior under load
- **Database Performance**: Audit log insertion and query performance

## Security Considerations

### Token Management
- JWT tokens include minimal claims to reduce payload size
- Short access token lifetime (15 minutes) with refresh token rotation
- Secure token storage recommendations for client applications

### Password Security
- Leverage Supabase's built-in password hashing and complexity requirements
- Implement secure password reset flows with time-limited tokens
- Enforce password rotation policies for high-privilege accounts

### Fleet Isolation
- Strict enforcement of fleet boundaries in all user management operations
- Database-level constraints to prevent cross-fleet data access
- Regular audits of fleet assignment integrity

### Audit and Monitoring
- Comprehensive logging of all authentication and authorization events
- Real-time alerting for suspicious authentication patterns
- Regular security audit trail reviews and anomaly detection

## Deployment Considerations

### Environment Configuration
- Secure storage of Supabase service keys and database credentials
- Environment-specific JWT signing keys and token lifetimes

### Database Migration
- User table creation with proper indexing for performance
- Audit log table with appropriate retention policies
- Fleet assignment constraints and foreign key relationships

### Monitoring and Alerting
- Authentication success/failure rate monitoring
- Token validation performance metrics
- Audit log volume and storage utilization tracking