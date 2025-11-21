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

	// Get realistic vehicle data
	vehicleData := s.getRealisticVehicleData()

	// Create vehicle with realistic data
	vehicle := &models.Vehicle{
		ID:      vehicleID,
		FleetID: fleetID,
		Name:    fmt.Sprintf("%s %s %s - %s", vehicleData.Make, vehicleData.Model, fmt.Sprintf("%d", vehicleData.Year), driverUsername),
		Make:    vehicleData.Make,
		Model:   vehicleData.Model,
		Year:    vehicleData.Year,
		VIN:     vin,
	}

	// Insert vehicle into database (let database set created_at)
	vehicleInsert := map[string]interface{}{
		"id":       vehicle.ID,
		"fleet_id": vehicle.FleetID,
		"user_id":  userID, // Set the driver ID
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
	s.auditService.LogAccountManagement(userID, "create_dummy_vehicle", fmt.Sprintf("Created vehicle %d (%s %s %d, VIN: %s) for driver %s in fleet %d", vehicle.ID, vehicle.Make, vehicle.Model, vehicle.Year, vehicle.VIN, driverUsername, fleetID))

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

// generateVIN generates a realistic Ford VIN (17 characters)
// Format follows ISO 3779 standard for Ford vehicles
// WF0 = World Manufacturer Identifier (Ford Europe)
// Characters 4-8 = Vehicle descriptor (model, body type, engine)
// Character 9 = Check digit (simplified, using random valid char)
// Character 10 = Model year code
// Character 11 = Plant code
// Characters 12-17 = Sequential production number
func (s *vehicleService) generateVIN() string {
	// WMI: WF0 for Ford Europe (commercial vehicles)
	wmi := "WF0"

	// Vehicle descriptor section (5 chars) - realistic patterns for Ford Transit
	descriptors := []string{
		"MXXTT", // Transit van pattern
		"EXXTT", // Transit pattern variant
		"MXXTG", // Transit chassis cab
		"EXXTR", // Transit pattern variant
	}
	vds := descriptors[rand.Intn(len(descriptors))]

	// Check digit position (simplified - using valid VIN characters)
	const vinChars = "0123456789ABCDEFGHJKLMNPRSTUVWXYZ" // Excludes I, O, Q
	checkDigit := string(vinChars[rand.Intn(len(vinChars))])

	// Model year codes (10th position) - recent years
	// R=2024, S=2025, T=2026, P=2023, N=2022, M=2021, L=2020
	yearCodes := []string{"L", "M", "N", "P", "R", "S"}
	modelYear := yearCodes[rand.Intn(len(yearCodes))]

	// Plant code (11th position) - common Ford plant codes
	plantCodes := []string{"K", "L", "M", "E", "A"}
	plantCode := plantCodes[rand.Intn(len(plantCodes))]

	// Sequential number (6 digits) - production sequence
	seqNumber := rand.Intn(999999)

	// Assemble VIN (17 characters total)
	return fmt.Sprintf("%s%s%s%s%s%06d", wmi, vds, checkDigit, modelYear, plantCode, seqNumber)
}

// vehicleSpec represents a vehicle make/model/year combination
type vehicleSpec struct {
	Make  string
	Model string
	Year  int
}

// getRealisticVehicleData returns a random realistic Ford vehicle specification
// Returns various Ford Transit configurations to match the Ford VINs
func (s *vehicleService) getRealisticVehicleData() vehicleSpec {
	vehicles := []vehicleSpec{
		{Make: "Ford", Model: "Transit", Year: 2020},
		{Make: "Ford", Model: "Transit", Year: 2021},
		{Make: "Ford", Model: "Transit", Year: 2022},
		{Make: "Ford", Model: "Transit", Year: 2023},
		{Make: "Ford", Model: "Transit", Year: 2024},
		{Make: "Ford", Model: "Transit Connect", Year: 2023},
	}

	// Use timestamp-based selection for deterministic but varied results
	index := int(time.Now().UnixNano()/1000000) % len(vehicles)
	return vehicles[index]
}
