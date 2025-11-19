package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"trip-insights-service/internal/calculator"
	"trip-insights-service/internal/config"
	"trip-insights-service/internal/handler"
	"trip-insights-service/internal/logger"
	"trip-insights-service/internal/repository"
	"trip-insights-service/internal/service"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
)

func main() {
	// Load .env file if it exists
	_ = godotenv.Load()

	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load configuration: %v\n", err)
		os.Exit(1)
	}

	// Set up logger
	logLevel := logger.ParseLogLevel(cfg.LogLevel)
	appLogger := logger.NewLogger(logLevel, os.Stdout)

	appLogger.Info("Trip Insights Service HTTP Server starting", map[string]interface{}{
		"port": getPort(),
	})

	// Initialize database
	db, err := repository.NewDatabase(repository.DatabaseConfig{
		URL:             cfg.DatabaseURL,
		MaxOpenConns:    25,
		MaxIdleConns:    5,
		ConnMaxLifetime: 5 * time.Minute,
	})
	if err != nil {
		appLogger.Error("Failed to connect to database", err, nil)
		os.Exit(2)
	}
	defer db.Close()
	appLogger.Info("Database connection established", nil)

	// Initialize repositories
	pingRepo := repository.NewGPSPingRepository(db)
	tripRepo := repository.NewTripRepository(db)

	// Initialize services
	metricsCalc := calculator.NewTripMetricsCalculator(cfg.StationaryDistanceMeters)
	tripDetector := service.NewTripDetector(cfg)
	tripBuilder := service.NewTripBuilder(tripRepo, pingRepo, metricsCalc, db, appLogger)

	// Initialize handler
	tripHandler := handler.NewTripHandler(cfg, pingRepo, tripRepo, tripDetector, tripBuilder, appLogger)

	// Set up router
	router := mux.NewRouter()

	// Add CORS middleware
	router.Use(corsMiddleware)

	// Health check endpoint
	router.HandleFunc("/health", tripHandler.HealthCheck).Methods("GET", "OPTIONS")

	// Trip processing endpoint
	router.HandleFunc("/api/v1/trips/process", tripHandler.TriggerProcessing).Methods("POST", "OPTIONS")

	// Reprocess endpoint
	router.HandleFunc("/api/v1/trips/reprocess", tripHandler.Reprocess).Methods("POST", "OPTIONS")

	// Create HTTP server
	port := getPort()
	server := &http.Server{
		Addr:         ":" + port,
		Handler:      router,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in goroutine
	go func() {
		appLogger.Info("Server listening", map[string]interface{}{
			"port": port,
		})
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	appLogger.Info("Shutting down server...", nil)
	fmt.Println("Trip Insights Service stopped")
}

// getPort returns the port from environment or default
func getPort() string {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8082"
	}
	return port
}

// corsMiddleware adds CORS headers
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "*")
		w.Header().Set("Access-Control-Max-Age", "86400")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}
