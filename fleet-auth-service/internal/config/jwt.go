package config

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"time"
)

// JWTConfig holds JWT-specific configuration
type JWTConfig struct {
	Secret        string
	AccessExpiry  time.Duration
	RefreshExpiry time.Duration
	Issuer        string
	Audience      string
}

// NewJWTConfig creates a new JWT configuration from the main config
func (c *Config) NewJWTConfig() *JWTConfig {
	return &JWTConfig{
		Secret:        c.JWTSecret,
		AccessExpiry:  c.AccessTokenExpiry,
		RefreshExpiry: c.RefreshTokenExpiry,
		Issuer:        "fleet-auth-service",
		Audience:      "fleet-management-platform",
	}
}

// GenerateSecureSecret generates a cryptographically secure JWT secret
func GenerateSecureSecret() (string, error) {
	// Generate 32 random bytes
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", fmt.Errorf("failed to generate random bytes: %w", err)
	}

	// Encode to base64 for use as string
	return base64.URLEncoding.EncodeToString(bytes), nil
}

// ValidateJWTSecret validates that the JWT secret meets security requirements
func ValidateJWTSecret(secret string) error {
	if len(secret) < 32 {
		return fmt.Errorf("JWT secret must be at least 32 characters long")
	}

	// Check if it's the default placeholder value
	if secret == "your-jwt-secret" || secret == "your-jwt-secret-key-minimum-32-characters" {
		return fmt.Errorf("JWT secret must be changed from default value")
	}

	return nil
}

// GetTokenExpiries returns human-readable token expiry information
func (j *JWTConfig) GetTokenExpiries() map[string]string {
	return map[string]string{
		"access_token":  j.AccessExpiry.String(),
		"refresh_token": j.RefreshExpiry.String(),
	}
}
