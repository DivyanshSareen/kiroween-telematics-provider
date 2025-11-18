package service

import (
	"crypto/rand"
	"encoding/json"
	"fleet-auth-service/internal/client"
	"fleet-auth-service/internal/config"
	"fleet-auth-service/internal/models"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/supabase-community/auth-go/types"
)

// userManagementService implements the UserManagementService interface
type userManagementService struct {
	supabaseClient *client.SupabaseClient
	config         *config.Config
	auditService   AuditService
}

// NewUserManagementService creates a new user management service
func NewUserManagementService(supabaseClient *client.SupabaseClient, config *config.Config, auditService AuditService) UserManagementService {
	return &userManagementService{
		supabaseClient: supabaseClient,
		config:         config,
		auditService:   auditService,
	}
}

// CreateDriverAccount creates a new driver account with fleet association
func (s *userManagementService) CreateDriverAccount(fleetManagerID string, driverDetails models.DriverRequest) (*models.User, string, error) {
	// First, verify that the fleet manager exists and get their fleet ID
	fleetManagerUser, err := s.getFleetManagerByID(fleetManagerID)
	if err != nil {
		s.auditService.LogAccountManagement(fleetManagerID, models.ActionCreateDriver, fmt.Sprintf("Failed to verify fleet manager: %v", err))
		return nil, "", fmt.Errorf("failed to verify fleet manager: %w", err)
	}

	// Ensure the requester is actually a fleet manager
	if fleetManagerUser.Role != models.RoleFleetManager {
		s.auditService.LogAuthorizationFailure(fleetManagerID, "driver_account", models.ActionCreateDriver)
		return nil, "", fmt.Errorf("only fleet managers can create driver accounts")
	}

	// Generate a temporary password for the driver
	tempPassword, err := s.generateRandomPassword(12)
	if err != nil {
		s.auditService.LogAccountManagement(fleetManagerID, models.ActionCreateDriver, fmt.Sprintf("Failed to generate temporary password: %v", err))
		return nil, "", fmt.Errorf("failed to generate temporary password: %w", err)
	}

	// Generate a unique email for the driver (since Supabase requires email)
	driverEmail := fmt.Sprintf("%s@driver.fleet.local", driverDetails.Username)

	// Create user in Supabase Auth
	authResp, err := s.supabaseClient.Auth().WithToken(s.config.SupabaseServiceKey).Signup(types.SignupRequest{
		Email:    driverEmail,
		Password: tempPassword,
		Data: map[string]interface{}{
			"role":         string(models.RoleDriver),
			"fleet_id":     fleetManagerUser.FleetID,
			"username":     driverDetails.Username,
			"full_name":    driverDetails.FullName,
			"phone_number": driverDetails.PhoneNumber,
			"vehicle_id":   driverDetails.VehicleID,
			"created_by":   fleetManagerID,
		},
	})
	if err != nil {
		s.auditService.LogAccountManagement(fleetManagerID, models.ActionCreateDriver, fmt.Sprintf("Failed to create driver in Supabase: %v", err))
		return nil, "", fmt.Errorf("failed to create driver in Supabase: %w", err)
	}

	// Create user record
	user := &models.User{
		ID:          authResp.User.ID.String(),
		Username:    driverDetails.Username,
		Email:       driverEmail,
		Role:        models.RoleDriver,
		FleetID:     fleetManagerUser.FleetID,
		FullName:    driverDetails.FullName,
		PhoneNumber: driverDetails.PhoneNumber,
		VehicleID:   driverDetails.VehicleID,
		IsActive:    true,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	// Insert user into database using Supabase PostgREST
	userInsert := map[string]interface{}{
		"id":           user.ID,
		"username":     user.Username,
		"email":        user.Email,
		"role":         string(user.Role),
		"fleet_id":     user.FleetID,
		"full_name":    user.FullName,
		"phone_number": user.PhoneNumber,
		"vehicle_id":   user.VehicleID,
		"is_active":    user.IsActive,
		"created_at":   user.CreatedAt,
		"updated_at":   user.UpdatedAt,
	}

	_, _, err = s.supabaseClient.Client().From("users").Insert(userInsert, false, "", "", "").Execute()
	if err != nil {
		// ROLLBACK: Delete the auth user since database insert failed
		s.rollbackAuthUser(authResp.User.ID)
		s.auditService.LogAccountManagement(fleetManagerID, models.ActionCreateDriver, fmt.Sprintf("Failed to insert driver into database: %v", err))
		return nil, "", fmt.Errorf("failed to insert driver into database: %w", err)
	}

	// Log successful driver creation
	s.auditService.LogAccountManagement(fleetManagerID, models.ActionCreateDriver, fmt.Sprintf("Driver account created successfully for %s in fleet %d", driverDetails.Username, fleetManagerUser.FleetID))

	return user, tempPassword, nil
}

// Helper methods

// rollbackAuthUser deletes a user from Supabase Auth (used for rollback)
func (s *userManagementService) rollbackAuthUser(userID uuid.UUID) {
	err := s.supabaseClient.Auth().WithToken(s.config.SupabaseServiceKey).AdminDeleteUser(types.AdminDeleteUserRequest{
		UserID: userID,
	})
	if err != nil {
		// Log the error but don't fail - this is best effort cleanup
		fmt.Printf("Warning: Failed to rollback auth user %s: %v\n", userID, err)
	}
}

// getFleetManagerByID retrieves a fleet manager by ID from Supabase
func (s *userManagementService) getFleetManagerByID(fleetManagerID string) (*models.User, error) {
	// Query the users table for the fleet manager
	data, _, err := s.supabaseClient.Client().From("users").
		Select("id, email, username, role, fleet_id, full_name, phone_number, vehicle_id, is_active", "", false).
		Eq("id", fleetManagerID).
		Single().
		Execute()

	if err != nil {
		return nil, fmt.Errorf("failed to retrieve fleet manager: %w", err)
	}

	// Parse the response (Single() returns an object, not an array)
	var user models.User
	if err := json.Unmarshal(data, &user); err != nil {
		return nil, fmt.Errorf("failed to parse fleet manager data: %w", err)
	}

	// Verify the user is a fleet manager
	if user.Role != models.RoleFleetManager {
		return nil, fmt.Errorf("user is not a fleet manager")
	}

	return &user, nil
}

// generateRandomPassword generates a random password for temporary use
func (s *userManagementService) generateRandomPassword(length int) (string, error) {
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
func (s *userManagementService) addRandomChar(builder *strings.Builder, charset string) error {
	randomBytes := make([]byte, 1)
	if _, err := rand.Read(randomBytes); err != nil {
		return err
	}

	index := int(randomBytes[0]) % len(charset)
	builder.WriteByte(charset[index])
	return nil
}
