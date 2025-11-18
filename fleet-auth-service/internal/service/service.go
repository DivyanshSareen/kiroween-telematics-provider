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
	// Create audit service first as it's a dependency for other services
	auditService := NewAuditService(supabaseClient)

	// Create vehicle service with audit service dependency
	vehicleService := NewVehicleService(supabaseClient, auditService)

	// Create auth service
	authService := NewAuthService(supabaseClient, config, auditService, vehicleService)

	// Create user management service
	userManagementService := NewUserManagementService(supabaseClient, config, auditService, vehicleService)

	return &Services{
		Auth:           authService,
		UserManagement: userManagementService,
		Audit:          auditService,
	}
}
