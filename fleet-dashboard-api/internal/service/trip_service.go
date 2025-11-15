package service

import (
	"context"
	"errors"
	"time"

	"fleet-dashboard-api/internal/models"
	"fleet-dashboard-api/internal/repository"
)

// TripService handles trip-related business logic
type TripService struct {
	tripRepo *repository.TripRepository
}

// NewTripService creates a new TripService instance
func NewTripService(tripRepo *repository.TripRepository) *TripService {
	return &TripService{
		tripRepo: tripRepo,
	}
}

// GetTripAnalytics retrieves aggregated trip analytics for a fleet within a date range
// Applies unit conversions and numeric precision formatting
func (s *TripService) GetTripAnalytics(ctx context.Context, fleetID int64, startDate, endDate time.Time) (*models.TripAnalytics, error) {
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

	// Get aggregated trip data
	aggregates, err := s.tripRepo.GetTripAggregates(ctx, fleetID, startDate, endDate)
	if err != nil {
		return nil, err
	}

	// Apply numeric precision formatting
	// Distances to 2 decimal places, speeds to 1 decimal place
	return &models.TripAnalytics{
		TotalDistance:   roundToDecimal(aggregates.TotalDistanceKm, 2),
		TotalDuration:   roundToDecimal(aggregates.TotalDurationHours, 2),
		AverageDistance: roundToDecimal(aggregates.AvgDistanceKm, 2),
		AverageDuration: roundToDecimal(aggregates.AvgDurationMinutes, 2),
		AverageSpeed:    roundToDecimal(aggregates.AvgSpeedKmh, 1),
		TotalIdleTime:   roundToDecimal(aggregates.TotalIdleHours, 2),
		TripCount:       aggregates.TripCount,
		TimeRange: models.TimeRange{
			StartDate: startDate,
			EndDate:   endDate,
		},
	}, nil
}

// GetTripDetails retrieves detailed information about a specific trip
// including the complete GPS route
func (s *TripService) GetTripDetails(ctx context.Context, tripID int64) (*models.TripDetails, error) {
	// Get trip information
	trip, err := s.tripRepo.GetTripByID(ctx, tripID)
	if err != nil {
		return nil, err
	}

	// Get trip route (GPS points)
	route, err := s.tripRepo.GetTripRoute(ctx, tripID)
	if err != nil {
		return nil, err
	}

	// Build start and end locations
	var startLocation, endLocation *models.GPSPoint
	if trip.StartLatitude != nil && trip.StartLongitude != nil {
		startLocation = &models.GPSPoint{
			Latitude:  *trip.StartLatitude,
			Longitude: *trip.StartLongitude,
			Timestamp: trip.StartTime,
		}
	}
	if trip.EndLatitude != nil && trip.EndLongitude != nil {
		endLocation = &models.GPSPoint{
			Latitude:  *trip.EndLatitude,
			Longitude: *trip.EndLongitude,
			Timestamp: trip.EndTime,
		}
	}

	// Convert to TripDetails with unit conversions and precision formatting
	return &models.TripDetails{
		ID:              trip.ID,
		VehicleID:       trip.VehicleID,
		VehicleName:     trip.VehicleName,
		DriverID:        trip.DriverID,
		DriverName:      trip.DriverName,
		StartTime:       trip.StartTime,
		EndTime:         trip.EndTime,
		DurationMinutes: roundToDecimal(float64(trip.DurationSeconds)/60.0, 2),
		DistanceKm:      roundToDecimal(trip.DistanceMeters/1000.0, 2),
		MaxSpeedKmh:     roundToDecimal(trip.MaxSpeedKmh, 1),
		AvgSpeedKmh:     roundToDecimal(trip.AvgSpeedKmh, 1),
		IdleTimeMinutes: roundToDecimal(float64(trip.IdleTimeSeconds)/60.0, 2),
		StartLocation:   startLocation,
		EndLocation:     endLocation,
		Route:           route,
	}, nil
}

// GetRecentTrips retrieves the most recent trips with optional filtering
func (s *TripService) GetRecentTrips(ctx context.Context, filters models.TripFilters) ([]*models.TripSummary, error) {
	// Validate limit
	if filters.Limit < 1 || filters.Limit > 100 {
		filters.Limit = 50 // default limit
	}

	// Get recent trips from repository
	trips, err := s.tripRepo.GetRecentTrips(ctx, filters.FleetID, filters.Limit, filters.VehicleID, filters.DriverID)
	if err != nil {
		return nil, err
	}

	// Convert to trip summaries with unit conversions and precision formatting
	summaries := make([]*models.TripSummary, len(trips))
	for i, trip := range trips {
		summaries[i] = &models.TripSummary{
			ID:              trip.ID,
			VehicleName:     trip.VehicleName,
			DriverName:      trip.DriverName,
			StartTime:       trip.StartTime,
			EndTime:         trip.EndTime,
			DurationMinutes: roundToDecimal(float64(trip.DurationSeconds)/60.0, 2),
			DistanceKm:      roundToDecimal(trip.DistanceMeters/1000.0, 2),
		}
	}

	return summaries, nil
}
