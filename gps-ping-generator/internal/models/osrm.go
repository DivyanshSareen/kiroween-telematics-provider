package models

// OSRMResponse represents the top-level response from the OSRM API
type OSRMResponse struct {
	Code   string      `json:"code"`
	Routes []OSRMRoute `json:"routes"`
}

// OSRMRoute represents a single route option from OSRM
type OSRMRoute struct {
	Distance float64   `json:"distance"` // Total distance in meters
	Duration float64   `json:"duration"` // Total duration in seconds
	Geometry string    `json:"geometry"` // Encoded polyline
	Legs     []OSRMLeg `json:"legs"`
}

// OSRMLeg represents a leg of the route (between waypoints)
type OSRMLeg struct {
	Steps []OSRMStep `json:"steps"`
}

// OSRMStep represents a single step/segment in the route
type OSRMStep struct {
	Distance float64 `json:"distance"` // Step distance in meters
	Duration float64 `json:"duration"` // Step duration in seconds
	Geometry string  `json:"geometry"` // Encoded polyline for this step
	Name     string  `json:"name"`     // Street name
}
