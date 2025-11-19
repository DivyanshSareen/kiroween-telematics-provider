package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"gps-ping-generator/internal/client"
	"gps-ping-generator/internal/config"
	"gps-ping-generator/internal/service"
)

func main() {
	// Set up logging format
	log.SetFlags(log.LstdFlags | log.Lshortfile)

	// Parse and validate CLI arguments
	cfg, err := config.ParseFlags()
	if err != nil {
		log.Printf("Configuration error: %v", err)
		fmt.Fprintf(os.Stderr, "\nUsage:\n")
		fmt.Fprintf(os.Stderr, "  -vehicle_id string  Vehicle ID (required, UUID or integer)\n")
		fmt.Fprintf(os.Stderr, "  -user_id string     User ID (required, UUID or integer)\n")
		fmt.Fprintf(os.Stderr, "  -start_lat float    Starting latitude (required, -90 to 90)\n")
		fmt.Fprintf(os.Stderr, "  -start_lon float    Starting longitude (required, -180 to 180)\n")
		fmt.Fprintf(os.Stderr, "  -end_lat float      Ending latitude (required, -90 to 90)\n")
		fmt.Fprintf(os.Stderr, "  -end_lon float      Ending longitude (required, -180 to 180)\n")
		fmt.Fprintf(os.Stderr, "  -telematics_url string  Telematics API URL (default: http://localhost:8080)\n")
		os.Exit(1)
	}

	// Log input parameters
	log.Printf("Starting GPS Ping Generator")
	log.Printf("Input parameters:")
	log.Printf("  Vehicle ID: %s", cfg.VehicleID)
	log.Printf("  User ID: %s", cfg.UserID)
	log.Printf("  Start coordinates: (%.6f, %.6f)", cfg.StartLat, cfg.StartLon)
	log.Printf("  End coordinates: (%.6f, %.6f)", cfg.EndLat, cfg.EndLon)
	log.Printf("  Telematics API URL: %s", cfg.TelematicsURL)

	// Initialize service components
	osrmClient := client.NewOSRMClient()
	routeService := service.NewRouteService(osrmClient)
	pingService := service.NewPingService(routeService)
	telematicsClient := client.NewTelematicsClient(cfg.TelematicsURL, cfg.AuthToken)

	// Fetch route from OSRM
	log.Printf("Fetching route from OSRM...")
	route, err := routeService.FetchRoute(cfg.StartLat, cfg.StartLon, cfg.EndLat, cfg.EndLon)
	if err != nil {
		log.Fatalf("Failed to fetch route: %v", err)
	}

	// Log route distance and duration
	log.Printf("Route fetched successfully:")
	log.Printf("  Distance: %.2f meters (%.2f km)", route.Distance, route.Distance/1000)
	log.Printf("  Duration: %.2f seconds (%.2f minutes)", route.Duration, route.Duration/60)
	log.Printf("  Number of steps: %d", len(route.Legs[0].Steps))

	// Log the stitched polyline from the route geometry
	if route.Geometry != "" {
		log.Printf("  Stitched Polyline: %s", route.Geometry)
	}

	// Generate GPS pings with timestamps
	log.Printf("Generating GPS pings...")
	startTime := time.Now()
	pings, err := pingService.GeneratePings(route.Legs[0].Steps, cfg.VehicleID, cfg.UserID, startTime)
	if err != nil {
		log.Fatalf("Failed to generate GPS pings: %v", err)
	}

	// Log number of GPS pings generated
	log.Printf("Generated %d GPS pings", len(pings))
	if len(pings) > 0 {
		log.Printf("  First ping timestamp: %s", pings[0].Timestamp.Format(time.RFC3339))
		log.Printf("  Last ping timestamp: %s", pings[len(pings)-1].Timestamp.Format(time.RFC3339))
		duration := pings[len(pings)-1].Timestamp.Sub(pings[0].Timestamp)
		log.Printf("  Total duration: %.2f seconds", duration.Seconds())
	}

	// Save pings to JSON file
	if err := pingService.SavePingsToFile(pings, "generated_pings.json"); err != nil {
		log.Printf("Warning: Failed to save pings to file: %v", err)
	} else {
		log.Printf("Pings saved to generated_pings.json")
	}

	// Submit pings to telematics API
	log.Printf("Submitting GPS pings to telematics API...")
	result, err := telematicsClient.SubmitPings(pings)
	if err != nil {
		log.Fatalf("Failed to submit GPS pings: %v", err)
	}

	// Log submission success with count
	if result.Success {
		log.Printf("Successfully submitted GPS pings:")
		log.Printf("  Count: %d", result.Count)
		log.Printf("  Message: %s", result.Message)
		if len(result.IDs) > 0 {
			log.Printf("  First ID: %d, Last ID: %d", result.IDs[0], result.IDs[len(result.IDs)-1])
		}
	} else {
		log.Fatalf("Submission failed: %s", result.Message)
	}

	log.Printf("GPS Ping Generator completed successfully")
}
