package service

import (
	"context"
	"errors"
	"time"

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

// GetDriverPerformance retrieves driver performance metrics with sorting and ordering
// Validates sort_by and order parameters
func (s *DriverService) GetDriverPerformance(ctx context.Context, fleetID int64, startDate, endDate time.Time, sortBy, order string) ([]*models.DriverPerformance, error) {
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

	// Validate sort_by parameter
	validSortFields := map[string]bool{
		"trip_count": true,
		"distance":   true,
		"avg_speed":  true,
		"max_speed":  true,
		"idle_time":  true,
	}
	if sortBy == "" {
		sortBy = "trip_count" // default sort
	} else if !validSortFields[sortBy] {
		return nil, errors.New("invalid sort_by parameter: must be one of trip_count, distance, avg_speed, max_speed, idle_time")
	}

	// Validate order parameter
	if order == "" {
		order = "desc" // default order
	} else if order != "asc" && order != "desc" {
		return nil, errors.New("invalid order parameter: must be asc or desc")
	}

	// Get driver metrics from repository
	metrics, err := s.driverRepo.GetDriverPerformanceMetrics(ctx, fleetID, startDate, endDate, sortBy, order)
	if err != nil {
		return nil, err
	}

	// Convert to DriverPerformance with precision formatting
	performance := make([]*models.DriverPerformance, len(metrics))
	for i, m := range metrics {
		performance[i] = &models.DriverPerformance{
			DriverID:        m.DriverID,
			DriverName:      m.DriverName,
			TripCount:       m.TripCount,
			TotalDistanceKm: roundToDecimal(m.TotalDistanceKm, 2),
			AvgSpeedKmh:     roundToDecimal(m.AvgSpeedKmh, 1),
			MaxSpeedKmh:     roundToDecimal(m.MaxSpeedKmh, 1),
			TotalIdleHours:  roundToDecimal(m.TotalIdleHours, 2),
		}
	}

	return performance, nil
}
