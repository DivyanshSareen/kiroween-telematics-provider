package service

import (
	"fleet-auth-service/internal/client"
	"fleet-auth-service/internal/config"
)

// Services holds all service instances
type Services struct {
	Auth           AuthService
	UserManagement UserManagementService
	Audit          AuditService
}

// NewServices creates and initializes all services
func NewServices(supabaseClient *client.SupabaseClient, config *config.Config) *Services {
	// Create audit service first as it's a dependency for auth service
	auditService := NewAuditService()

	// Create auth service
	authService := NewAuthService(supabaseClient, config, auditService)

	return &Services{
		Auth:  authService,
		Audit: auditService,
		// UserManagement will be implemented in a later task
	}
}
