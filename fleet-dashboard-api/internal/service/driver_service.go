package service

import (
	"context"
	"errors"
	"fmt"

	"fleet-dashboard-api/internal/models"
	"fleet-dashboard-api/internal/repository"
)

// DriverService handles driver-related business logic
type DriverService struct {
	driverRepo *repository.DriverRepository
}

// NewDriverService creates a new DriverService instance
func NewDriverService(driverRepo *repository.DriverRepository) *DriverService {
	return &DriverService{
		driverRepo: driverRepo,
	}
}

// ListDrivers returns a paginated list of drivers with their basic information
// Filters by fleet_id to ensure data isolation
func (s *DriverService) ListDrivers(ctx context.Context, fleetID int64, page, pageSize int) (*models.DriverListResponse, error) {
	// Validate pagination parameters
	if page < 1 {
		return nil, errors.New("page must be at least 1")
	}
	if pageSize < models.MinPageSize || pageSize > models.MaxPageSize {
		return nil, fmt.Errorf("page_size must be between %d and %d", models.MinPageSize, models.MaxPageSize)
	}

	// Calculate offset for database query
	offset := models.CalculateOffset(page, pageSize)

	// Get drivers from repository
	drivers, totalCount, err := s.driverRepo.ListDrivers(ctx, fleetID, pageSize, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list drivers: %w", err)
	}

	// Calculate pagination metadata
	pagination := models.CalculatePaginationInfo(page, pageSize, totalCount)

	return &models.DriverListResponse{
		Drivers:    drivers,
		Pagination: pagination,
	}, nil
}

// GetDriverDetails returns detailed information about a specific driver
// Includes aggregate metrics, vehicle information, and last known location
func (s *DriverService) GetDriverDetails(ctx context.Context, driverID string, fleetID int64) (*models.DriverDetails, error) {
	// Get basic driver information
	driver, err := s.driverRepo.GetDriverByID(ctx, driverID, fleetID)
	if err != nil {
		return nil, fmt.Errorf("failed to get driver: %w", err)
	}

	// Get total trip count
	tripCount, err := s.driverRepo.GetDriverTripCount(ctx, driverID)
	if err != nil {
		return nil, fmt.Errorf("failed to get driver trip count: %w", err)
	}

	// Get last known location
	lastLocation, err := s.driverRepo.GetDriverLastLocation(ctx, driverID)
	if err != nil {
		return nil, fmt.Errorf("failed to get driver last location: %w", err)
	}

	// Get vehicle name if driver has a vehicle assigned
	var vehicleName *string
	if driver.VehicleID != nil {
		vehicleName, err = s.driverRepo.GetVehicleName(ctx, *driver.VehicleID)
		if err != nil {
			return nil, fmt.Errorf("failed to get vehicle name: %w", err)
		}
	}

	// Build driver details response
	details := &models.DriverDetails{
		ID:           driver.ID,
		Name:         driver.Name,
		PhoneNumber:  driver.PhoneNumber,
		VehicleID:    driver.VehicleID,
		VehicleName:  vehicleName,
		IsActive:     driver.IsActive,
		TotalTrips:   tripCount,
		LastLocation: lastLocation,
	}

	return details, nil
}
