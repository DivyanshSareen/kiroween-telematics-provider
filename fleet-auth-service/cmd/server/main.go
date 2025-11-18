package main

import (
	"fleet-auth-service/internal/client"
	"fleet-auth-service/internal/config"
	"fleet-auth-service/internal/handler"
	"fleet-auth-service/internal/middleware"
	"fleet-auth-service/internal/models"
	"fleet-auth-service/internal/service"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gorilla/mux"
	"github.com/rs/cors"
)

func main() {
	// Load configuration
	cfg, err := config.Load()

	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Initialize Supabase client
	supabaseClient, err := client.NewSupabaseClient(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize Supabase client: %v", err)
	}

	// Perform health check
	if err := supabaseClient.HealthCheck(); err != nil {
		log.Printf("Warning: Supabase health check failed: %v", err)
	} else {
		log.Println("Supabase connection established successfully")
	}

	// Initialize services
	auditService := service.NewAuditService(supabaseClient)
	vehicleService := service.NewVehicleService(supabaseClient, auditService)
	authService := service.NewAuthService(supabaseClient, cfg, auditService, vehicleService)
	userManagementService := service.NewUserManagementService(supabaseClient, cfg, auditService, vehicleService)

	// Initialize handlers
	authHandler := handler.NewAuthHandler(authService)
	userManagementHandler := handler.NewUserManagementHandler(userManagementService)

	// Initialize middleware
	authMiddleware := middleware.NewAuthMiddleware(authService, auditService)

	// Initialize router
	router := mux.NewRouter()

	// Add basic health check endpoint
	router.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"healthy","service":"fleet-auth-service"}`))
	}).Methods("GET", "OPTIONS")

	// Add API version endpoint
	router.HandleFunc("/api/v1/status", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"running","version":"1.0.0","service":"fleet-auth-service"}`))
	}).Methods("GET", "OPTIONS")

	// Authentication routes (public)
	authRoutes := router.PathPrefix("/api/v1/auth").Subrouter()
	authRoutes.HandleFunc("/register/fleet-manager", authHandler.RegisterFleetManager).Methods("POST", "OPTIONS")
	authRoutes.HandleFunc("/register/driver", authHandler.RegisterDriver).Methods("POST", "OPTIONS")
	authRoutes.HandleFunc("/login", authHandler.Login).Methods("POST", "OPTIONS")
	authRoutes.HandleFunc("/refresh", authHandler.RefreshToken).Methods("POST", "OPTIONS")

	// User management routes (protected - require fleet manager role)
	userRoutes := router.PathPrefix("/api/v1/users").Subrouter()
	// Apply middleware in correct order: first validate JWT, then check role
	userRoutes.Use(authMiddleware.ValidateJWT)
	userRoutes.Use(authMiddleware.RequireRole(models.RoleFleetManager))
	userRoutes.HandleFunc("/drivers", userManagementHandler.CreateDriverAccount).Methods("POST", "OPTIONS")

	corsHandler := cors.New(cors.Options{
		AllowedOrigins:   []string{"*"}, // allow all origins
		AllowedMethods:   []string{"GET", "POST", "OPTIONS", "PUT", "DELETE"},
		AllowedHeaders:   []string{"Authorization", "Content-Type"},
		AllowCredentials: true,
	}).Handler(router)

	// Create HTTP server
	server := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      corsHandler, // use corsHandler here, not router directly
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in a goroutine
	go func() {
		log.Printf("Fleet Authentication Service starting on port %s", cfg.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	// Graceful shutdown would be implemented here
	// For now, just exit
	fmt.Println("Fleet Authentication Service stopped")
}
