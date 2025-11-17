package service

import (
	"fleet-auth-service/internal/models"
	"net/http"
	"time"
)

// AuthService defines the interface for authentication operations
type AuthService interface {
	RegisterFleetManager(req models.FleetManagerRequest) (*models.User, error)
	RegisterDriver(username, password string, fleetID int64) (*models.User, error)
	Login(credentials models.LoginRequest) (*models.AuthResponse, error)
	ValidateToken(token string) (*models.TokenClaims, error)
	RefreshToken(refreshToken string) (*models.AuthResponse, error)
	ResetPassword(email string) error
}

// UserManagementService defines the interface for user management operations
type UserManagementService interface {
	CreateDriverAccount(fleetManagerID string, driverDetails models.DriverRequest) (*models.User, string, error)
	ListFleetDrivers(fleetManagerID string) ([]models.User, error)
	DeactivateDriver(fleetManagerID, driverID string) error
	ResetDriverPassword(fleetManagerID, driverID string) (string, error)
}

// AuditService defines the interface for audit logging operations
type AuditService interface {
	LogAuthenticationAttempt(userID, outcome, details string)
	LogAuthenticationAttemptWithIP(userID, outcome, details, ipAddress string)
	LogAuthorizationFailure(userID, resource, action string)
	LogAuthorizationFailureWithIP(userID, resource, action, ipAddress string)
	LogAccountManagement(managerID, action, targetUserID string)
	LogAccountManagementWithIP(managerID, action, targetUserID, ipAddress string)
	QueryAuditTrail(filters models.AuditFilters) ([]models.AuditEvent, error)
	QueryUserAuditTrail(userID string, limit int) ([]models.AuditEvent, error)
	QueryRecentAuditEvents(limit int) ([]models.AuditEvent, error)
	QueryFailedAuthenticationAttempts(startTime, endTime time.Time, limit int) ([]models.AuditEvent, error)
	QueryAuthorizationFailures(startTime, endTime time.Time, limit int) ([]models.AuditEvent, error)
	QueryAccountManagementEvents(managerID string, startTime, endTime time.Time, limit int) ([]models.AuditEvent, error)
}

// AuthMiddleware defines the interface for authentication middleware
type AuthMiddleware interface {
	ValidateJWT(next http.Handler) http.Handler
	RequireRole(role models.UserRole) func(http.Handler) http.Handler
	RequireAnyRole(roles ...models.UserRole) func(http.Handler) http.Handler
	ExtractUserContext(r *http.Request) (*models.UserContext, error)
}
