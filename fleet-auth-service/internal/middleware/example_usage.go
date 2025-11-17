package middleware

import (
	"fleet-auth-service/internal/models"
	"fleet-auth-service/internal/service"
	"fmt"
	"net/http"
)

// ExampleUsage demonstrates how to use the authentication middleware
func ExampleUsage(authService service.AuthService, auditService service.AuditService) {
	// Create middleware instance
	authMiddleware := NewAuthMiddleware(authService, auditService)

	// Example 1: Protect an endpoint with JWT validation only
	protectedHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Extract user context
		userContext, err := authMiddleware.ExtractUserContext(r)
		if err != nil {
			http.Error(w, "User context not found", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Hello " + userContext.UserID))
	})

	// Apply JWT validation middleware
	http.Handle("/protected", authMiddleware.ValidateJWT(protectedHandler))

	// Example 2: Protect an endpoint for fleet managers only
	fleetManagerHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// This handler will only be reached by authenticated fleet managers
		userID, _ := GetUserID(r)
		fleetID, _ := GetFleetID(r)

		w.WriteHeader(http.StatusOK)
		w.Write([]byte(fmt.Sprintf("Fleet Manager %s from fleet %d", userID, fleetID)))
	})

	// Apply JWT validation + fleet manager role requirement
	http.Handle("/fleet-manager", ChainFleetManagerMiddleware(authMiddleware)(fleetManagerHandler))

	// Example 3: Protect an endpoint for drivers only
	driverHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// This handler will only be reached by authenticated drivers
		userID, _ := GetUserID(r)
		fleetID, _ := GetFleetID(r)

		w.WriteHeader(http.StatusOK)
		w.Write([]byte(fmt.Sprintf("Driver %s from fleet %d", userID, fleetID)))
	})

	// Apply JWT validation + driver role requirement
	http.Handle("/driver", ChainDriverMiddleware(authMiddleware)(driverHandler))

	// Example 4: Protect an endpoint that accepts both roles
	anyRoleHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID, _ := GetUserID(r)
		role, _ := GetUserRole(r)

		w.WriteHeader(http.StatusOK)
		w.Write([]byte("User " + userID + " with role " + string(role)))
	})

	// Apply JWT validation + accept any valid role
	anyRoleMiddleware := authMiddleware.RequireAnyRole(models.RoleFleetManager, models.RoleDriver)
	http.Handle("/any-role", authMiddleware.ValidateJWT(anyRoleMiddleware(anyRoleHandler)))
}
