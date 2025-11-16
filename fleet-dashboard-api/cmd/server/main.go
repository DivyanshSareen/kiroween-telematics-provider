package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"fleet-dashboard-api/internal/config"
	"fleet-dashboard-api/internal/handler"
	"fleet-dashboard-api/internal/middleware"
	"fleet-dashboard-api/internal/repository"
	"fleet-dashboard-api/internal/service"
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
	fleetRepo := repository.NewFleetRepository(db)
	vehicleRepo := repository.NewVehicleRepository(db)
	tripRepo := repository.NewTripRepository(db)
	driverRepo := repository.NewDriverRepository(db)

	// Initialize services
	fleetService := service.NewFleetService(fleetRepo)
	vehicleService := service.NewVehicleService(vehicleRepo)
	tripService := service.NewTripService(tripRepo)
	driverService := service.NewDriverService(driverRepo)

	// Initialize authentication middleware
	authMiddleware := middleware.NewAuthMiddleware(cfg.AuthServiceURL)

	// Initialize handlers
	healthHandler := handler.NewHealthHandler(db)
	fleetHandler := handler.NewFleetHandler(fleetService)
	vehicleHandler := handler.NewVehicleHandler(vehicleService)
	tripHandler := handler.NewTripHandler(tripService)
	driverHandler := handler.NewDriverHandler(driverService)

	// Create HTTP router
	mux := http.NewServeMux()

	// Register routes
	// Health check (no authentication required)
	mux.HandleFunc("/health", healthHandler.HandleHealth)

	// Protected Fleet endpoints (require fleet manager authentication)
	mux.Handle("/api/fleet/overview", authMiddleware.ChainFleetManagerMiddleware(http.HandlerFunc(fleetHandler.HandleFleetOverview)))

	// Protected Vehicle endpoints (require fleet manager authentication)
	mux.Handle("/api/vehicles", authMiddleware.ChainFleetManagerMiddleware(http.HandlerFunc(vehicleHandler.HandleVehicleList)))
	mux.Handle("/api/vehicles/", authMiddleware.ChainFleetManagerMiddleware(http.HandlerFunc(vehicleHandler.HandleVehicleDetails)))

	// Protected Trip endpoints (require fleet manager authentication)
	mux.Handle("/api/trips/analytics", authMiddleware.ChainFleetManagerMiddleware(http.HandlerFunc(tripHandler.HandleTripAnalytics)))
	mux.Handle("/api/trips/recent", authMiddleware.ChainFleetManagerMiddleware(http.HandlerFunc(tripHandler.HandleRecentTrips)))
	mux.Handle("/api/trips/", authMiddleware.ChainFleetManagerMiddleware(http.HandlerFunc(tripHandler.HandleTripDetails)))

	// Protected Driver endpoints (require fleet manager authentication)
	mux.Handle("/api/drivers/performance", authMiddleware.ChainFleetManagerMiddleware(http.HandlerFunc(driverHandler.HandleDriverPerformance)))

	// Apply middleware chain (logging, CORS)
	handler := middleware.LoggingMiddleware(mux)
	handler = middleware.CORSMiddleware(cfg.AllowedOrigins)(handler)

	server := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      handler,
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
