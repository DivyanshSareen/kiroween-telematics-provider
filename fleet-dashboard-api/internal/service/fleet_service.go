package service

import (
	"context"
	"errors"
	"time"

	"fleet-dashboard-api/internal/models"
	"fleet-dashboard-api/internal/repository"
)

// FleetService handles fleet-related business logic
type FleetService struct {
	fleetRepo *repository.FleetRepository
}

// NewFleetService creates a new FleetService instance
func NewFleetService(fleetRepo *repository.FleetRepository) *FleetService {
	return &FleetService{
		fleetRepo: fleetRepo,
	}
}

// GetFleetOverview retrieves fleet overview metrics for a given time range
// Applies default date range (last 30 days) when not specified
// Validates that end_date >= start_date
func (s *FleetService) GetFleetOverview(ctx context.Context, fleetID int64, startDate, endDate time.Time) (*models.FleetOverview, error) {
	// Apply default date range if not specified (last 30 days)
	if startDate.IsZero() && endDate.IsZero() {
		endDate = time.Now()
		startDate = endDate.AddDate(0, 0, -30)
	} else if startDate.IsZero() {
		startDate = endDate.AddDate(0, 0, -30)
	} else if endDate.IsZero() {
		endDate = time.Now()
	}

	// Validate date range: end_date must be >= start_date
	if endDate.Before(startDate) {
		return nil, errors.New("end_date must be greater than or equal to start_date")
	}

	// Get total vehicle count
	totalVehicles, err := s.fleetRepo.GetTotalVehicleCount(ctx, fleetID)
	if err != nil {
		return nil, err
	}

	// Get active vehicles (trips in last 24 hours)
	last24Hours := time.Now().Add(-24 * time.Hour)
	activeVehicles, err := s.fleetRepo.GetActiveVehicleCount(ctx, fleetID, last24Hours)
	if err != nil {
		return nil, err
	}

	// Get inactive vehicles (no trips in last 24 hours)
	inactiveVehicles, err := s.fleetRepo.GetInactiveVehicleCount(ctx, fleetID, last24Hours)
	if err != nil {
		return nil, err
	}

	// Get active drivers (drivers with trips in the date range)
	activeDrivers, err := s.fleetRepo.GetActiveDriverCount(ctx, fleetID, startDate)
	if err != nil {
		return nil, err
	}

	// Get total trip count for the date range
	totalTrips, err := s.fleetRepo.GetTripCount(ctx, fleetID, startDate, endDate)
	if err != nil {
		return nil, err
	}

	return &models.FleetOverview{
		TotalVehicles:    totalVehicles,
		ActiveVehicles:   activeVehicles,
		InactiveVehicles: inactiveVehicles,
		ActiveDrivers:    activeDrivers,
		TotalTrips:       totalTrips,
		TimeRange: models.TimeRange{
			StartDate: startDate,
			EndDate:   endDate,
		},
	}, nil
}
