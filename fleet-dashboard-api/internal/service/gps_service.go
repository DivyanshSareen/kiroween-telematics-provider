package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"fleet-dashboard-api/internal/models"
	"fleet-dashboard-api/internal/repository"
)

// GPSService handles GPS tracking-related business logic
type GPSService struct {
	gpsRepo    *repository.GPSRepository
	driverRepo *repository.DriverRepository
}

// NewGPSService creates a new GPSService instance
func NewGPSService(gpsRepo *repository.GPSRepository, driverRepo *repository.DriverRepository) *GPSService {
	return &GPSService{
		gpsRepo:    gpsRepo,
		driverRepo: driverRepo,
	}
}

// GetDriverGPSTracking returns GPS tracking data for a driver within a date range
// Validates date range constraints (max 5 days, end > start)
// Fetches driver and vehicle information
// Handles empty result sets
// Requirements: 7.1, 7.2, 7.3, 7.4, 7.5, 7.6, 7.7, 7.8
func (s *GPSService) GetDriverGPSTracking(ctx context.Context, driverID string, fleetID int64, startDate, endDate time.Time) (*models.GPSTrackingResponse, error) {
	// Validate that end date is after start date (Requirement 7.8)
	if !endDate.After(startDate) {
		return nil, errors.New("end date must be after start date")
	}

	// Validate that date range does not exceed 5 days (Requirement 7.2)
	maxDuration := 5 * 24 * time.Hour
	if endDate.Sub(startDate) > maxDuration {
		return nil, errors.New("date range cannot exceed 5 days")
	}

	// Get driver information (Requirement 7.3)
	driver, err := s.driverRepo.GetDriverByID(ctx, driverID, fleetID)
	if err != nil {
		return nil, fmt.Errorf("failed to get driver information: %w", err)
	}

	// Get vehicle information if driver has a vehicle assigned (Requirement 7.4)
	var vehicleID *int64
	var vehicleName *string
	if driver.VehicleID != nil {
		vehicleID = driver.VehicleID
		vehicleName, err = s.driverRepo.GetVehicleName(ctx, *driver.VehicleID)
		if err != nil {
			return nil, fmt.Errorf("failed to get vehicle information: %w", err)
		}
	}

	// Get GPS pings within the date range (Requirements 7.1, 7.5, 7.6)
	gpsPoints, err := s.gpsRepo.GetGPSPingsByDriverAndDateRange(ctx, driverID, startDate, endDate)
	if err != nil {
		return nil, fmt.Errorf("failed to get GPS tracking data: %w", err)
	}

	// Convert []*GPSPoint to []GPSPoint for response
	// Handle empty result sets (Requirement 7.7)
	gpsPointsSlice := make([]models.GPSPoint, 0, len(gpsPoints))
	for _, point := range gpsPoints {
		gpsPointsSlice = append(gpsPointsSlice, *point)
	}

	// Build GPS tracking response
	response := &models.GPSTrackingResponse{
		DriverID:    driver.ID,
		DriverName:  driver.Name,
		DriverPhone: driver.PhoneNumber,
		VehicleID:   vehicleID,
		VehicleName: vehicleName,
		StartDate:   startDate,
		EndDate:     endDate,
		GPSPoints:   gpsPointsSlice,
	}

	return response, nil
}
