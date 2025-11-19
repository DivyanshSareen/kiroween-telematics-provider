package service

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"gps-ping-generator/internal/models"
)

// PingService handles GPS ping generation operations
type PingService struct {
	routeService *RouteService
}

// NewPingService creates a new ping service with the given route service
func NewPingService(routeService *RouteService) *PingService {
	return &PingService{
		routeService: routeService,
	}
}

// GeneratePings generates GPS pings from route steps with realistic timestamps
// It decodes each step's polyline, distributes the step duration evenly across coordinates,
// and calculates cumulative timestamps starting from the provided start time
func (s *PingService) GeneratePings(
	steps []models.OSRMStep,
	vehicleID, userID string,
	startTime time.Time,
) ([]models.GPSPing, error) {
	if len(steps) == 0 {
		return nil, fmt.Errorf("no steps provided")
	}

	var pings []models.GPSPing
	cumulativeTime := time.Duration(0)

	// Process each step
	for stepIdx, step := range steps {
		// Decode the step's polyline to get coordinates
		coords, err := s.routeService.DecodePolyline(step.Geometry)
		if err != nil {
			return nil, fmt.Errorf("failed to decode step %d geometry: %w", stepIdx, err)
		}

		if len(coords) == 0 {
			continue // Skip steps with no coordinates
		}

		// Calculate time per coordinate for this step
		// Distribute step duration evenly across all coordinates in the step
		stepDuration := time.Duration(step.Duration * float64(time.Second))
		timePerCoord := stepDuration / time.Duration(len(coords))

		// Generate a ping for each coordinate in this step
		for _, coord := range coords {
			ping := models.GPSPing{
				VehicleID: vehicleID,
				UserID:    userID,
				Latitude:  coord.Lat,
				Longitude: coord.Lon,
				Timestamp: startTime.Add(cumulativeTime),
			}
			pings = append(pings, ping)

			// Increment cumulative time for next ping
			cumulativeTime += timePerCoord
		}
	}

	if len(pings) == 0 {
		return nil, fmt.Errorf("no pings generated from steps")
	}

	return pings, nil
}

// SavePingsToFile saves GPS pings to a JSON file
func (s *PingService) SavePingsToFile(pings []models.GPSPing, filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")

	if err := encoder.Encode(pings); err != nil {
		return fmt.Errorf("failed to encode pings: %w", err)
	}

	return nil
}
