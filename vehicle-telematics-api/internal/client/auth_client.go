package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// AuthClient handles communication with the fleet-auth-service
type AuthClient struct {
	baseURL    string
	httpClient *http.Client
}

// NewAuthClient creates a new authentication client
func NewAuthClient(baseURL string) *AuthClient {
	return &AuthClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// TokenValidationRequest represents a token validation request
type TokenValidationRequest struct {
	Token string `json:"token"`
}

// TokenValidationResponse represents a token validation response
type TokenValidationResponse struct {
	Valid   bool   `json:"valid"`
	UserID  string `json:"user_id,omitempty"`
	Role    string `json:"role,omitempty"`
	FleetID string `json:"fleet_id,omitempty"`
	Error   string `json:"error,omitempty"`
}

// ValidateToken validates a JWT token with the fleet-auth-service
func (c *AuthClient) ValidateToken(token string) (*TokenValidationResponse, error) {
	request := TokenValidationRequest{
		Token: token,
	}

	jsonData, err := json.Marshal(request)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	url := fmt.Sprintf("%s/api/auth/validate", c.baseURL)
	resp, err := c.httpClient.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to make request to auth service: %w", err)
	}
	defer resp.Body.Close()

	var response TokenValidationResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return &response, fmt.Errorf("auth service returned error: %s", response.Error)
	}

	return &response, nil
}
