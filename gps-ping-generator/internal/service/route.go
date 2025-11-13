package service

import (
	"fmt"

	"gps-ping-generator/internal/client"
	"gps-ping-generator/internal/models"

	"github.com/twpayne/go-polyline"
)

// Coordinate represents a geographic coordinate point
type Coordinate struct {
	Lat float64
	Lon float64
}

// RouteService handles route processing operations
type RouteService struct {
	osrmClient *client.OSRMClient
}

// NewRouteService creates a new route service with the given OSRM client
func NewRouteService(osrmClient *client.OSRMClient) *RouteService {
	return &RouteService{
		osrmClient: osrmClient,
	}
}

// FetchRoute retrieves a route from OSRM API
func (s *RouteService) FetchRoute(startLat, startLon, endLat, endLon float64) (*models.OSRMRoute, error) {
	return s.osrmClient.GetRoute(startLat, startLon, endLat, endLon)
}

// DecodePolyline decodes an encoded polyline string into a slice of coordinates
func (s *RouteService) DecodePolyline(encoded string) ([]Coordinate, error) {
	// Decode the polyline using the go-polyline library
	// OSRM uses precision 5 (Google's polyline format)
	coords, _, err := polyline.DecodeCoords([]byte(encoded))
	if err != nil {
		return nil, fmt.Errorf("failed to decode polyline: %w", err)
	}

	// Convert to our internal Coordinate struct
	// DecodeCoords returns [][]float64 where each element is [lat, lon]
	result := make([]Coordinate, len(coords))
	for i, coord := range coords {
		if len(coord) < 2 {
			return nil, fmt.Errorf("invalid coordinate at index %d: expected [lat, lon]", i)
		}
		result[i] = Coordinate{
			Lat: coord[0],
			Lon: coord[1],
		}
	}

	return result, nil
}

// StepWithCoordinates represents a route step with its decoded coordinates
type StepWithCoordinates struct {
	Step        models.OSRMStep
	Coordinates []Coordinate
}

// GetRouteCoordinates extracts all steps from an OSRM route and decodes their geometries
// Returns an ordered list of steps with their decoded coordinates
func (s *RouteService) GetRouteCoordinates(route *models.OSRMRoute) ([]StepWithCoordinates, error) {
	if route == nil {
		return nil, fmt.Errorf("route cannot be nil")
	}

	if len(route.Legs) == 0 {
		return nil, fmt.Errorf("route has no legs")
	}

	// Extract steps from the first leg (single origin-destination route)
	steps := route.Legs[0].Steps
	if len(steps) == 0 {
		return nil, fmt.Errorf("route has no steps")
	}

	// Decode geometry for each step
	result := make([]StepWithCoordinates, 0, len(steps))
	for _, step := range steps {
		// Decode the step's polyline geometry
		coords, err := s.DecodePolyline(step.Geometry)
		if err != nil {
			return nil, fmt.Errorf("failed to decode geometry for step '%s': %w", step.Name, err)
		}

		result = append(result, StepWithCoordinates{
			Step:        step,
			Coordinates: coords,
		})
	}

	return result, nil
}
