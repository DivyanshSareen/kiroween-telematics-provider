package service

import (
	"context"
	"errors"
	"math"
	"time"

	"fleet-dashboard-api/internal/models"
	"fleet-dashboard-api/internal/repository"
)

// VehicleService handles vehicle-related business logic
type VehicleService struct {
	vehicleRepo *repository.VehicleRepository
}

// NewVehicleService creates a new VehicleService instance
func NewVehicleService(vehicleRepo *repository.VehicleRepository) *VehicleService {
	return &VehicleService{
		vehicleRepo: vehicleRepo,
	}
}

// GetVehicleList retrieves a paginated list of vehicles with pagination metadata
func (s *VehicleService) GetVehicleList(ctx context.Context, fleetID int64, page, pageSize int) (*models.VehicleListResponse, error) {
	// Validate pagination parameters
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20 // default page size
	}

	// Calculate offset
	offset := (page - 1) * pageSize

	// Get vehicles
	vehicles, err := s.vehicleRepo.GetVehicles(ctx, fleetID, pageSize, offset)
	if err != nil {
		return nil, err
	}

	// Get total count for pagination metadata
	totalItems, err := s.vehicleRepo.GetVehicleCount(ctx, fleetID)
	if err != nil {
		return nil, err
	}

	// Calculate total pages
	totalPages := int(math.Ceil(float64(totalItems) / float64(pageSize)))

	return &models.VehicleListResponse{
		Vehicles: vehicles,
		Pagination: models.PaginationInfo{
			Page:       page,
			PageSize:   pageSize,
			TotalItems: totalItems,
			TotalPages: totalPages,
		},
	}, nil
}

// GetVehicleDetails retrieves detailed information about a specific vehicle
// including its trip history for the specified date range
func (s *VehicleService) GetVehicleDetails(ctx context.Context, vehicleID int64, startDate, endDate time.Time) (*models.VehicleDetails, error) {
	// Apply default date range if not specified (last 30 days)
	if startDate.IsZero() && endDate.IsZero() {
		endDate = time.Now()
		startDate = endDate.AddDate(0, 0, -30)
	} else if startDate.IsZero() {
		startDate = endDate.AddDate(0, 0, -30)
	} else if endDate.IsZero() {
		endDate = time.Now()
	}

	// Validate date range
	if endDate.Before(startDate) {
		return nil, errors.New("end_date must be greater than or equal to start_date")
	}

	// Get vehicle information
	vehicle, err := s.vehicleRepo.GetVehicleByID(ctx, vehicleID)
	if err != nil {
		return nil, err
	}

	// Get trip history
	trips, err := s.vehicleRepo.GetVehicleTripHistory(ctx, vehicleID, startDate, endDate)
	if err != nil {
		return nil, err
	}

	// Convert trips to trip summaries
	tripSummaries := make([]*models.TripSummary, len(trips))
	for i, trip := range trips {
		tripSummaries[i] = &models.TripSummary{
			ID:              trip.ID,
			VehicleName:     trip.VehicleName,
			DriverName:      trip.DriverName,
			StartTime:       trip.StartTime,
			EndTime:         trip.EndTime,
			DurationMinutes: float64(trip.DurationSeconds) / 60.0,
			DistanceKm:      trip.DistanceMeters / 1000.0,
		}
	}

	return &models.VehicleDetails{
		Vehicle:     *vehicle,
		TripHistory: tripSummaries,
		TotalTrips:  len(tripSummaries),
	}, nil
}
