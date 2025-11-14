package calculator

import (
	"fmt"
	"math"
	"strings"
)

// toRadians converts degrees to radians
func toRadians(degrees float64) float64 {
	return degrees * math.Pi / 180.0
}

// CalculateDistance calculates the distance between two GPS coordinates using the Haversine formula
// Returns distance in meters
func CalculateDistance(lat1, lon1, lat2, lon2 float64) float64 {
	const earthRadius = 6371000 // meters

	dLat := toRadians(lat2 - lat1)
	dLon := toRadians(lon2 - lon1)

	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(toRadians(lat1))*math.Cos(toRadians(lat2))*
			math.Sin(dLon/2)*math.Sin(dLon/2)

	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return earthRadius * c
}

// CalculateSpeed calculates speed from distance and time duration
// distanceMeters: distance in meters
// durationSeconds: time duration in seconds
// Returns speed in km/h
func CalculateSpeed(distanceMeters float64, durationSeconds float64) float64 {
	if durationSeconds == 0 {
		return 0
	}
	metersPerSecond := distanceMeters / durationSeconds
	return metersPerSecond * 3.6 // Convert to km/h
}

// Coordinate represents a geographic coordinate
type Coordinate struct {
	Latitude  float64
	Longitude float64
}

// FormatPointWKT formats a coordinate as PostGIS WKT POINT geometry
// Format: "POINT(lon lat)"
func FormatPointWKT(lat, lon float64) string {
	return fmt.Sprintf("POINT(%f %f)", lon, lat)
}

// FormatLineStringWKT formats an array of coordinates as PostGIS WKT LINESTRING geometry
// Format: "LINESTRING(lon1 lat1, lon2 lat2, ...)"
func FormatLineStringWKT(coordinates []Coordinate) string {
	if len(coordinates) == 0 {
		return ""
	}

	var points []string
	for _, coord := range coordinates {
		points = append(points, fmt.Sprintf("%f %f", coord.Longitude, coord.Latitude))
	}

	return fmt.Sprintf("LINESTRING(%s)", strings.Join(points, ", "))
}
