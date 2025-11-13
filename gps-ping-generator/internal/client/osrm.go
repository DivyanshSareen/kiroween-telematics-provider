package client

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"gps-ping-generator/internal/models"
)

const (
	// OSRMBaseURL is the default OSRM API endpoint
	OSRMBaseURL = "https://router.project-osrm.org"
	// HTTPTimeout is the timeout for HTTP requests
	HTTPTimeout = 30 * time.Second
)

// OSRMClient handles communication with the OSRM API
type OSRMClient struct {
	baseURL string
	client  *http.Client
}

// NewOSRMClient creates a new OSRM client with default configuration
func NewOSRMClient() *OSRMClient {
	return &OSRMClient{
		baseURL: OSRMBaseURL,
		client: &http.Client{
			Timeout: HTTPTimeout,
		},
	}
}

// GetRoute fetches a route from OSRM API given start and end coordinates
func (c *OSRMClient) GetRoute(startLat, startLon, endLat, endLon float64) (*models.OSRMRoute, error) {
	// Construct the request URL
	// OSRM expects coordinates in lon,lat format
	url := fmt.Sprintf("%s/route/v1/driving/%f,%f;%f,%f?steps=true&alternatives=true&geometries=polyline",
		c.baseURL, startLon, startLat, endLon, endLat)

	log.Printf("Requesting route from OSRM: %s", url)

	// Make the HTTP GET request
	resp, err := c.client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to make OSRM request: %w", err)
	}
	defer resp.Body.Close()

	// Read the response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read OSRM response body: %w", err)
	}

	// Handle non-200 HTTP responses
	if resp.StatusCode != http.StatusOK {
		log.Printf("OSRM API returned non-200 status: %d, body: %s", resp.StatusCode, string(body))
		return nil, fmt.Errorf("OSRM API returned status %d: %s", resp.StatusCode, string(body))
	}

	// Parse JSON response
	var osrmResp models.OSRMResponse
	if err := json.Unmarshal(body, &osrmResp); err != nil {
		log.Printf("Failed to parse OSRM response: %s", string(body))
		return nil, fmt.Errorf("failed to parse OSRM JSON response: %w", err)
	}

	// Validate response
	if osrmResp.Code != "Ok" {
		return nil, fmt.Errorf("OSRM API returned error code: %s", osrmResp.Code)
	}

	if len(osrmResp.Routes) == 0 {
		return nil, fmt.Errorf("OSRM API returned no routes")
	}

	// Return the primary (first) route
	route := &osrmResp.Routes[0]
	log.Printf("Route fetched successfully: distance=%.2fm, duration=%.2fs, steps=%d",
		route.Distance, route.Duration, len(route.Legs[0].Steps))

	return route, nil
}
