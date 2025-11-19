package util

import (
	"database/sql"
	"testing"

	"fleet-dashboard-api/internal/models"
)

func TestParseLineString(t *testing.T) {
	tests := []struct {
		name        string
		wkt         sql.NullString
		want        []models.Coordinate
		wantErr     bool
		expectedErr error
	}{
		{
			name: "valid linestring with multiple points",
			wkt:  sql.NullString{String: "LINESTRING(-74.006 40.7128, -73.9851 40.7589, -73.968 40.785)", Valid: true},
			want: []models.Coordinate{
				{Latitude: 40.7128, Longitude: -74.006},
				{Latitude: 40.7589, Longitude: -73.9851},
				{Latitude: 40.785, Longitude: -73.968},
			},
			wantErr: false,
		},
		{
			name: "valid linestring with single point",
			wkt:  sql.NullString{String: "LINESTRING(-74.006 40.7128)", Valid: true},
			want: []models.Coordinate{
				{Latitude: 40.7128, Longitude: -74.006},
			},
			wantErr: false,
		},
		{
			name:    "valid linestring with two points",
			wkt:     sql.NullString{String: "LINESTRING(0 0, 1 1)", Valid: true},
			want:    []models.Coordinate{{Latitude: 0, Longitude: 0}, {Latitude: 1, Longitude: 1}},
			wantErr: false,
		},
		{
			name:    "empty linestring",
			wkt:     sql.NullString{String: "LINESTRING()", Valid: true},
			want:    []models.Coordinate{},
			wantErr: false,
		},
		{
			name:        "null geometry",
			wkt:         sql.NullString{Valid: false},
			want:        nil,
			wantErr:     true,
			expectedErr: ErrNullGeometry,
		},
		{
			name:        "empty string",
			wkt:         sql.NullString{String: "", Valid: true},
			want:        nil,
			wantErr:     true,
			expectedErr: ErrNullGeometry,
		},
		{
			name:        "invalid prefix",
			wkt:         sql.NullString{String: "POINT(-74.006 40.7128)", Valid: true},
			want:        nil,
			wantErr:     true,
			expectedErr: ErrInvalidWKT,
		},
		{
			name:        "missing closing parenthesis",
			wkt:         sql.NullString{String: "LINESTRING(-74.006 40.7128", Valid: true},
			want:        nil,
			wantErr:     true,
			expectedErr: ErrInvalidWKT,
		},
		{
			name:        "invalid coordinate format - single value",
			wkt:         sql.NullString{String: "LINESTRING(-74.006)", Valid: true},
			want:        nil,
			wantErr:     true,
			expectedErr: ErrInvalidCoordinate,
		},
		{
			name:        "invalid coordinate format - three values",
			wkt:         sql.NullString{String: "LINESTRING(-74.006 40.7128 100)", Valid: true},
			want:        nil,
			wantErr:     true,
			expectedErr: ErrInvalidCoordinate,
		},
		{
			name:        "invalid longitude value",
			wkt:         sql.NullString{String: "LINESTRING(invalid 40.7128)", Valid: true},
			want:        nil,
			wantErr:     true,
			expectedErr: ErrInvalidCoordinate,
		},
		{
			name:        "invalid latitude value",
			wkt:         sql.NullString{String: "LINESTRING(-74.006 invalid)", Valid: true},
			want:        nil,
			wantErr:     true,
			expectedErr: ErrInvalidCoordinate,
		},
		{
			name: "linestring with extra whitespace",
			wkt:  sql.NullString{String: "LINESTRING(  -74.006   40.7128  ,  -73.9851   40.7589  )", Valid: true},
			want: []models.Coordinate{
				{Latitude: 40.7128, Longitude: -74.006},
				{Latitude: 40.7589, Longitude: -73.9851},
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseLineString(tt.wkt)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseLineString() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantErr && tt.expectedErr != nil {
				if !isErrorType(err, tt.expectedErr) {
					t.Errorf("ParseLineString() error = %v, expectedErr %v", err, tt.expectedErr)
				}
				return
			}

			if !tt.wantErr {
				if len(got) != len(tt.want) {
					t.Errorf("ParseLineString() got %d coordinates, want %d", len(got), len(tt.want))
					return
				}

				for i := range got {
					if !coordinatesEqual(got[i], tt.want[i]) {
						t.Errorf("ParseLineString() coordinate[%d] = %v, want %v", i, got[i], tt.want[i])
					}
				}
			}
		})
	}
}

func TestParsePoint(t *testing.T) {
	tests := []struct {
		name        string
		wkt         sql.NullString
		want        *models.Coordinate
		wantErr     bool
		expectedErr error
	}{
		{
			name:    "valid point",
			wkt:     sql.NullString{String: "POINT(-74.006 40.7128)", Valid: true},
			want:    &models.Coordinate{Latitude: 40.7128, Longitude: -74.006},
			wantErr: false,
		},
		{
			name:    "valid point with zero coordinates",
			wkt:     sql.NullString{String: "POINT(0 0)", Valid: true},
			want:    &models.Coordinate{Latitude: 0, Longitude: 0},
			wantErr: false,
		},
		{
			name:    "valid point with positive coordinates",
			wkt:     sql.NullString{String: "POINT(151.2093 -33.8688)", Valid: true},
			want:    &models.Coordinate{Latitude: -33.8688, Longitude: 151.2093},
			wantErr: false,
		},
		{
			name:        "null geometry",
			wkt:         sql.NullString{Valid: false},
			want:        nil,
			wantErr:     true,
			expectedErr: ErrNullGeometry,
		},
		{
			name:        "empty string",
			wkt:         sql.NullString{String: "", Valid: true},
			want:        nil,
			wantErr:     true,
			expectedErr: ErrNullGeometry,
		},
		{
			name:        "invalid prefix",
			wkt:         sql.NullString{String: "LINESTRING(-74.006 40.7128)", Valid: true},
			want:        nil,
			wantErr:     true,
			expectedErr: ErrInvalidWKT,
		},
		{
			name:        "missing closing parenthesis",
			wkt:         sql.NullString{String: "POINT(-74.006 40.7128", Valid: true},
			want:        nil,
			wantErr:     true,
			expectedErr: ErrInvalidWKT,
		},
		{
			name:        "empty point",
			wkt:         sql.NullString{String: "POINT()", Valid: true},
			want:        nil,
			wantErr:     true,
			expectedErr: ErrInvalidCoordinate,
		},
		{
			name:        "invalid coordinate format - single value",
			wkt:         sql.NullString{String: "POINT(-74.006)", Valid: true},
			want:        nil,
			wantErr:     true,
			expectedErr: ErrInvalidCoordinate,
		},
		{
			name:        "invalid coordinate format - three values",
			wkt:         sql.NullString{String: "POINT(-74.006 40.7128 100)", Valid: true},
			want:        nil,
			wantErr:     true,
			expectedErr: ErrInvalidCoordinate,
		},
		{
			name:        "invalid longitude value",
			wkt:         sql.NullString{String: "POINT(invalid 40.7128)", Valid: true},
			want:        nil,
			wantErr:     true,
			expectedErr: ErrInvalidCoordinate,
		},
		{
			name:        "invalid latitude value",
			wkt:         sql.NullString{String: "POINT(-74.006 invalid)", Valid: true},
			want:        nil,
			wantErr:     true,
			expectedErr: ErrInvalidCoordinate,
		},
		{
			name:    "point with extra whitespace",
			wkt:     sql.NullString{String: "POINT(  -74.006   40.7128  )", Valid: true},
			want:    &models.Coordinate{Latitude: 40.7128, Longitude: -74.006},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParsePoint(tt.wkt)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParsePoint() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantErr && tt.expectedErr != nil {
				if !isErrorType(err, tt.expectedErr) {
					t.Errorf("ParsePoint() error = %v, expectedErr %v", err, tt.expectedErr)
				}
				return
			}

			if !tt.wantErr {
				if got == nil && tt.want != nil {
					t.Errorf("ParsePoint() got nil, want %v", tt.want)
					return
				}
				if got != nil && tt.want == nil {
					t.Errorf("ParsePoint() got %v, want nil", got)
					return
				}
				if got != nil && tt.want != nil && !coordinatesEqual(*got, *tt.want) {
					t.Errorf("ParsePoint() = %v, want %v", got, tt.want)
				}
			}
		})
	}
}

func TestExtractPointCoordinates(t *testing.T) {
	tests := []struct {
		name string
		lat  sql.NullFloat64
		lon  sql.NullFloat64
		want *models.Coordinate
	}{
		{
			name: "valid coordinates",
			lat:  sql.NullFloat64{Float64: 40.7128, Valid: true},
			lon:  sql.NullFloat64{Float64: -74.006, Valid: true},
			want: &models.Coordinate{Latitude: 40.7128, Longitude: -74.006},
		},
		{
			name: "zero coordinates",
			lat:  sql.NullFloat64{Float64: 0, Valid: true},
			lon:  sql.NullFloat64{Float64: 0, Valid: true},
			want: &models.Coordinate{Latitude: 0, Longitude: 0},
		},
		{
			name: "null latitude",
			lat:  sql.NullFloat64{Valid: false},
			lon:  sql.NullFloat64{Float64: -74.006, Valid: true},
			want: nil,
		},
		{
			name: "null longitude",
			lat:  sql.NullFloat64{Float64: 40.7128, Valid: true},
			lon:  sql.NullFloat64{Valid: false},
			want: nil,
		},
		{
			name: "both null",
			lat:  sql.NullFloat64{Valid: false},
			lon:  sql.NullFloat64{Valid: false},
			want: nil,
		},
		{
			name: "negative coordinates",
			lat:  sql.NullFloat64{Float64: -33.8688, Valid: true},
			lon:  sql.NullFloat64{Float64: 151.2093, Valid: true},
			want: &models.Coordinate{Latitude: -33.8688, Longitude: 151.2093},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ExtractPointCoordinates(tt.lat, tt.lon)
			if got == nil && tt.want != nil {
				t.Errorf("ExtractPointCoordinates() got nil, want %v", tt.want)
				return
			}
			if got != nil && tt.want == nil {
				t.Errorf("ExtractPointCoordinates() got %v, want nil", got)
				return
			}
			if got != nil && tt.want != nil && !coordinatesEqual(*got, *tt.want) {
				t.Errorf("ExtractPointCoordinates() = %v, want %v", got, tt.want)
			}
		})
	}
}

// Helper functions

func coordinatesEqual(a, b models.Coordinate) bool {
	const epsilon = 1e-9
	return abs(a.Latitude-b.Latitude) < epsilon && abs(a.Longitude-b.Longitude) < epsilon
}

func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}

func isErrorType(err, target error) bool {
	if err == nil || target == nil {
		return err == target
	}
	// Check if err wraps target
	return err == target || (err.Error() != "" && containsError(err, target))
}

func containsError(err, target error) bool {
	if err == target {
		return true
	}
	// Simple string contains check for wrapped errors
	return err.Error() == target.Error() ||
		(len(err.Error()) > len(target.Error()) &&
			err.Error()[:len(target.Error())] == target.Error())
}
