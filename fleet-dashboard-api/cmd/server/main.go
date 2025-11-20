package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"fleet-dashboard-api/internal/config"
	"fleet-dashboard-api/internal/handler"
	"fleet-dashboard-api/internal/middleware"
	"fleet-dashboard-api/internal/repository"
	"fleet-dashboard-api/internal/service"

	"github.com/rs/cors"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	log.Printf("Starting Fleet Dashboard API in %s mode on port %s", cfg.Environment, cfg.Port)

	// Initialize database connection
	db, err := repository.NewDatabase(cfg.DatabaseURL, cfg.DBMaxConnections, cfg.DBConnectionTimeout)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	log.Println("Database connection established successfully")

	// Initialize repositories
	vehicleRepo := repository.NewVehicleRepository(db)
	tripRepo := repository.NewTripRepository(db)
	driverRepo := repository.NewDriverRepository(db)
	gpsRepo := repository.NewGPSRepository(db)

	// Initialize services
	vehicleService := service.NewVehicleService(vehicleRepo)
	tripService := service.NewTripService(tripRepo)
	driverService := service.NewDriverService(driverRepo)
	gpsService := service.NewGPSService(gpsRepo, driverRepo)

	// Initialize authentication middleware
	authMiddleware := middleware.NewAuthMiddleware(cfg.JWTSecret)

	// Initialize handlers
	healthHandler := handler.NewHealthHandler(db)
	vehicleHandler := handler.NewVehicleHandler(vehicleService)
	tripHandler := handler.NewTripHandler(tripService)
	driverHandler := handler.NewDriverHandler(driverService)
	gpsHandler := handler.NewGPSHandler(gpsService)

	// Create HTTP router
	mux := http.NewServeMux()

	// ============================================================================
	// API Routes - Fleet Dashboard Endpoints
	// ============================================================================
	// All endpoints except /health require fleet manager authentication via JWT
	// Authentication middleware validates JWT token and enforces fleet_manager role
	// Fleet data is automatically filtered by fleet_id from JWT claims
	// ============================================================================

	// Health check endpoint (no authentication required)
	// GET /health - Returns API health status and database connectivity
	mux.HandleFunc("/health", healthHandler.HandleHealth)

	// Debug endpoint to check JWT token claims (requires authentication)
	mux.Handle("/api/debug/token", authMiddleware.ValidateJWT(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userContext, err := authMiddleware.ExtractUserContext(r)
		if err != nil {
			http.Error(w, "Failed to extract user context", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(fmt.Sprintf(`{"user_id":"%s","role":"%s","fleet_id":%d}`, userContext.UserID, userContext.Role, userContext.FleetID)))
	})))

	// Driver endpoints (require fleet manager authentication)
	// GET /api/drivers - List all drivers with pagination
	// GET /api/drivers/{id} - Get detailed driver information
	// GET /api/drivers/{id}/gps-tracking - Get GPS tracking data for date range
	mux.Handle("/api/drivers", authMiddleware.ChainFleetManagerMiddleware(http.HandlerFunc(driverHandler.ListDrivers)))
	mux.Handle("/api/drivers/", authMiddleware.ChainFleetManagerMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Route to GPS tracking if path contains /gps-tracking
		if strings.Contains(r.URL.Path, "/gps-tracking") {
			gpsHandler.GetDriverGPSTracking(w, r)
		} else {
			driverHandler.GetDriverDetails(w, r)
		}
	})))

	// Vehicle endpoints (require fleet manager authentication)
	// GET /api/vehicles - List all vehicles with pagination
	// GET /api/vehicles/{id} - Get detailed vehicle information
	mux.Handle("/api/vehicles", authMiddleware.ChainFleetManagerMiddleware(http.HandlerFunc(vehicleHandler.HandleVehicleList)))
	mux.Handle("/api/vehicles/", authMiddleware.ChainFleetManagerMiddleware(http.HandlerFunc(vehicleHandler.HandleVehicleDetails)))

	// Trip endpoints (require fleet manager authentication)
	// GET /api/trips - List all trips with pagination (sorted by most recent)
	// GET /api/trips/{id} - Get detailed trip information including route
	mux.Handle("/api/trips", authMiddleware.ChainFleetManagerMiddleware(http.HandlerFunc(tripHandler.ListTrips)))
	mux.Handle("/api/trips/", authMiddleware.ChainFleetManagerMiddleware(http.HandlerFunc(tripHandler.GetTripDetails)))

	// Apply middleware chain (logging, CORS)
	handler := middleware.LoggingMiddleware(mux)

	// Setup CORS to allow all origins
	corsHandler := cors.New(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "OPTIONS", "PUT", "DELETE"},
		AllowedHeaders:   []string{"Authorization", "Content-Type"},
		AllowCredentials: true,
	}).Handler(handler)

	server := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      corsHandler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in a goroutine
	go func() {
		log.Printf("Server listening on :%s", cfg.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	// Wait for interrupt signal for graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	// Graceful shutdown with 30-second timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Printf("Server forced to shutdown: %v", err)
	}

	log.Println("Server stopped")
}
