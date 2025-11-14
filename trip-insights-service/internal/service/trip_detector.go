package service

import (
	"time"

	"trip-insights-service/internal/calculator"
	"trip-insights-service/internal/config"
	"trip-insights-service/internal/models"
)

// TripCandidate represents a potential trip detected from GPS pings
type TripCandidate struct {
	VehicleID int64
	DriverID  int64
	Pings     []models.GPSPing
	StartTime time.Time
	EndTime   time.Time
}

// TripDetector detects trips from GPS ping sequences
type TripDetector struct {
	config *config.Config
}

// NewTripDetector creates a new TripDetector instance
func NewTripDetector(cfg *config.Config) *TripDetector {
	return &TripDetector{
		config: cfg,
	}
}

// DetectTrips analyzes a sequence of GPS pings and identifies trip boundaries
// Returns a list of trip candidates that meet the minimum requirements
// Note: This function only processes pings that have been passed to it. The caller is responsible
// for excluding recent pings (within the processing window) to avoid prematurely closing ongoing trips.
func (d *TripDetector) DetectTrips(pings []models.GPSPing) ([]TripCandidate, error) {
	if len(pings) == 0 {
		return []TripCandidate{}, nil
	}

	var candidates []TripCandidate
	var currentTrip *TripCandidate

	timeGapThreshold := time.Duration(d.config.TimeGapThresholdMinutes) * time.Minute
	stationaryDurationThreshold := time.Duration(d.config.StationaryDurationMinutes) * time.Minute

	// Track stationary periods
	var stationaryStartTime *time.Time
	var stationaryDuration time.Duration

	for _, ping := range pings {
		// Start a new trip if we don't have one
		if currentTrip == nil {
			currentTrip = &TripCandidate{
				VehicleID: ping.VehicleID,
				DriverID:  ping.DriverID,
				Pings:     []models.GPSPing{ping},
				StartTime: ping.Timestamp,
				EndTime:   ping.Timestamp,
			}
			stationaryStartTime = nil
			stationaryDuration = 0
			continue
		}

		// Get the previous ping
		prevPing := currentTrip.Pings[len(currentTrip.Pings)-1]

		// Calculate time gap from previous ping
		timeGap := ping.Timestamp.Sub(prevPing.Timestamp)

		// Check for time gap threshold - start new trip if exceeded
		if timeGap > timeGapThreshold {
			// Finalize current trip
			candidates = append(candidates, *currentTrip)

			// Start new trip with current ping
			currentTrip = &TripCandidate{
				VehicleID: ping.VehicleID,
				DriverID:  ping.DriverID,
				Pings:     []models.GPSPing{ping},
				StartTime: ping.Timestamp,
				EndTime:   ping.Timestamp,
			}
			stationaryStartTime = nil
			stationaryDuration = 0
			continue
		}

		// Calculate distance from previous ping
		distance := calculator.CalculateDistance(
			prevPing.Latitude, prevPing.Longitude,
			ping.Latitude, ping.Longitude,
		)

		// Check if vehicle is stationary
		if distance < d.config.StationaryDistanceMeters {
			// Vehicle is stationary
			if stationaryStartTime == nil {
				// Start tracking stationary period
				stationaryStartTime = &prevPing.Timestamp
			}
			// Accumulate stationary duration
			stationaryDuration += timeGap

			// Check if stationary duration exceeds threshold
			if stationaryDuration >= stationaryDurationThreshold {
				// End current trip (vehicle has been stationary too long)
				candidates = append(candidates, *currentTrip)

				// Start new trip with current ping
				currentTrip = &TripCandidate{
					VehicleID: ping.VehicleID,
					DriverID:  ping.DriverID,
					Pings:     []models.GPSPing{ping},
					StartTime: ping.Timestamp,
					EndTime:   ping.Timestamp,
				}
				stationaryStartTime = nil
				stationaryDuration = 0
				continue
			}
		} else {
			// Vehicle is moving - reset stationary tracking
			stationaryStartTime = nil
			stationaryDuration = 0
		}

		// Add ping to current trip
		currentTrip.Pings = append(currentTrip.Pings, ping)
		currentTrip.EndTime = ping.Timestamp
	}

	// Add the last trip if it exists
	if currentTrip != nil {
		candidates = append(candidates, *currentTrip)
	}

	// Filter out invalid trips
	validCandidates := d.filterCandidates(candidates)

	return validCandidates, nil
}

// filterCandidates removes trip candidates that don't meet minimum requirements
func (d *TripDetector) filterCandidates(candidates []TripCandidate) []TripCandidate {
	var validCandidates []TripCandidate

	for _, candidate := range candidates {
		// Filter out trips with fewer than 2 pings
		if len(candidate.Pings) < 2 {
			continue
		}

		// Calculate total distance for the trip
		totalDistance := d.calculateTotalDistance(candidate.Pings)

		// Filter out trips with distance less than minimum
		if totalDistance < d.config.MinimumTripDistanceMeters {
			continue
		}

		validCandidates = append(validCandidates, candidate)
	}

	return validCandidates
}

// calculateTotalDistance calculates the total distance of a trip from its pings
func (d *TripDetector) calculateTotalDistance(pings []models.GPSPing) float64 {
	if len(pings) < 2 {
		return 0
	}

	totalDistance := 0.0
	for i := 1; i < len(pings); i++ {
		distance := calculator.CalculateDistance(
			pings[i-1].Latitude, pings[i-1].Longitude,
			pings[i].Latitude, pings[i].Longitude,
		)
		totalDistance += distance
	}

	return totalDistance
}
