package middleware

import (
	"context"
	"fleet-auth-service/internal/models"
	"fleet-auth-service/internal/service"
	"fmt"
	"net/http"
	"strings"
)

// contextKey is a custom type for context keys to avoid collisions
type contextKey string

const (
	// UserContextKey is the key used to store user context in request context
	UserContextKey contextKey = "user_context"
)

// authMiddleware implements the AuthMiddleware interface
type authMiddleware struct {
	authService  service.AuthService
	auditService service.AuditService
}

// NewAuthMiddleware creates a new authentication middleware
func NewAuthMiddleware(authService service.AuthService, auditService service.AuditService) service.AuthMiddleware {
	return &authMiddleware{
		authService:  authService,
		auditService: auditService,
	}
}

// ValidateJWT validates JWT tokens and adds user context to requests
func (m *authMiddleware) ValidateJWT(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ipAddress := m.extractIPAddress(r)

		// Extract token from Authorization header
		token, err := m.extractTokenFromHeader(r)
		if err != nil {
			m.auditService.LogAuthorizationFailureWithIP("", r.URL.Path, "JWT validation failed: missing or invalid token", ipAddress)
			m.writeErrorResponse(w, http.StatusUnauthorized, "INVALID_TOKEN", "Authentication required", err.Error())
			return
		}

		// Validate token
		claims, err := m.authService.ValidateToken(token)
		if err != nil {
			m.auditService.LogAuthorizationFailureWithIP("", r.URL.Path, fmt.Sprintf("JWT validation failed: %v", err), ipAddress)
			m.writeErrorResponse(w, http.StatusUnauthorized, "INVALID_TOKEN", "Invalid or expired token", err.Error())
			return
		}

		// Create user context
		userContext := &models.UserContext{
			UserID:  claims.UserID,
			Role:    claims.Role,
			FleetID: claims.FleetID,
		}

		// Add user context to request context
		ctx := context.WithValue(r.Context(), UserContextKey, userContext)
		r = r.WithContext(ctx)

		// Continue to next handler
		next.ServeHTTP(w, r)
	})
}

// RequireRole creates middleware that enforces role-based access control
func (m *authMiddleware) RequireRole(role models.UserRole) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ipAddress := m.extractIPAddress(r)

			fmt.Printf("DEBUG RequireRole: Checking for user context in request\n")
			// Extract user context from request
			userContext, err := m.ExtractUserContext(r)
			if err != nil {
				fmt.Printf("DEBUG RequireRole: Failed to extract user context: %v\n", err)
				m.auditService.LogAuthorizationFailureWithIP("", r.URL.Path, "Role validation failed: no user context", ipAddress)
				m.writeErrorResponse(w, http.StatusUnauthorized, "NO_USER_CONTEXT", "Authentication required", "User context not found in request")
				return
			}
			fmt.Printf("DEBUG RequireRole: Found user context: %+v\n", userContext)

			// Validate that the required role is valid
			if !role.IsValid() {
				m.auditService.LogAuthorizationFailureWithIP(userContext.UserID, r.URL.Path, fmt.Sprintf("Role validation failed: invalid required role %s", role), ipAddress)
				m.writeErrorResponse(w, http.StatusInternalServerError, "INVALID_ROLE_CONFIG", "Internal server error", "Invalid role configuration")
				return
			}

			// Check if user has required role
			if userContext.Role != role {
				fmt.Printf("DEBUG RequireRole: Role mismatch - required: %s, got: %s\n", role, userContext.Role)
				m.auditService.LogAuthorizationFailureWithIP(userContext.UserID, r.URL.Path, fmt.Sprintf("Role validation failed: required %s, got %s", role, userContext.Role), ipAddress)
				m.writeErrorResponse(w, http.StatusForbidden, "INSUFFICIENT_PERMISSIONS", "Insufficient permissions", fmt.Sprintf("Required role: %s", role))
				return
			}

			fmt.Printf("DEBUG RequireRole: Role check passed, calling next handler\n")
			// Continue to next handler
			next.ServeHTTP(w, r)
		})
	}
}

// RequireFleetManager creates middleware that requires fleet manager role
func (m *authMiddleware) RequireFleetManager() func(http.Handler) http.Handler {
	return m.RequireRole(models.RoleFleetManager)
}

// RequireDriver creates middleware that requires driver role
func (m *authMiddleware) RequireDriver() func(http.Handler) http.Handler {
	return m.RequireRole(models.RoleDriver)
}

// RequireAnyRole creates middleware that accepts any of the specified roles
func (m *authMiddleware) RequireAnyRole(roles ...models.UserRole) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ipAddress := m.extractIPAddress(r)

			// Extract user context from request
			userContext, err := m.ExtractUserContext(r)
			if err != nil {
				m.auditService.LogAuthorizationFailureWithIP("", r.URL.Path, "Role validation failed: no user context", ipAddress)
				m.writeErrorResponse(w, http.StatusUnauthorized, "NO_USER_CONTEXT", "Authentication required", "User context not found in request")
				return
			}

			// Check if user has any of the required roles
			hasValidRole := false
			for _, role := range roles {
				if userContext.Role == role {
					hasValidRole = true
					break
				}
			}

			if !hasValidRole {
				roleStrings := make([]string, len(roles))
				for i, role := range roles {
					roleStrings[i] = string(role)
				}
				m.auditService.LogAuthorizationFailureWithIP(userContext.UserID, r.URL.Path, fmt.Sprintf("Role validation failed: required one of %v, got %s", roleStrings, userContext.Role), ipAddress)
				m.writeErrorResponse(w, http.StatusForbidden, "INSUFFICIENT_PERMISSIONS", "Insufficient permissions", fmt.Sprintf("Required one of roles: %v", roleStrings))
				return
			}

			// Continue to next handler
			next.ServeHTTP(w, r)
		})
	}
}

// ExtractUserContext extracts user context from request
func (m *authMiddleware) ExtractUserContext(r *http.Request) (*models.UserContext, error) {
	userContext, ok := r.Context().Value(UserContextKey).(*models.UserContext)
	if !ok {
		return nil, fmt.Errorf("user context not found in request")
	}
	return userContext, nil
}

// GetUserID extracts user ID from request context
func GetUserID(r *http.Request) (string, error) {
	userContext, ok := r.Context().Value(UserContextKey).(*models.UserContext)
	if !ok {
		return "", fmt.Errorf("user context not found in request")
	}
	return userContext.UserID, nil
}

// GetUserRole extracts user role from request context
func GetUserRole(r *http.Request) (models.UserRole, error) {
	userContext, ok := r.Context().Value(UserContextKey).(*models.UserContext)
	if !ok {
		return "", fmt.Errorf("user context not found in request")
	}
	return userContext.Role, nil
}

// GetFleetID extracts fleet ID from request context
func GetFleetID(r *http.Request) (int64, error) {
	userContext, ok := r.Context().Value(UserContextKey).(*models.UserContext)
	if !ok {
		return 0, fmt.Errorf("user context not found in request")
	}
	return userContext.FleetID, nil
}

// IsFleetManager checks if the current user is a fleet manager
func IsFleetManager(r *http.Request) bool {
	role, err := GetUserRole(r)
	if err != nil {
		return false
	}
	return role == models.RoleFleetManager
}

// IsDriver checks if the current user is a driver
func IsDriver(r *http.Request) bool {
	role, err := GetUserRole(r)
	if err != nil {
		return false
	}
	return role == models.RoleDriver
}

// extractTokenFromHeader extracts JWT token from Authorization header
func (m *authMiddleware) extractTokenFromHeader(r *http.Request) (string, error) {
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		return "", fmt.Errorf("authorization header is missing")
	}

	// Check for Bearer token format
	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
		return "", fmt.Errorf("authorization header must be in format 'Bearer <token>'")
	}

	token := strings.TrimSpace(parts[1])
	if token == "" {
		return "", fmt.Errorf("token is empty")
	}

	return token, nil
}

// extractIPAddress extracts the client IP address from the request
func (m *authMiddleware) extractIPAddress(r *http.Request) string {
	// Check X-Forwarded-For header first (for proxies/load balancers)
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		// X-Forwarded-For can contain multiple IPs, take the first one
		ips := strings.Split(xff, ",")
		if len(ips) > 0 {
			return strings.TrimSpace(ips[0])
		}
	}

	// Check X-Real-IP header (common with nginx)
	if xri := r.Header.Get("X-Real-IP"); xri != "" {
		return strings.TrimSpace(xri)
	}

	// Fall back to RemoteAddr
	if r.RemoteAddr != "" {
		// RemoteAddr includes port, extract just the IP
		if idx := strings.LastIndex(r.RemoteAddr, ":"); idx != -1 {
			return r.RemoteAddr[:idx]
		}
		return r.RemoteAddr
	}

	return "unknown"
}

// writeErrorResponse writes a standardized error response
func (m *authMiddleware) writeErrorResponse(w http.ResponseWriter, statusCode int, code, message, details string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	errorResponse := models.ErrorResponse{
		Error:   http.StatusText(statusCode),
		Code:    code,
		Message: message,
		Details: details,
	}

	// Write JSON response (simplified for now)
	response := fmt.Sprintf(`{"error":"%s","code":"%s","message":"%s","details":"%s"}`,
		errorResponse.Error, errorResponse.Code, errorResponse.Message, errorResponse.Details)

	w.Write([]byte(response))
}

// ChainMiddleware creates a middleware chain for protected endpoints
func ChainMiddleware(authMiddleware service.AuthMiddleware, role models.UserRole) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return authMiddleware.ValidateJWT(authMiddleware.RequireRole(role)(next))
	}
}

// ChainFleetManagerMiddleware creates a middleware chain for fleet manager endpoints
func ChainFleetManagerMiddleware(authMiddleware service.AuthMiddleware) func(http.Handler) http.Handler {
	return ChainMiddleware(authMiddleware, models.RoleFleetManager)
}

// ChainDriverMiddleware creates a middleware chain for driver endpoints
func ChainDriverMiddleware(authMiddleware service.AuthMiddleware) func(http.Handler) http.Handler {
	return ChainMiddleware(authMiddleware, models.RoleDriver)
}
