package middleware

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"fleet-dashboard-api/internal/models"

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
	UserID  string `json:"user_id"`
	Role    string `json:"role"`
	FleetID int64  `json:"fleet_id"`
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
			m.writeErrorResponse(w, http.StatusForbidden, "INSUFFICIENT_PERMISSIONS", "Fleet manager role required", "")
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
func GetFleetID(r *http.Request) (int64, error) {
	userContext, ok := r.Context().Value(UserContextKey).(*UserContext)
	if !ok {
		return 0, fmt.Errorf("user context not found in request")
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
	UserID  string `json:"user_id"`
	Role    string `json:"role"`
	FleetID int64  `json:"fleet_id"`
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
	fleetID := int64(0)
	if claims.UserMetadata != nil {
		if fidStr, ok := claims.UserMetadata["fleet_id"].(string); ok {
			if parsed, err := strconv.ParseInt(fidStr, 10, 64); err == nil {
				fleetID = parsed
			}
		}
	}
	if fleetID == 0 && claims.AppMetadata != nil {
		if fidStr, ok := claims.AppMetadata["fleet_id"].(string); ok {
			if parsed, err := strconv.ParseInt(fidStr, 10, 64); err == nil {
				fleetID = parsed
			}
		}
	}

	return &TokenClaims{
		UserID:  claims.UserID,
		Role:    customRole,
		FleetID: fleetID,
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
