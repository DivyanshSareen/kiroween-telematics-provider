package service

import (
	"fleet-auth-service/internal/models"
	"net/http"
)

// AuthService defines the interface for authentication operations
type AuthService interface {
	RegisterFleetManager(req models.FleetManagerRequest) (*models.User, error)
	RegisterDriver(username, password, fleetID string) (*models.User, error)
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
	LogAuthorizationFailure(userID, resource, action string)
	LogAccountManagement(managerID, action, targetUserID string)
	QueryAuditTrail(filters models.AuditFilters) ([]models.AuditEvent, error)
}

// AuthMiddleware defines the interface for authentication middleware
type AuthMiddleware interface {
	ValidateJWT(next http.Handler) http.Handler
	RequireRole(role models.UserRole) func(http.Handler) http.Handler
	ExtractUserContext(r *http.Request) (*models.UserContext, error)
}
