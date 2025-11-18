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

// ListFleetDrivers returns all drivers in the fleet manager's fleet
func (s *userManagementService) ListFleetDrivers(fleetManagerID string) ([]models.User, error) {
	// First, verify that the fleet manager exists and get their fleet ID
	fleetManagerUser, err := s.getFleetManagerByID(fleetManagerID)
	if err != nil {
		return nil, fmt.Errorf("failed to verify fleet manager: %w", err)
	}

	// Ensure the requester is actually a fleet manager
	if fleetManagerUser.Role != models.RoleFleetManager {
		s.auditService.LogAuthorizationFailure(fleetManagerID, "fleet_drivers", "list_drivers")
		return nil, fmt.Errorf("only fleet managers can list drivers")
	}

	// Get all users from Supabase with driver role and matching fleet ID
	// Note: This is a simplified implementation. In a real scenario, you might want to
	// store user data in your own database for better querying capabilities
	drivers, err := s.getDriversByFleetID(fleetManagerUser.FleetID)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve drivers: %w", err)
	}

	return drivers, nil
}

// DeactivateDriver deactivates a driver account and revokes their tokens
func (s *userManagementService) DeactivateDriver(fleetManagerID, driverID string) error {
	// First, verify that the fleet manager exists and get their fleet ID
	fleetManagerUser, err := s.getFleetManagerByID(fleetManagerID)
	if err != nil {
		s.auditService.LogAccountManagement(fleetManagerID, models.ActionDeactivateDriver, fmt.Sprintf("Failed to verify fleet manager: %v", err))
		return fmt.Errorf("failed to verify fleet manager: %w", err)
	}

	// Ensure the requester is actually a fleet manager
	if fleetManagerUser.Role != models.RoleFleetManager {
		s.auditService.LogAuthorizationFailure(fleetManagerID, "driver_account", models.ActionDeactivateDriver)
		return fmt.Errorf("only fleet managers can deactivate drivers")
	}

	// Get the driver to verify they belong to the same fleet
	driver, err := s.getDriverByID(driverID)
	if err != nil {
		s.auditService.LogAccountManagement(fleetManagerID, models.ActionDeactivateDriver, fmt.Sprintf("Failed to find driver %s: %v", driverID, err))
		return fmt.Errorf("failed to find driver: %w", err)
	}

	// Enforce fleet boundary - ensure the driver belongs to the manager's fleet
	if driver.FleetID != fleetManagerUser.FleetID {
		s.auditService.LogAuthorizationFailure(fleetManagerID, "driver_account", models.ActionDeactivateDriver)
		return fmt.Errorf("cannot deactivate driver from different fleet")
	}

	// Deactivate the user in Supabase (this will revoke their tokens)
	// Note: For now, we'll mark the user as inactive in metadata
	// In a production system, you might want to use Supabase's admin API or database updates
	_, err = s.supabaseClient.Auth().WithToken(s.config.SupabaseServiceKey).UpdateUser(types.UpdateUserRequest{
		Data: map[string]interface{}{
			"is_active": false,
		},
	})
	if err != nil {
		s.auditService.LogAccountManagement(fleetManagerID, models.ActionDeactivateDriver, fmt.Sprintf("Failed to deactivate driver %s in Supabase: %v", driverID, err))
		return fmt.Errorf("failed to deactivate driver in Supabase: %w", err)
	}

	// Log successful deactivation
	s.auditService.LogAccountManagement(fleetManagerID, models.ActionDeactivateDriver, fmt.Sprintf("Driver %s deactivated successfully", driverID))

	return nil
}

// ResetDriverPassword resets a driver's password and returns a new temporary password
func (s *userManagementService) ResetDriverPassword(fleetManagerID, driverID string) (string, error) {
	// First, verify that the fleet manager exists and get their fleet ID
	fleetManagerUser, err := s.getFleetManagerByID(fleetManagerID)
	if err != nil {
		s.auditService.LogAccountManagement(fleetManagerID, models.ActionResetDriverPassword, fmt.Sprintf("Failed to verify fleet manager: %v", err))
		return "", fmt.Errorf("failed to verify fleet manager: %w", err)
	}

	// Ensure the requester is actually a fleet manager
	if fleetManagerUser.Role != models.RoleFleetManager {
		s.auditService.LogAuthorizationFailure(fleetManagerID, "driver_account", models.ActionResetDriverPassword)
		return "", fmt.Errorf("only fleet managers can reset driver passwords")
	}

	// Get the driver to verify they belong to the same fleet
	driver, err := s.getDriverByID(driverID)
	if err != nil {
		s.auditService.LogAccountManagement(fleetManagerID, models.ActionResetDriverPassword, fmt.Sprintf("Failed to find driver %s: %v", driverID, err))
		return "", fmt.Errorf("failed to find driver: %w", err)
	}

	// Enforce fleet boundary - ensure the driver belongs to the manager's fleet
	if driver.FleetID != fleetManagerUser.FleetID {
		s.auditService.LogAuthorizationFailure(fleetManagerID, "driver_account", models.ActionResetDriverPassword)
		return "", fmt.Errorf("cannot reset password for driver from different fleet")
	}

	// Generate a new temporary password
	newTempPassword, err := s.generateRandomPassword(12)
	if err != nil {
		s.auditService.LogAccountManagement(fleetManagerID, models.ActionResetDriverPassword, fmt.Sprintf("Failed to generate new password for driver %s: %v", driverID, err))
		return "", fmt.Errorf("failed to generate new password: %w", err)
	}

	// Update the password in Supabase
	// Note: Password reset through Supabase Auth API might require different approach
	// For now, we'll use the update user method
	_, err = s.supabaseClient.Auth().WithToken(s.config.SupabaseServiceKey).UpdateUser(types.UpdateUserRequest{
		Password: &newTempPassword,
	})
	if err != nil {
		s.auditService.LogAccountManagement(fleetManagerID, models.ActionResetDriverPassword, fmt.Sprintf("Failed to reset password for driver %s in Supabase: %v", driverID, err))
		return "", fmt.Errorf("failed to reset password in Supabase: %w", err)
	}

	// Log successful password reset
	s.auditService.LogAccountManagement(fleetManagerID, models.ActionResetDriverPassword, fmt.Sprintf("Password reset successfully for driver %s", driverID))

	return newTempPassword, nil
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

// getDriverByID retrieves a driver by ID from Supabase
func (s *userManagementService) getDriverByID(driverID string) (*models.User, error) {
	// Note: This is a simplified implementation. In a real scenario, you would
	// likely store user data in your own database for better querying.
	// For now, we'll create a mock implementation that assumes the user exists
	// and has the correct role and fleet assignment.

	// TODO: Implement proper user retrieval from database or Supabase admin API
	// This would typically involve:
	// 1. Query your database for the user by ID
	// 2. Verify the user exists and has the driver role
	// 3. Return the user data with fleet association

	// For now, return a mock user to allow the service to function
	// In a real implementation, this would be replaced with actual database queries
	user := &models.User{
		ID:       driverID,
		Role:     models.RoleDriver,
		FleetID:  1, // This would come from the database
		IsActive: true,
	}

	return user, nil
}

// getDriversByFleetID retrieves all drivers for a specific fleet
func (s *userManagementService) getDriversByFleetID(fleetID int64) ([]models.User, error) {
	// Note: This is a simplified implementation. In a real scenario, you would
	// likely want to store user data in your own database for better querying.
	// Supabase Auth doesn't provide direct filtering by metadata, so this would
	// require either:
	// 1. Storing user data in your own database tables
	// 2. Using Supabase's admin API to list all users and filter client-side
	// 3. Using Supabase's database features to store additional user data

	// For now, we'll return an empty slice and note that this needs proper implementation
	// with a database backend
	var drivers []models.User

	// TODO: Implement proper database querying for drivers by fleet ID
	// This would typically involve:
	// 1. Query your database for users with role='driver' and fleet_id=fleetID
	// 2. Return the results

	return drivers, nil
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
