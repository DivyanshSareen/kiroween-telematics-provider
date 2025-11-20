package config

import (
	"os"
	"testing"
	"time"
)

func TestLoad(t *testing.T) {
	tests := []struct {
		name        string
		envVars     map[string]string
		wantErr     bool
		errContains string
		validate    func(*testing.T, *Config)
	}{
		{
			name: "valid configuration with all values",
			envVars: map[string]string{
				"DATABASE_URL":          "postgres://user:pass@localhost:5432/testdb",
				"JWT_SECRET":            "test-secret-key",
				"PORT":                  "9090",
				"LOG_LEVEL":             "debug",
				"DB_MAX_CONNECTIONS":    "20",
				"DB_CONNECTION_TIMEOUT": "45",
			},
			wantErr: false,
			validate: func(t *testing.T, cfg *Config) {
				if cfg.DatabaseURL != "postgres://user:pass@localhost:5432/testdb" {
					t.Errorf("DatabaseURL = %v, want postgres://user:pass@localhost:5432/testdb", cfg.DatabaseURL)
				}
				if cfg.Port != "9090" {
					t.Errorf("Port = %v, want 9090", cfg.Port)
				}
				if cfg.LogLevel != "debug" {
					t.Errorf("LogLevel = %v, want debug", cfg.LogLevel)
				}
				if cfg.DBMaxConnections != 20 {
					t.Errorf("DBMaxConnections = %v, want 20", cfg.DBMaxConnections)
				}
				if cfg.DBConnectionTimeout != 45*time.Second {
					t.Errorf("DBConnectionTimeout = %v, want 45s", cfg.DBConnectionTimeout)
				}
			},
		},
		{
			name: "valid configuration with defaults",
			envVars: map[string]string{
				"DATABASE_URL": "postgres://localhost/db",
				"JWT_SECRET":   "test-secret-key",
			},
			wantErr: false,
			validate: func(t *testing.T, cfg *Config) {
				if cfg.Port != "8080" {
					t.Errorf("Port = %v, want default 8080", cfg.Port)
				}
				if cfg.LogLevel != "info" {
					t.Errorf("LogLevel = %v, want default info", cfg.LogLevel)
				}
				if cfg.DBMaxConnections != 10 {
					t.Errorf("DBMaxConnections = %v, want default 10", cfg.DBMaxConnections)
				}
				if cfg.DBConnectionTimeout != 30*time.Second {
					t.Errorf("DBConnectionTimeout = %v, want default 30s", cfg.DBConnectionTimeout)
				}
			},
		},
		{
			name:        "missing DATABASE_URL",
			envVars:     map[string]string{},
			wantErr:     true,
			errContains: "DATABASE_URL is required",
		},
		{
			name: "invalid DB_MAX_CONNECTIONS falls back to default",
			envVars: map[string]string{
				"DATABASE_URL":       "postgres://localhost/db",
				"JWT_SECRET":         "test-secret-key",
				"DB_MAX_CONNECTIONS": "invalid",
			},
			wantErr: false,
			validate: func(t *testing.T, cfg *Config) {
				if cfg.DBMaxConnections != 10 {
					t.Errorf("DBMaxConnections = %v, want default 10", cfg.DBMaxConnections)
				}
			},
		},
		{
			name: "invalid DB_CONNECTION_TIMEOUT falls back to default",
			envVars: map[string]string{
				"DATABASE_URL":          "postgres://localhost/db",
				"JWT_SECRET":            "test-secret-key",
				"DB_CONNECTION_TIMEOUT": "notanumber",
			},
			wantErr: false,
			validate: func(t *testing.T, cfg *Config) {
				if cfg.DBConnectionTimeout != 30*time.Second {
					t.Errorf("DBConnectionTimeout = %v, want default 30s", cfg.DBConnectionTimeout)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Clear all environment variables before each test
			clearEnv()

			// Set test environment variables
			for key, value := range tt.envVars {
				os.Setenv(key, value)
			}

			// Clean up after test
			defer clearEnv()

			cfg, err := Load()

			if tt.wantErr {
				if err == nil {
					t.Errorf("Load() error = nil, wantErr %v", tt.wantErr)
					return
				}
				if tt.errContains != "" && !contains(err.Error(), tt.errContains) {
					t.Errorf("Load() error = %v, want error containing %v", err, tt.errContains)
				}
				return
			}

			if err != nil {
				t.Errorf("Load() unexpected error = %v", err)
				return
			}

			if cfg == nil {
				t.Fatal("Load() returned nil config")
			}

			if tt.validate != nil {
				tt.validate(t, cfg)
			}
		})
	}
}

func TestGetEnv(t *testing.T) {
	tests := []struct {
		name         string
		key          string
		defaultValue string
		envValue     string
		want         string
	}{
		{
			name:         "returns env value when set",
			key:          "TEST_KEY",
			defaultValue: "default",
			envValue:     "from_env",
			want:         "from_env",
		},
		{
			name:         "returns default when env not set",
			key:          "MISSING_KEY",
			defaultValue: "default",
			envValue:     "",
			want:         "default",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.envValue != "" {
				os.Setenv(tt.key, tt.envValue)
				defer os.Unsetenv(tt.key)
			}

			got := getEnv(tt.key, tt.defaultValue)
			if got != tt.want {
				t.Errorf("getEnv() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGetEnvAsInt(t *testing.T) {
	tests := []struct {
		name         string
		key          string
		defaultValue int
		envValue     string
		want         int
	}{
		{
			name:         "parses valid integer",
			key:          "TEST_INT",
			defaultValue: 10,
			envValue:     "42",
			want:         42,
		},
		{
			name:         "returns default for invalid integer",
			key:          "TEST_INT",
			defaultValue: 10,
			envValue:     "invalid",
			want:         10,
		},
		{
			name:         "returns default when not set",
			key:          "MISSING_INT",
			defaultValue: 10,
			envValue:     "",
			want:         10,
		},
		{
			name:         "handles zero value",
			key:          "TEST_INT",
			defaultValue: 10,
			envValue:     "0",
			want:         0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.envValue != "" {
				os.Setenv(tt.key, tt.envValue)
				defer os.Unsetenv(tt.key)
			}

			got := getEnvAsInt(tt.key, tt.defaultValue)
			if got != tt.want {
				t.Errorf("getEnvAsInt() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGetEnvAsDuration(t *testing.T) {
	tests := []struct {
		name         string
		key          string
		defaultValue time.Duration
		envValue     string
		want         time.Duration
	}{
		{
			name:         "parses valid duration in seconds",
			key:          "TEST_DURATION",
			defaultValue: 30 * time.Second,
			envValue:     "60",
			want:         60 * time.Second,
		},
		{
			name:         "returns default for invalid duration",
			key:          "TEST_DURATION",
			defaultValue: 30 * time.Second,
			envValue:     "invalid",
			want:         30 * time.Second,
		},
		{
			name:         "returns default when not set",
			key:          "MISSING_DURATION",
			defaultValue: 30 * time.Second,
			envValue:     "",
			want:         30 * time.Second,
		},
		{
			name:         "handles zero value",
			key:          "TEST_DURATION",
			defaultValue: 30 * time.Second,
			envValue:     "0",
			want:         0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.envValue != "" {
				os.Setenv(tt.key, tt.envValue)
				defer os.Unsetenv(tt.key)
			}

			got := getEnvAsDuration(tt.key, tt.defaultValue)
			if got != tt.want {
				t.Errorf("getEnvAsDuration() = %v, want %v", got, tt.want)
			}
		})
	}
}

// Helper functions

func clearEnv() {
	os.Unsetenv("DATABASE_URL")
	os.Unsetenv("JWT_SECRET")
	os.Unsetenv("PORT")
	os.Unsetenv("LOG_LEVEL")
	os.Unsetenv("DB_MAX_CONNECTIONS")
	os.Unsetenv("DB_CONNECTION_TIMEOUT")
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && stringContains(s, substr))
}

func stringContains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
