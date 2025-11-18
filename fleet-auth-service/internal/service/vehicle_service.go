package service

import (
	"fleet-auth-service/internal/client"
	"fleet-auth-service/internal/models"
	"fleet-auth-service/internal/util"
	"fmt"
	"math/rand"
	"time"
)

// vehicleService implements the VehicleService interface
type vehicleService struct {
	supabaseClient *client.SupabaseClient
	auditService   AuditService
}

// NewVehicleService creates a new vehicle service
func NewVehicleService(supabaseClient *client.SupabaseClient, auditService AuditService) VehicleService {
	return &vehicleService{
		supabaseClient: supabaseClient,
		auditService:   auditService,
	}
}

// CreateDummyVehicle creates a dummy vehicle for a driver
func (s *vehicleService) CreateDummyVehicle(userID string, fleetID int64, driverUsername string) (*models.Vehicle, error) {
	// Generate unique vehicle ID
	vehicleID, err := util.GenerateRandomID()
	if err != nil {
		s.auditService.LogAccountManagement(userID, "create_dummy_vehicle", fmt.Sprintf("Failed to generate vehicle ID for driver %s: %v", driverUsername, err))
		return nil, fmt.Errorf("failed to generate vehicle ID: %w", err)
	}

	// Generate unique VIN
	vin := s.generateVIN()

	// Create vehicle with dummy data
	vehicle := &models.Vehicle{
		ID:      vehicleID,
		FleetID: fleetID,
		Name:    fmt.Sprintf("Dummy Vehicle - %s", driverUsername),
		Make:    "Generic",
		Model:   "Placeholder",
		Year:    time.Now().Year(),
		VIN:     vin,
	}

	// Insert vehicle into database (let database set created_at)
	vehicleInsert := map[string]interface{}{
		"id":       vehicle.ID,
		"fleet_id": vehicle.FleetID,
		"name":     vehicle.Name,
		"make":     vehicle.Make,
		"model":    vehicle.Model,
		"year":     vehicle.Year,
		"vin":      vehicle.VIN,
	}

	_, _, err = s.supabaseClient.Client().From("vehicles").Insert(vehicleInsert, false, "", "", "").Execute()
	if err != nil {
		s.auditService.LogAccountManagement(userID, "create_dummy_vehicle", fmt.Sprintf("Failed to create dummy vehicle for driver %s: %v", driverUsername, err))
		return nil, fmt.Errorf("failed to insert vehicle: %w", err)
	}

	// Log successful vehicle creation
	s.auditService.LogAccountManagement(userID, "create_dummy_vehicle", fmt.Sprintf("Created dummy vehicle %d (VIN: %s) for driver %s in fleet %d", vehicle.ID, vehicle.VIN, driverUsername, fleetID))

	// Return the vehicle object we created (database will have set created_at, but we don't need it for the response)
	return vehicle, nil
}

// DeleteVehicle deletes a vehicle from the database (used for rollback)
func (s *vehicleService) DeleteVehicle(vehicleID int64) error {
	_, _, err := s.supabaseClient.Client().From("vehicles").
		Delete("", "").
		Eq("id", fmt.Sprintf("%d", vehicleID)).
		Execute()
	if err != nil {
		return fmt.Errorf("failed to delete vehicle %d: %w", vehicleID, err)
	}
	return nil
}

// generateVIN generates a unique VIN using timestamp and random characters
// Format: DUMMY<timestamp><random_chars>
// Example: DUMMY1700000000ABC
func (s *vehicleService) generateVIN() string {
	// Get current Unix timestamp (10 digits)
	timestamp := time.Now().Unix()

	// Generate 2 random uppercase letters
	const letters = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	randomChars := make([]byte, 2)
	for i := range randomChars {
		randomChars[i] = letters[rand.Intn(len(letters))]
	}

	// Format: DUMMY + timestamp + random chars (total 17 characters)
	return fmt.Sprintf("DUMMY%d%s", timestamp, string(randomChars))
}
