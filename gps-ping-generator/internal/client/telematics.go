package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"gps-ping-generator/internal/models"
)

// TelematicsClient handles communication with the vehicle telematics API
type TelematicsClient struct {
	baseURL   string
	authToken string
	client    *http.Client
}

// SubmissionResult represents the response from the telematics API
type SubmissionResult struct {
	Success bool
	Message string
	Count   int
	IDs     []int64
}

// telematicsResponse represents the JSON response structure from the API
type telematicsResponse struct {
	Message string  `json:"message"`
	Count   int     `json:"count"`
	IDs     []int64 `json:"ids"`
}

// NewTelematicsClient creates a new telematics API client
func NewTelematicsClient(baseURL, authToken string) *TelematicsClient {
	return &TelematicsClient{
		baseURL:   baseURL,
		authToken: authToken,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// SubmitPings submits an array of GPS pings to the telematics API
func (c *TelematicsClient) SubmitPings(pings []models.GPSPing) (*SubmissionResult, error) {
	// Marshal pings to JSON array format
	jsonData, err := json.Marshal(pings)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal pings to JSON: %w", err)
	}

	// Create POST request
	url := fmt.Sprintf("%s/api/gps", c.baseURL)
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create HTTP request: %w", err)
	}

	// Set Content-Type header to application/json
	req.Header.Set("Content-Type", "application/json")

	// Set Authorization header with Bearer token
	if c.authToken != "" {
		req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.authToken))
	}

	// Execute the request
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send HTTP request: %w", err)
	}
	defer resp.Body.Close()

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	// Handle HTTP error responses (4xx, 5xx)
	if resp.StatusCode >= 400 {
		log.Printf("Telematics API error - Status: %d, Response: %s", resp.StatusCode, string(body))
		return &SubmissionResult{
			Success: false,
			Message: fmt.Sprintf("HTTP %d: %s", resp.StatusCode, string(body)),
		}, fmt.Errorf("telematics API returned error status %d", resp.StatusCode)
	}

	// Parse success response with count and IDs
	var apiResponse telematicsResponse
	if err := json.Unmarshal(body, &apiResponse); err != nil {
		log.Printf("Failed to parse response body: %s", string(body))
		return &SubmissionResult{
			Success: false,
			Message: "Failed to parse API response",
		}, fmt.Errorf("failed to parse response JSON: %w", err)
	}

	// Return structured result with success status
	return &SubmissionResult{
		Success: true,
		Message: apiResponse.Message,
		Count:   apiResponse.Count,
		IDs:     apiResponse.IDs,
	}, nil
}
