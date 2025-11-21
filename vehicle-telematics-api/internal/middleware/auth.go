package middleware

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"vehicle-telematics-api/internal/models"

	"github.com/golang-jwt/jwt/v5"
)

// contextKey is a custom type for context keys to avoid collisions
type contextKey string

const (
	// UserContextKey is the key used to store user context in request context
	UserContextKey contextKey = "user_context"
)

// UserContext represents the authenticated user information
type UserContext struct {
	UserID    string `json:"user_id"`
	Role      string `json:"role"`
	FleetID   string `json:"fleet_id"`
	VehicleID string `json:"vehicle_id"`
}

// AuthMiddleware provides authentication and authorization functionality
type AuthMiddleware struct {
	jwtSecret []byte
}

// NewAuthMiddleware creates a new authentication middleware
func NewAuthMiddleware(jwtSecret string) *AuthMiddleware {
	return &AuthMiddleware{
		jwtSecret: []byte(jwtSecret),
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
			UserID:    claims.UserID,
			Role:      claims.Role,
			FleetID:   claims.FleetID,
			VehicleID: claims.VehicleID,
		}

		// Add user context to request context
		ctx := context.WithValue(r.Context(), UserContextKey, userContext)
		r = r.WithContext(ctx)

		// Continue to next handler
		next.ServeHTTP(w, r)
	})
}

// RequireDriver creates middleware that requires driver role
func (m *AuthMiddleware) RequireDriver(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Extract user context from request
		userContext, err := m.ExtractUserContext(r)
		if err != nil {
			m.writeErrorResponse(w, http.StatusUnauthorized, "NO_USER_CONTEXT", "Authentication required", "User context not found in request")
			return
		}

		// Check if user has driver role
		if userContext.Role != "driver" {
			m.writeErrorResponse(w, http.StatusForbidden, "INSUFFICIENT_PERMISSIONS", "Insufficient permissions", "Driver role required")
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

// GetDriverID extracts driver ID from request context
func GetDriverID(r *http.Request) (string, error) {
	userContext, ok := r.Context().Value(UserContextKey).(*UserContext)
	if !ok {
		return "", fmt.Errorf("user context not found in request")
	}
	return userContext.UserID, nil
}

// GetFleetID extracts fleet ID from request context
func GetFleetID(r *http.Request) (string, error) {
	userContext, ok := r.Context().Value(UserContextKey).(*UserContext)
	if !ok {
		return "", fmt.Errorf("user context not found in request")
	}
	return userContext.FleetID, nil
}

// GetVehicleID extracts vehicle ID from request context
func GetVehicleID(r *http.Request) (string, error) {
	userContext, ok := r.Context().Value(UserContextKey).(*UserContext)
	if !ok {
		return "", fmt.Errorf("user context not found in request")
	}
	return userContext.VehicleID, nil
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

// SupabaseClaims represents Supabase JWT token claims
type SupabaseClaims struct {
	jwt.RegisteredClaims
	Role         string                 `json:"role"`
	UserID       string                 `json:"sub"`
	AppMetadata  map[string]interface{} `json:"app_metadata,omitempty"`
	UserMetadata map[string]interface{} `json:"user_metadata,omitempty"`
}

// TokenClaims represents JWT token claims
type TokenClaims struct {
	UserID    string `json:"user_id"`
	Role      string `json:"role"`
	FleetID   string `json:"fleet_id"`
	VehicleID string `json:"vehicle_id"`
}

// validateToken validates JWT token locally and extracts claims
func (m *AuthMiddleware) validateToken(tokenString string) (*TokenClaims, error) {
	if tokenString == "" {
		return nil, fmt.Errorf("empty token")
	}

	// Parse and validate the token
	token, err := jwt.ParseWithClaims(tokenString, &SupabaseClaims{}, func(token *jwt.Token) (interface{}, error) {
		// Verify signing method
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return m.jwtSecret, nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to parse token: %w", err)
	}

	if !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}

	// Extract claims
	claims, ok := token.Claims.(*SupabaseClaims)
	if !ok {
		return nil, fmt.Errorf("failed to extract claims")
	}

	// Extract custom role from user_metadata (not the Supabase role)
	customRole := ""
	if claims.UserMetadata != nil {
		if role, ok := claims.UserMetadata["role"].(string); ok {
			customRole = role
		}
	}

	// Extract fleet_id from user_metadata or app_metadata as string
	fleetID := ""
	if claims.UserMetadata != nil {
		if fidStr, ok := claims.UserMetadata["fleet_id"].(string); ok {
			fleetID = fidStr
		}
	}
	if fleetID == "" && claims.AppMetadata != nil {
		if fidStr, ok := claims.AppMetadata["fleet_id"].(string); ok {
			fleetID = fidStr
		}
	}

	// Extract vehicle_id from user_metadata as string (to avoid int conversion issues)
	vehicleID := ""
	if claims.UserMetadata != nil {
		if vidStr, ok := claims.UserMetadata["vehicle_id"].(string); ok {
			vehicleID = vidStr
		}
	}

	return &TokenClaims{
		UserID:    claims.UserID,
		Role:      customRole,
		FleetID:   fleetID,
		VehicleID: vehicleID,
	}, nil
}

// writeErrorResponse writes a standardized error response
func (m *AuthMiddleware) writeErrorResponse(w http.ResponseWriter, statusCode int, errorType, message, details string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	response := models.ErrorResponse{
		Error:   errorType,
		Message: message,
		Details: map[string]string{},
	}

	if details != "" {
		response.Details["details"] = details
	}

	json.NewEncoder(w).Encode(response)
}

// ChainDriverMiddleware creates a middleware chain for driver endpoints
func (m *AuthMiddleware) ChainDriverMiddleware(next http.Handler) http.Handler {
	return m.ValidateJWT(m.RequireDriver(next))
}
