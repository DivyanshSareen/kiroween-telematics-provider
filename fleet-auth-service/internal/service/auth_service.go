package service

import (
	"crypto/rand"
	"fleet-auth-service/internal/client"
	"fleet-auth-service/internal/config"
	"fleet-auth-service/internal/models"
	"fleet-auth-service/internal/util"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/supabase-community/auth-go/types"
)

// authService implements the AuthService interface
type authService struct {
	supabaseClient *client.SupabaseClient
	config         *config.Config
	auditService   AuditService
}

// NewAuthService creates a new authentication service
func NewAuthService(supabaseClient *client.SupabaseClient, config *config.Config, auditService AuditService) AuthService {
	return &authService{
		supabaseClient: supabaseClient,
		config:         config,
		auditService:   auditService,
	}
}

// RegisterFleetManager registers a new fleet manager
func (s *authService) RegisterFleetManager(req models.FleetManagerRequest) (*models.User, error) {
	// Validate password complexity
	if err := s.validatePasswordComplexity(req.Password); err != nil {
		return nil, fmt.Errorf("password validation failed: %w", err)
	}

	// Create user in Supabase Auth FIRST to check if user already exists
	authResp, err := s.supabaseClient.Auth().WithToken(s.config.SupabaseServiceKey).Signup(types.SignupRequest{
		Email:    req.Email,
		Password: req.Password,
		Data: map[string]interface{}{
			"role":      string(models.RoleFleetManager),
			"full_name": req.FullName,
		},
	})
	if err != nil {
		s.auditService.LogAuthenticationAttempt("", models.OutcomeFailure, fmt.Sprintf("Fleet manager registration failed: %v", err))
		return nil, fmt.Errorf("failed to create user in Supabase: %w", err)
	}

	userID := authResp.User.ID.String()
	userUUID := authResp.User.ID

	// Create the fleet WITHOUT owner_id first (we'll update it later)
	fleetID, err := s.createFleet(req.FleetName, "")
	if err != nil {
		// ROLLBACK: Delete the auth user we just created
		s.rollbackAuthUser(userUUID)
		s.auditService.LogAuthenticationAttempt(userID, models.OutcomeFailure, fmt.Sprintf("Failed to create fleet: %v", err))
		return nil, fmt.Errorf("failed to create fleet: %w", err)
	}

	// Update user metadata in Supabase Auth with fleet_id
	_, err = s.supabaseClient.Auth().WithToken(s.config.SupabaseServiceKey).AdminUpdateUser(types.AdminUpdateUserRequest{
		UserID: userUUID,
		UserMetadata: map[string]interface{}{
			"fleet_id": fleetID,
		},
	})
	if err != nil {
		// ROLLBACK: Delete fleet and auth user
		s.rollbackFleet(fleetID)
		s.rollbackAuthUser(userUUID)
		s.auditService.LogAuthenticationAttempt(userID, models.OutcomeFailure, fmt.Sprintf("Failed to update user metadata: %v", err))
		return nil, fmt.Errorf("failed to update user metadata: %w", err)
	}

	// Create user record in our database
	user := &models.User{
		ID:        userID,
		Email:     req.Email,
		Role:      models.RoleFleetManager,
		FleetID:   fleetID,
		FullName:  req.FullName,
		IsActive:  true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// Insert user into database using Supabase PostgREST
	userInsert := map[string]interface{}{
		"id":         user.ID,
		"email":      user.Email,
		"role":       string(user.Role),
		"fleet_id":   user.FleetID,
		"full_name":  user.FullName,
		"is_active":  user.IsActive,
		"created_at": user.CreatedAt,
		"updated_at": user.UpdatedAt,
	}

	_, _, err = s.supabaseClient.Client().From("users").Insert(userInsert, false, "", "", "").Execute()
	if err != nil {
		// ROLLBACK: Delete fleet and auth user
		s.rollbackFleet(fleetID)
		s.rollbackAuthUser(userUUID)
		s.auditService.LogAuthenticationAttempt(user.ID, models.OutcomeFailure, fmt.Sprintf("Failed to insert user into database: %v", err))
		return nil, fmt.Errorf("failed to insert user into database: %w", err)
	}

	// Now update the fleet with the owner_id (after user exists in database)
	err = s.updateFleetOwner(fleetID, userID)
	if err != nil {
		// Log warning but don't fail - the fleet and user are already created
		s.auditService.LogAuthenticationAttempt(userID, models.OutcomeFailure, fmt.Sprintf("Warning: Failed to set fleet owner: %v", err))
	}

	// Log successful registration
	s.auditService.LogAuthenticationAttempt(user.ID, models.OutcomeSuccess, "Fleet manager registered successfully")

	return user, nil
}

// rollbackAuthUser deletes a user from Supabase Auth (used for rollback)
func (s *authService) rollbackAuthUser(userID uuid.UUID) {
	err := s.supabaseClient.Auth().WithToken(s.config.SupabaseServiceKey).AdminDeleteUser(types.AdminDeleteUserRequest{
		UserID: userID,
	})
	if err != nil {
		// Log the error but don't fail - this is best effort cleanup
		fmt.Printf("Warning: Failed to rollback auth user %s: %v\n", userID, err)
	}
}

// rollbackFleet deletes a fleet from the database (used for rollback)
func (s *authService) rollbackFleet(fleetID int64) {
	_, _, err := s.supabaseClient.Client().From("fleets").
		Delete("", "").
		Eq("id", fmt.Sprintf("%d", fleetID)).
		Execute()
	if err != nil {
		// Log the error but don't fail - this is best effort cleanup
		fmt.Printf("Warning: Failed to rollback fleet %d: %v\n", fleetID, err)
	}
}

// updateFleetOwner updates the owner_id of a fleet
func (s *authService) updateFleetOwner(fleetID int64, ownerID string) error {
	updateData := map[string]interface{}{
		"owner_id": ownerID,
	}

	_, _, err := s.supabaseClient.Client().From("fleets").
		Update(updateData, "", "").
		Eq("id", fmt.Sprintf("%d", fleetID)).
		Execute()

	return err
}

// createFleet creates a new fleet and returns its ID
func (s *authService) createFleet(fleetName, ownerID string) (int64, error) {
	// Generate a random fleet ID
	fleetID, err := util.GenerateRandomID()
	if err != nil {
		return 0, fmt.Errorf("failed to generate fleet ID: %w", err)
	}

	// Insert fleet into database using Supabase PostgREST
	fleetInsert := map[string]interface{}{
		"id":         fleetID,
		"name":       fleetName,
		"created_at": time.Now(),
	}

	// Add owner_id if the column exists (will be added in migration)
	// For now, we'll try to insert it and ignore if it fails
	if ownerID != "" {
		fleetInsert["owner_id"] = ownerID
	}

	_, _, err = s.supabaseClient.Client().From("fleets").Insert(fleetInsert, false, "", "", "").Execute()
	if err != nil {
		return 0, fmt.Errorf("failed to create fleet: %w", err)
	}

	return fleetID, nil
}

// RegisterDriver registers a new driver
func (s *authService) RegisterDriver(username, password string, fleetID int64) (*models.User, error) {
	// Validate password complexity
	if err := s.validatePasswordComplexity(password); err != nil {
		return nil, fmt.Errorf("password validation failed: %w", err)
	}

	// Generate a unique email for the driver (since Supabase requires email)
	driverEmail := fmt.Sprintf("%s@driver.fleet.local", username)

	// Create user in Supabase Auth
	authResp, err := s.supabaseClient.Auth().WithToken(s.config.SupabaseServiceKey).Signup(types.SignupRequest{
		Email:    driverEmail,
		Password: password,
		Data: map[string]interface{}{
			"role":     string(models.RoleDriver),
			"fleet_id": fleetID,
			"username": username,
		},
	})
	if err != nil {
		s.auditService.LogAuthenticationAttempt("", models.OutcomeFailure, fmt.Sprintf("Driver registration failed: %v", err))
		return nil, fmt.Errorf("failed to create user in Supabase: %w", err)
	}

	// Create user record in our database
	user := &models.User{
		ID:        authResp.User.ID.String(),
		Username:  username,
		Email:     driverEmail,
		Role:      models.RoleDriver,
		FleetID:   fleetID,
		IsActive:  true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// Insert user into database using Supabase PostgREST
	userInsert := map[string]interface{}{
		"id":         user.ID,
		"username":   user.Username,
		"email":      user.Email,
		"role":       string(user.Role),
		"fleet_id":   user.FleetID,
		"is_active":  user.IsActive,
		"created_at": user.CreatedAt,
		"updated_at": user.UpdatedAt,
	}

	_, _, err = s.supabaseClient.Client().From("users").Insert(userInsert, false, "", "", "").Execute()
	if err != nil {
		// ROLLBACK: Delete the auth user since database insert failed
		s.rollbackAuthUser(authResp.User.ID)
		s.auditService.LogAuthenticationAttempt(user.ID, models.OutcomeFailure, fmt.Sprintf("Failed to insert driver into database: %v", err))
		return nil, fmt.Errorf("failed to insert driver into database: %w", err)
	}

	// Log successful registration
	s.auditService.LogAuthenticationAttempt(user.ID, models.OutcomeSuccess, "Driver registered successfully")

	return user, nil
}

// Login authenticates a user and returns tokens
func (s *authService) Login(credentials models.LoginRequest) (*models.AuthResponse, error) {
	var email string
	var userID string

	// Determine login method (email or username)
	if credentials.Email != "" {
		email = credentials.Email
	} else if credentials.Username != "" {
		// For drivers, convert username to email format
		email = fmt.Sprintf("%s@driver.fleet.local", credentials.Username)
	} else {
		s.auditService.LogAuthenticationAttempt("", models.OutcomeFailure, "Login failed: no email or username provided")
		return nil, fmt.Errorf("email or username is required")
	}

	// Authenticate with Supabase
	authResp, err := s.supabaseClient.Auth().SignInWithEmailPassword(email, credentials.Password)
	if err != nil {
		s.auditService.LogAuthenticationAttempt("", models.OutcomeFailure, fmt.Sprintf("Login failed for %s: %v", email, err))
		return nil, fmt.Errorf("authentication failed: %w", err)
	}

	userID = authResp.User.ID.String()

	// Extract user metadata
	role := models.UserRole(authResp.User.UserMetadata["role"].(string))
	fleetIDFloat := authResp.User.UserMetadata["fleet_id"].(float64)
	fleetID := int64(fleetIDFloat)

	// Create our user object
	user := &models.User{
		ID:       userID,
		Role:     role,
		FleetID:  fleetID,
		IsActive: true,
	}

	if role == models.RoleFleetManager {
		user.Email = email
		if fullName, ok := authResp.User.UserMetadata["full_name"].(string); ok {
			user.FullName = fullName
		}
	} else {
		user.Email = email // Keep the generated email for drivers
		if username, ok := authResp.User.UserMetadata["username"].(string); ok {
			user.Username = username
		}
	}

	// Log successful login
	s.auditService.LogAuthenticationAttempt(userID, models.OutcomeSuccess, "User logged in successfully")

	// Return Supabase tokens directly from the Session
	return &models.AuthResponse{
		AccessToken:  authResp.Session.AccessToken,
		RefreshToken: authResp.Session.RefreshToken,
		ExpiresIn:    authResp.Session.ExpiresIn,
		User:         *user,
	}, nil
}

// ValidateToken validates a Supabase JWT token and returns claims
func (s *authService) ValidateToken(tokenString string) (*models.TokenClaims, error) {
	// Parse the Supabase JWT token
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		// Validate signing method
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(s.config.JWTSecret), nil
	})

	if err != nil {
		fmt.Printf("DEBUG: Failed to parse token: %v\n", err)
		return nil, fmt.Errorf("failed to parse token: %w", err)
	}

	if !token.Valid {
		fmt.Printf("DEBUG: Token is not valid\n")
		return nil, fmt.Errorf("invalid token")
	}

	// Extract claims from Supabase JWT
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		fmt.Printf("DEBUG: Invalid token claims type\n")
		return nil, fmt.Errorf("invalid token claims")
	}

	// Extract user_id (Supabase uses 'sub' claim)
	userID, ok := claims["sub"].(string)
	if !ok {
		fmt.Printf("DEBUG: Missing user ID in token, claims: %+v\n", claims)
		return nil, fmt.Errorf("missing user ID in token")
	}

	// Extract user metadata from Supabase token
	userMetadata, ok := claims["user_metadata"].(map[string]interface{})
	if !ok {
		fmt.Printf("DEBUG: Missing user metadata in token, claims: %+v\n", claims)
		return nil, fmt.Errorf("missing user metadata in token")
	}

	// Extract role
	roleStr, ok := userMetadata["role"].(string)
	if !ok {
		fmt.Printf("DEBUG: Missing role in user_metadata: %+v\n", userMetadata)
		return nil, fmt.Errorf("missing role in token")
	}

	// Extract fleet_id
	fleetIDFloat, ok := userMetadata["fleet_id"].(float64)
	if !ok {
		fmt.Printf("DEBUG: Missing fleet_id in user_metadata: %+v\n", userMetadata)
		return nil, fmt.Errorf("missing fleet_id in token")
	}

	fmt.Printf("DEBUG: Token validated successfully - UserID: %s, Role: %s, FleetID: %d\n", userID, roleStr, int64(fleetIDFloat))

	// Create our TokenClaims structure
	tokenClaims := &models.TokenClaims{
		UserID:  userID,
		Role:    models.UserRole(roleStr),
		FleetID: int64(fleetIDFloat),
	}

	return tokenClaims, nil
}

// RefreshToken generates new tokens using a Supabase refresh token
func (s *authService) RefreshToken(refreshToken string) (*models.AuthResponse, error) {
	// Use Supabase's refresh token endpoint
	authResp, err := s.supabaseClient.Auth().RefreshToken(refreshToken)
	if err != nil {
		return nil, fmt.Errorf("failed to refresh token: %w", err)
	}

	userID := authResp.User.ID.String()

	// Extract user metadata
	role := models.UserRole(authResp.User.UserMetadata["role"].(string))
	fleetIDFloat := authResp.User.UserMetadata["fleet_id"].(float64)
	fleetID := int64(fleetIDFloat)

	// Create user object for response
	user := &models.User{
		ID:       userID,
		Role:     role,
		FleetID:  fleetID,
		IsActive: true,
	}

	if role == models.RoleFleetManager {
		user.Email = authResp.User.Email
		if fullName, ok := authResp.User.UserMetadata["full_name"].(string); ok {
			user.FullName = fullName
		}
	} else {
		user.Email = authResp.User.Email
		if username, ok := authResp.User.UserMetadata["username"].(string); ok {
			user.Username = username
		}
	}

	return &models.AuthResponse{
		AccessToken:  authResp.Session.AccessToken,
		RefreshToken: authResp.Session.RefreshToken,
		ExpiresIn:    authResp.Session.ExpiresIn,
		User:         *user,
	}, nil
}

// ResetPassword initiates a password reset process
func (s *authService) ResetPassword(email string) error {
	// Use Supabase's password reset functionality
	err := s.supabaseClient.Auth().Recover(types.RecoverRequest{
		Email: email,
	})
	if err != nil {
		s.auditService.LogAuthenticationAttempt("", models.OutcomeFailure, fmt.Sprintf("Password reset failed for %s: %v", email, err))
		return fmt.Errorf("failed to send password reset email: %w", err)
	}

	// Log password reset request
	s.auditService.LogAuthenticationAttempt("", models.OutcomeSuccess, fmt.Sprintf("Password reset requested for %s", email))

	return nil
}

// generateAccessToken creates a JWT access token with user claims
func (s *authService) generateAccessToken(userID string, role models.UserRole, fleetID int64) (string, error) {
	claims := &models.TokenClaims{
		UserID:  userID,
		Role:    role,
		FleetID: fleetID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(s.config.AccessTokenExpiry)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    "fleet-auth-service",
			Subject:   userID,
			ID:        uuid.New().String(),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.config.JWTSecret))
}

// generateRefreshToken creates a JWT refresh token
func (s *authService) generateRefreshToken(userID string, role models.UserRole, fleetID int64) (string, error) {
	claims := jwt.MapClaims{
		"user_id":  userID,
		"role":     string(role),
		"fleet_id": fleetID,
		"type":     "refresh",
		"exp":      time.Now().Add(s.config.RefreshTokenExpiry).Unix(),
		"iat":      time.Now().Unix(),
		"jti":      uuid.New().String(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.config.JWTSecret))
}

// validatePasswordComplexity validates password meets complexity requirements
func (s *authService) validatePasswordComplexity(password string) error {
	if len(password) < 8 {
		return fmt.Errorf("password must be at least 8 characters long")
	}

	// Check for at least one uppercase letter
	if matched, _ := regexp.MatchString(`[A-Z]`, password); !matched {
		return fmt.Errorf("password must contain at least one uppercase letter")
	}

	// Check for at least one lowercase letter
	if matched, _ := regexp.MatchString(`[a-z]`, password); !matched {
		return fmt.Errorf("password must contain at least one lowercase letter")
	}

	// Check for at least one digit
	if matched, _ := regexp.MatchString(`[0-9]`, password); !matched {
		return fmt.Errorf("password must contain at least one digit")
	}

	// Check for at least one special character
	if matched, _ := regexp.MatchString(`[!@#$%^&*()_+\-=\[\]{};':"\\|,.<>\/?]`, password); !matched {
		return fmt.Errorf("password must contain at least one special character")
	}

	return nil
}

// generateRandomPassword generates a random password for temporary use
func (s *authService) generateRandomPassword(length int) (string, error) {
	if length < 8 {
		length = 12 // Default to 12 characters
	}

	// Character sets
	lowercase := "abcdefghijklmnopqrstuvwxyz"
	uppercase := "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	digits := "0123456789"
	special := "!@#$%^&*"

	// Ensure at least one character from each set
	var password strings.Builder

	// Add one from each required set
	if err := s.addRandomChar(&password, uppercase); err != nil {
		return "", err
	}
	if err := s.addRandomChar(&password, lowercase); err != nil {
		return "", err
	}
	if err := s.addRandomChar(&password, digits); err != nil {
		return "", err
	}
	if err := s.addRandomChar(&password, special); err != nil {
		return "", err
	}

	// Fill the rest with random characters from all sets
	allChars := lowercase + uppercase + digits + special
	for i := 4; i < length; i++ {
		if err := s.addRandomChar(&password, allChars); err != nil {
			return "", err
		}
	}

	return password.String(), nil
}

// addRandomChar adds a random character from the given set to the builder
func (s *authService) addRandomChar(builder *strings.Builder, charset string) error {
	randomBytes := make([]byte, 1)
	if _, err := rand.Read(randomBytes); err != nil {
		return err
	}

	index := int(randomBytes[0]) % len(charset)
	builder.WriteByte(charset[index])
	return nil
}
