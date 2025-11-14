package config

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"time"
)

// Config holds all configuration parameters for the Trip Insights Service
type Config struct {
	DatabaseURL               string
	TimeGapThresholdMinutes   int
	StationaryDistanceMeters  float64
	StationaryDurationMinutes int
	MinimumTripDistanceMeters float64
	BatchSize                 int
	ProcessingWindowMinutes   int
	ReprocessMode             bool
	ReprocessStartTime        *time.Time
	ReprocessEndTime          *time.Time
	LogLevel                  string
}

// LoadConfig loads configuration from environment variables and CLI flags with defaults
func LoadConfig() (*Config, error) {
	// Define CLI flags
	reprocessMode := flag.Bool("reprocess", false, "Enable reprocessing mode to regenerate trips")
	startTimeStr := flag.String("start-time", "", "Start time for reprocessing (RFC3339 format, e.g., 2024-01-01T00:00:00Z)")
	endTimeStr := flag.String("end-time", "", "End time for reprocessing (RFC3339 format, e.g., 2024-01-31T23:59:59Z)")

	// Parse CLI flags
	flag.Parse()

	config := &Config{
		DatabaseURL:               getEnv("DATABASE_URL", ""),
		TimeGapThresholdMinutes:   getEnvAsInt("TIME_GAP_THRESHOLD_MINUTES", 15),
		StationaryDistanceMeters:  getEnvAsFloat("STATIONARY_DISTANCE_METERS", 50.0),
		StationaryDurationMinutes: getEnvAsInt("STATIONARY_DURATION_MINUTES", 10),
		MinimumTripDistanceMeters: getEnvAsFloat("MINIMUM_TRIP_DISTANCE_METERS", 100.0),
		BatchSize:                 getEnvAsInt("BATCH_SIZE", 1000),
		ProcessingWindowMinutes:   getEnvAsInt("PROCESSING_WINDOW_MINUTES", 15),
		LogLevel:                  getEnv("LOG_LEVEL", "info"),
	}

	// CLI flags override environment variables for reprocessing
	if *reprocessMode {
		config.ReprocessMode = true
	} else {
		config.ReprocessMode = getEnvAsBool("REPROCESS_MODE", false)
	}

	// Parse reprocess start time from CLI flag or environment variable
	startTimeInput := *startTimeStr
	if startTimeInput == "" {
		startTimeInput = getEnv("REPROCESS_START_TIME", "")
	}
	if startTimeInput != "" {
		startTime, err := time.Parse(time.RFC3339, startTimeInput)
		if err != nil {
			return nil, fmt.Errorf("invalid start time format (use RFC3339, e.g., 2024-01-01T00:00:00Z): %w", err)
		}
		config.ReprocessStartTime = &startTime
	}

	// Parse reprocess end time from CLI flag or environment variable
	endTimeInput := *endTimeStr
	if endTimeInput == "" {
		endTimeInput = getEnv("REPROCESS_END_TIME", "")
	}
	if endTimeInput != "" {
		endTime, err := time.Parse(time.RFC3339, endTimeInput)
		if err != nil {
			return nil, fmt.Errorf("invalid end time format (use RFC3339, e.g., 2024-01-31T23:59:59Z): %w", err)
		}
		config.ReprocessEndTime = &endTime
	}

	if err := config.Validate(); err != nil {
		return nil, err
	}

	return config, nil
}

// Validate checks that all configuration parameters are valid
func (c *Config) Validate() error {
	if c.DatabaseURL == "" {
		return fmt.Errorf("DATABASE_URL is required")
	}

	if c.TimeGapThresholdMinutes <= 0 {
		return fmt.Errorf("TIME_GAP_THRESHOLD_MINUTES must be positive, got %d", c.TimeGapThresholdMinutes)
	}

	if c.StationaryDistanceMeters <= 0 {
		return fmt.Errorf("STATIONARY_DISTANCE_METERS must be positive, got %f", c.StationaryDistanceMeters)
	}

	if c.StationaryDurationMinutes <= 0 {
		return fmt.Errorf("STATIONARY_DURATION_MINUTES must be positive, got %d", c.StationaryDurationMinutes)
	}

	if c.MinimumTripDistanceMeters < 0 {
		return fmt.Errorf("MINIMUM_TRIP_DISTANCE_METERS must be non-negative, got %f", c.MinimumTripDistanceMeters)
	}

	if c.BatchSize <= 0 {
		return fmt.Errorf("BATCH_SIZE must be positive, got %d", c.BatchSize)
	}

	if c.ProcessingWindowMinutes < 0 {
		return fmt.Errorf("PROCESSING_WINDOW_MINUTES must be non-negative, got %d", c.ProcessingWindowMinutes)
	}

	return nil
}

// Helper functions to read environment variables with defaults
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	valueStr := os.Getenv(key)
	if valueStr == "" {
		return defaultValue
	}
	value, err := strconv.Atoi(valueStr)
	if err != nil {
		return defaultValue
	}
	return value
}

func getEnvAsFloat(key string, defaultValue float64) float64 {
	valueStr := os.Getenv(key)
	if valueStr == "" {
		return defaultValue
	}
	value, err := strconv.ParseFloat(valueStr, 64)
	if err != nil {
		return defaultValue
	}
	return value
}

func getEnvAsBool(key string, defaultValue bool) bool {
	valueStr := os.Getenv(key)
	if valueStr == "" {
		return defaultValue
	}
	value, err := strconv.ParseBool(valueStr)
	if err != nil {
		return defaultValue
	}
	return value
}
