package calculator

import (
	"fmt"

	"trip-insights-service/internal/models"
)

// TripMetrics contains all calculated metrics for a trip
type TripMetrics struct {
	DurationSeconds int
	DistanceMeters  float64
	MaxSpeedKmh     float64
	AvgSpeedKmh     float64
	IdleTimeSeconds int
	PingCount       int
	StartLocation   string // PostGIS POINT WKT
	EndLocation     string // PostGIS POINT WKT
	Route           string // PostGIS LINESTRING WKT
}

// TripMetricsCalculator calculates trip metrics from GPS ping sequences
type TripMetricsCalculator struct {
	stationaryDistanceMeters float64
}

// NewTripMetricsCalculator creates a new trip metrics calculator
func NewTripMetricsCalculator(stationaryDistanceMeters float64) *TripMetricsCalculator {
	return &TripMetricsCalculator{
		stationaryDistanceMeters: stationaryDistanceMeters,
	}
}

// CalculateMetrics calculates all trip metrics from a sequence of GPS pings
func (c *TripMetricsCalculator) CalculateMetrics(pings []models.GPSPing) (*TripMetrics, error) {
	if len(pings) < 2 {
		return nil, fmt.Errorf("cannot calculate metrics for trip with fewer than 2 pings")
	}

	metrics := &TripMetrics{
		PingCount: len(pings),
	}

	// Calculate duration from first to last ping
	metrics.DurationSeconds = int(pings[len(pings)-1].Timestamp.Sub(pings[0].Timestamp).Seconds())

	// Extract start and end locations
	firstPing := pings[0]
	lastPing := pings[len(pings)-1]
	metrics.StartLocation = FormatPointWKT(firstPing.Latitude, firstPing.Longitude)
	metrics.EndLocation = FormatPointWKT(lastPing.Latitude, lastPing.Longitude)

	// Build route geometry from all ping coordinates
	coordinates := make([]Coordinate, len(pings))
	for i, ping := range pings {
		coordinates[i] = Coordinate{
			Latitude:  ping.Latitude,
			Longitude: ping.Longitude,
		}
	}
	metrics.Route = FormatLineStringWKT(coordinates)

	// Calculate total distance, max speed, and idle time by iterating through consecutive pings
	var totalDistance float64
	var maxSpeed float64
	var idleTime int

	for i := 1; i < len(pings); i++ {
		prevPing := pings[i-1]
		currPing := pings[i]

		// Calculate distance between consecutive pings
		distance := CalculateDistance(
			prevPing.Latitude, prevPing.Longitude,
			currPing.Latitude, currPing.Longitude,
		)
		totalDistance += distance

		// Calculate speed for this segment
		timeDiff := currPing.Timestamp.Sub(prevPing.Timestamp).Seconds()
		if timeDiff > 0 {
			speed := CalculateSpeed(distance, timeDiff)
			if speed > maxSpeed {
				maxSpeed = speed
			}
		}

		// Check if vehicle is stationary (idle)
		if distance < c.stationaryDistanceMeters {
			idleTime += int(timeDiff)
		}
	}

	metrics.DistanceMeters = totalDistance
	metrics.MaxSpeedKmh = maxSpeed
	metrics.IdleTimeSeconds = idleTime

	// Calculate average speed as total distance divided by total duration
	if metrics.DurationSeconds > 0 {
		metrics.AvgSpeedKmh = CalculateSpeed(totalDistance, float64(metrics.DurationSeconds))
	}

	return metrics, nil
}
