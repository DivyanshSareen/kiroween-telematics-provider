package util

import (
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"fleet-dashboard-api/internal/models"
)

var (
	// ErrInvalidWKT is returned when WKT format is invalid
	ErrInvalidWKT = errors.New("invalid WKT format")
	// ErrNullGeometry is returned when geometry is null
	ErrNullGeometry = errors.New("geometry is null")
	// ErrInvalidCoordinate is returned when coordinate parsing fails
	ErrInvalidCoordinate = errors.New("invalid coordinate format")
)

// ParseLineString parses a PostGIS LINESTRING WKT string into an array of Coordinate objects.
// Expected format: "LINESTRING(lon1 lat1, lon2 lat2, ...)"
// Returns an error if the WKT format is invalid or coordinates cannot be parsed.
func ParseLineString(wkt sql.NullString) ([]models.Coordinate, error) {
	// Handle null geometry
	if !wkt.Valid || wkt.String == "" {
		return nil, ErrNullGeometry
	}

	wktStr := strings.TrimSpace(wkt.String)

	// Validate LINESTRING prefix
	if !strings.HasPrefix(wktStr, "LINESTRING(") {
		return nil, fmt.Errorf("%w: expected LINESTRING prefix", ErrInvalidWKT)
	}

	if !strings.HasSuffix(wktStr, ")") {
		return nil, fmt.Errorf("%w: expected closing parenthesis", ErrInvalidWKT)
	}

	// Extract coordinate string between parentheses
	// Remove "LINESTRING(" prefix and ")" suffix
	coordStr := wktStr[11 : len(wktStr)-1]
	coordStr = strings.TrimSpace(coordStr)

	if coordStr == "" {
		return []models.Coordinate{}, nil
	}

	// Split by comma to get individual coordinate pairs
	pairs := strings.Split(coordStr, ",")
	coordinates := make([]models.Coordinate, 0, len(pairs))

	for i, pair := range pairs {
		pair = strings.TrimSpace(pair)
		if pair == "" {
			continue
		}

		// Split by space to get longitude and latitude
		parts := strings.Fields(pair)
		if len(parts) != 2 {
			return nil, fmt.Errorf("%w: coordinate pair %d has %d parts, expected 2", ErrInvalidCoordinate, i, len(parts))
		}

		// Parse longitude (first value in WKT)
		lon, err := strconv.ParseFloat(parts[0], 64)
		if err != nil {
			return nil, fmt.Errorf("%w: failed to parse longitude at position %d: %v", ErrInvalidCoordinate, i, err)
		}

		// Parse latitude (second value in WKT)
		lat, err := strconv.ParseFloat(parts[1], 64)
		if err != nil {
			return nil, fmt.Errorf("%w: failed to parse latitude at position %d: %v", ErrInvalidCoordinate, i, err)
		}

		coordinates = append(coordinates, models.Coordinate{
			Latitude:  lat,
			Longitude: lon,
		})
	}

	return coordinates, nil
}

// ParsePoint parses a PostGIS POINT WKT string into a Coordinate object.
// Expected format: "POINT(lon lat)"
// Returns an error if the WKT format is invalid or coordinates cannot be parsed.
func ParsePoint(wkt sql.NullString) (*models.Coordinate, error) {
	// Handle null geometry
	if !wkt.Valid || wkt.String == "" {
		return nil, ErrNullGeometry
	}

	wktStr := strings.TrimSpace(wkt.String)

	// Validate POINT prefix
	if !strings.HasPrefix(wktStr, "POINT(") {
		return nil, fmt.Errorf("%w: expected POINT prefix", ErrInvalidWKT)
	}

	if !strings.HasSuffix(wktStr, ")") {
		return nil, fmt.Errorf("%w: expected closing parenthesis", ErrInvalidWKT)
	}

	// Extract coordinate string between parentheses
	// Remove "POINT(" prefix and ")" suffix
	coordStr := wktStr[6 : len(wktStr)-1]
	coordStr = strings.TrimSpace(coordStr)

	if coordStr == "" {
		return nil, fmt.Errorf("%w: empty POINT coordinates", ErrInvalidCoordinate)
	}

	// Split by space to get longitude and latitude
	parts := strings.Fields(coordStr)
	if len(parts) != 2 {
		return nil, fmt.Errorf("%w: POINT has %d parts, expected 2", ErrInvalidCoordinate, len(parts))
	}

	// Parse longitude (first value in WKT)
	lon, err := strconv.ParseFloat(parts[0], 64)
	if err != nil {
		return nil, fmt.Errorf("%w: failed to parse longitude: %v", ErrInvalidCoordinate, err)
	}

	// Parse latitude (second value in WKT)
	lat, err := strconv.ParseFloat(parts[1], 64)
	if err != nil {
		return nil, fmt.Errorf("%w: failed to parse latitude: %v", ErrInvalidCoordinate, err)
	}

	return &models.Coordinate{
		Latitude:  lat,
		Longitude: lon,
	}, nil
}

// ExtractPointCoordinates extracts latitude and longitude from separate nullable float64 values.
// This is useful when coordinates are stored as separate columns rather than PostGIS geometry.
// Returns nil if either latitude or longitude is null.
func ExtractPointCoordinates(lat, lon sql.NullFloat64) *models.Coordinate {
	if !lat.Valid || !lon.Valid {
		return nil
	}

	return &models.Coordinate{
		Latitude:  lat.Float64,
		Longitude: lon.Float64,
	}
}
