package models

import (
	"github.com/golang-jwt/jwt/v5"
)

// LoginRequest represents a login request
type LoginRequest struct {
	Email    string `json:"email,omitempty"`
	Username string `json:"username,omitempty"`
	Password string `json:"password" validate:"required"`
}

// AuthResponse represents the response after successful authentication
type AuthResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
	User         User   `json:"user"`
}

// TokenClaims represents the JWT token claims
type TokenClaims struct {
	UserID  string   `json:"user_id"`
	Role    UserRole `json:"role"`
	FleetID int64    `json:"fleet_id"`
	jwt.RegisteredClaims
}

// DriverRequest represents a request to create a driver account
type DriverRequest struct {
	Username    string `json:"username" validate:"required"`
	FullName    string `json:"full_name" validate:"required"`
	PhoneNumber string `json:"phone_number,omitempty"`
	VehicleID   *int64 `json:"vehicle_id,omitempty"`
}

// FleetManagerRequest represents a request to create a fleet manager account
type FleetManagerRequest struct {
	Email     string `json:"email" validate:"required,email"`
	Password  string `json:"password" validate:"required,min=8"`
	FleetName string `json:"fleet_name" validate:"required"`
	FullName  string `json:"full_name" validate:"required"`
}

// UserContext represents the user context extracted from JWT token
type UserContext struct {
	UserID  string   `json:"user_id"`
	Role    UserRole `json:"role"`
	FleetID int64    `json:"fleet_id"`
}

// DriverRegistrationResponse represents the response after successful driver registration
type DriverRegistrationResponse struct {
	User    *User    `json:"user"`
	Vehicle *Vehicle `json:"vehicle"`
}
