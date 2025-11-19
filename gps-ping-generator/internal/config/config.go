package config

import (
	"flag"
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

const (
	// DefaultTelematicsURL is the default URL for the telematics API
	DefaultTelematicsURL = "http://localhost:8080"
)

// Config holds the configuration for the GPS ping generator
type Config struct {
	VehicleID     string
	UserID        string
	StartLat      float64
	StartLon      float64
	EndLat        float64
	EndLon        float64
	TelematicsURL string
	AuthToken     string
}

// ParseFlags parses command-line flags and returns a Config
func ParseFlags() (*Config, error) {
	// Load .env file if it exists
	_ = godotenv.Load()

	// Get default telematics URL from env or use default
	defaultURL := getEnv("TELEMATICS_URL", DefaultTelematicsURL)
	// Get auth token from env
	defaultAuthToken := getEnv("AUTH_TOKEN", "")

	config := &Config{}

	flag.StringVar(&config.VehicleID, "vehicle_id", "", "Vehicle ID (required, UUID or integer)")
	flag.StringVar(&config.UserID, "user_id", "", "User ID (required, UUID or integer)")
	flag.Float64Var(&config.StartLat, "start_lat", 0, "Starting latitude (required, -90 to 90)")
	flag.Float64Var(&config.StartLon, "start_lon", 0, "Starting longitude (required, -180 to 180)")
	flag.Float64Var(&config.EndLat, "end_lat", 0, "Ending latitude (required, -90 to 90)")
	flag.Float64Var(&config.EndLon, "end_lon", 0, "Ending longitude (required, -180 to 180)")
	flag.StringVar(&config.TelematicsURL, "telematics_url", defaultURL, "Telematics API URL")
	flag.StringVar(&config.AuthToken, "auth_token", defaultAuthToken, "Authentication token for user")

	flag.Parse()

	if err := config.Validate(); err != nil {
		return nil, err
	}

	return config, nil
}

// Validate checks if the configuration is valid
func (c *Config) Validate() error {
	// Validate vehicle ID
	if c.VehicleID == "" {
		return fmt.Errorf("vehicle_id is required")
	}

	// Validate user ID
	if c.UserID == "" {
		return fmt.Errorf("user_id is required")
	}

	// Validate start latitude
	if c.StartLat < -90 || c.StartLat > 90 {
		return fmt.Errorf("start_lat must be between -90 and 90, got: %f", c.StartLat)
	}

	// Validate start longitude
	if c.StartLon < -180 || c.StartLon > 180 {
		return fmt.Errorf("start_lon must be between -180 and 180, got: %f", c.StartLon)
	}

	// Validate end latitude
	if c.EndLat < -90 || c.EndLat > 90 {
		return fmt.Errorf("end_lat must be between -90 and 90, got: %f", c.EndLat)
	}

	// Validate end longitude
	if c.EndLon < -180 || c.EndLon > 180 {
		return fmt.Errorf("end_lon must be between -180 and 180, got: %f", c.EndLon)
	}

	// Validate auth token
	if c.AuthToken == "" {
		return fmt.Errorf("auth_token is required for user authentication")
	}

	return nil
}

// getEnv reads an environment variable or returns a default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
