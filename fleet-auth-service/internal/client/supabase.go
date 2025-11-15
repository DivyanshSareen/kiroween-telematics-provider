package client

import (
	"fleet-auth-service/internal/config"
	"fmt"

	"github.com/supabase-community/auth-go"
	"github.com/supabase-community/supabase-go"
)

// SupabaseClient wraps the Supabase client with additional functionality
type SupabaseClient struct {
	client     *supabase.Client
	authClient auth.Client
	config     *config.Config
}

// NewSupabaseClient creates a new Supabase client
func NewSupabaseClient(cfg *config.Config) (*SupabaseClient, error) {
	if cfg.SupabaseURL == "" || cfg.SupabaseServiceKey == "" {
		return nil, fmt.Errorf("supabase configuration is incomplete")
	}

	client, err := supabase.NewClient(cfg.SupabaseURL, cfg.SupabaseServiceKey, &supabase.ClientOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to create supabase client: %w", err)
	}

	authClient := auth.New(cfg.SupabaseURL, cfg.SupabaseServiceKey)

	return &SupabaseClient{
		client:     client,
		authClient: authClient,
		config:     cfg,
	}, nil
}

// Client returns the underlying Supabase client
func (sc *SupabaseClient) Client() *supabase.Client {
	return sc.client
}

// HealthCheck performs a basic health check on the Supabase connection
func (sc *SupabaseClient) HealthCheck() error {
	// For now, just check if the client was created successfully
	// In a real implementation, you might want to perform a simple query
	if sc.client == nil {
		return fmt.Errorf("supabase client is nil")
	}
	return nil
}

// GetConfig returns the configuration
func (sc *SupabaseClient) GetConfig() *config.Config {
	return sc.config
}

// Auth returns the auth client
func (sc *SupabaseClient) Auth() auth.Client {
	return sc.authClient
}
