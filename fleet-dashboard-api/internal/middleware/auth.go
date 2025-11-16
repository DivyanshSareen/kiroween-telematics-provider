package middleware

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"fleet-dashboard-api/internal/client"
	"fleet-dashboard-api/internal/models"
)

// contextKey is a custom type for context keys to avoid collisions
type contextKey string

const (
	// UserContextKey is the key used to store user context in request context
	UserContextKey contextKey = "user_context"
)

// UserContext represents the authenticated user information
type UserContext struct {
	UserID  string `json:"user_id"`
	Role    string `json:"role"`
	FleetID string `json:"fleet_id"`
}

// AuthMiddleware provides authentication and authorization functionality
type AuthMiddleware struct {
	authClient *client.AuthClient
}

// NewAuthMiddleware creates a new authentication middleware
func NewAuthMiddleware(authServiceURL string) *AuthMiddleware {
	return &AuthMiddleware{
		authClient: client.NewAuthClient(authServiceURL),
	}
}

// ValidateJWT validates JWT tokens and adds user context to requests
func (m *AuthMiddleware) ValidateJWT(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Extract token from Authorization header
		token, err := m.extractTokenFromHeader(r)
		if err != nil {
			m.writeErrorResponse(w, http.StatusUnauthorized, "INVALID_TOKEN", "Authentication required", err.Error())
			return
		}

		// Validate token and extract claims
		claims, err := m.validateToken(token)
		if err != nil {
			m.writeErrorResponse(w, http.StatusUnauthorized, "INVALID_TOKEN", "Invalid or expired token", err.Error())
			return
		}

		// Create user context
		userContext := &UserContext{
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

// RequireFleetManager creates middleware that requires fleet manager role
func (m *AuthMiddleware) RequireFleetManager(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Extract user context from request
		userContext, err := m.ExtractUserContext(r)
		if err != nil {
			m.writeErrorResponse(w, http.StatusUnauthorized, "NO_USER_CONTEXT", "Authentication required", "User context not found in request")
			return
		}

		// Check if user has fleet manager role
		if userContext.Role != "fleet_manager" {
			m.writeErrorResponse(w, http.StatusForbidden, "INSUFFICIENT_PERMISSIONS", "Insufficient permissions", "Fleet manager role required")
			return
		}

		// Continue to next handler
		next.ServeHTTP(w, r)
	})
}

// ExtractUserContext extracts user context from request
func (m *AuthMiddleware) ExtractUserContext(r *http.Request) (*UserContext, error) {
	userContext, ok := r.Context().Value(UserContextKey).(*UserContext)
	if !ok {
		return nil, fmt.Errorf("user context not found in request")
	}
	return userContext, nil
}

// GetFleetID extracts fleet ID from request context
func GetFleetID(r *http.Request) (string, error) {
	userContext, ok := r.Context().Value(UserContextKey).(*UserContext)
	if !ok {
		return "", fmt.Errorf("user context not found in request")
	}
	return userContext.FleetID, nil
}

// extractTokenFromHeader extracts JWT token from Authorization header
func (m *AuthMiddleware) extractTokenFromHeader(r *http.Request) (string, error) {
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

// TokenClaims represents JWT token claims
type TokenClaims struct {
	UserID  string `json:"user_id"`
	Role    string `json:"role"`
	FleetID string `json:"fleet_id"`
}

// validateToken validates JWT token and extracts claims using the auth service
func (m *AuthMiddleware) validateToken(token string) (*TokenClaims, error) {
	if token == "" {
		return nil, fmt.Errorf("empty token")
	}

	// Validate token with the fleet-auth-service
	response, err := m.authClient.ValidateToken(token)
	if err != nil {
		return nil, fmt.Errorf("token validation failed: %w", err)
	}

	if !response.Valid {
		return nil, fmt.Errorf("invalid token: %s", response.Error)
	}

	return &TokenClaims{
		UserID:  response.UserID,
		Role:    response.Role,
		FleetID: response.FleetID,
	}, nil
}

// writeErrorResponse writes a standardized error response
func (m *AuthMiddleware) writeErrorResponse(w http.ResponseWriter, statusCode int, code, message, details string) {
	detailsMap := map[string]string{}
	if details != "" {
		detailsMap["details"] = details
	}
	models.RespondWithError(w, statusCode, code, message, detailsMap)
}

// ChainFleetManagerMiddleware creates a middleware chain for fleet manager endpoints
func (m *AuthMiddleware) ChainFleetManagerMiddleware(next http.Handler) http.Handler {
	return m.ValidateJWT(m.RequireFleetManager(next))
}
