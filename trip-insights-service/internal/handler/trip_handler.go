package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"trip-insights-service/internal/config"
	"trip-insights-service/internal/logger"
	"trip-insights-service/internal/repository"
	"trip-insights-service/internal/service"
)

// TripHandler handles HTTP requests for trip processing
type TripHandler struct {
	cfg          *config.Config
	pingRepo     repository.GPSPingRepository
	tripRepo     repository.TripRepository
	tripDetector *service.TripDetector
	tripBuilder  *service.TripBuilder
	log          *logger.Logger
}

// NewTripHandler creates a new trip handler
func NewTripHandler(
	cfg *config.Config,
	pingRepo repository.GPSPingRepository,
	tripRepo repository.TripRepository,
	tripDetector *service.TripDetector,
	tripBuilder *service.TripBuilder,
	log *logger.Logger,
) *TripHandler {
	return &TripHandler{
		cfg:          cfg,
		pingRepo:     pingRepo,
		tripRepo:     tripRepo,
		tripDetector: tripDetector,
		tripBuilder:  tripBuilder,
		log:          log,
	}
}

// TriggerProcessingRequest represents the request body for triggering processing
type TriggerProcessingRequest struct {
	VehicleID *int64 `json:"vehicle_id,omitempty"` // Optional: process specific vehicle
}

// ReprocessRequest represents the request body for reprocessing
type ReprocessRequest struct {
	StartTime string `json:"start_time"` // RFC3339 format: "2025-11-01T00:00:00Z"
	EndTime   string `json:"end_time"`   // RFC3339 format: "2025-11-19T23:59:59Z"
}

// TriggerProcessingResponse represents the response for trip processing
type TriggerProcessingResponse struct {
	Success           bool    `json:"success"`
	Message           string  `json:"message"`
	TripsCreated      int     `json:"trips_created"`
	PingsAssigned     int     `json:"pings_assigned"`
	VehiclesProcessed int     `json:"vehicles_processed"`
	VehiclesFailed    int     `json:"vehicles_failed"`
	DurationSeconds   float64 `json:"duration_seconds"`
}

// ReprocessResponse represents the response for reprocessing
type ReprocessResponse struct {
	Success         bool    `json:"success"`
	Message         string  `json:"message"`
	PingsUnassigned int     `json:"pings_unassigned"`
	TripsCreated    int     `json:"trips_created"`
	PingsAssigned   int     `json:"pings_assigned"`
	DurationSeconds float64 `json:"duration_seconds"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

// TriggerProcessing handles POST /api/v1/trips/process
func (h *TripHandler) TriggerProcessing(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		h.sendError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Only POST method is allowed")
		return
	}

	// Parse request body
	var req TriggerProcessingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		// Empty body is acceptable
		req = TriggerProcessingRequest{}
	}

	h.log.Info("Trip processing triggered via API", map[string]interface{}{
		"vehicle_id": req.VehicleID,
	})

	startTime := time.Now()

	// Calculate cutoff time (exclude recent pings within processing window)
	cutoffTime := time.Now().Add(-time.Duration(h.cfg.ProcessingWindowMinutes) * time.Minute)

	var totalTripsCreated int
	var totalPingsAssigned int
	var vehiclesProcessed int
	var vehiclesFailed int

	if req.VehicleID != nil {
		// Process specific vehicle
		tripsCreated, pingsAssigned, err := h.processVehicle(*req.VehicleID, cutoffTime)
		if err != nil {
			h.log.Error("Failed to process vehicle", err, map[string]interface{}{
				"vehicle_id": *req.VehicleID,
			})
			h.sendError(w, http.StatusInternalServerError, "PROCESSING_FAILED", err.Error())
			return
		}
		vehiclesProcessed = 1
		totalTripsCreated = tripsCreated
		totalPingsAssigned = pingsAssigned
	} else {
		// Process all vehicles
		vehicles, err := h.pingRepo.GetVehiclesWithUnassignedPings(cutoffTime)
		if err != nil {
			h.log.Error("Failed to get vehicles with unassigned pings", err, nil)
			h.sendError(w, http.StatusInternalServerError, "DATABASE_ERROR", "Failed to fetch vehicles")
			return
		}

		// Process each vehicle
		for _, vehicleID := range vehicles {
			tripsCreated, pingsAssigned, err := h.processVehicle(vehicleID, cutoffTime)
			if err != nil {
				h.log.Error("Failed to process vehicle", err, map[string]interface{}{
					"vehicle_id": vehicleID,
				})
				vehiclesFailed++
				continue
			}

			vehiclesProcessed++
			totalTripsCreated += tripsCreated
			totalPingsAssigned += pingsAssigned
		}
	}

	duration := time.Since(startTime)

	h.log.Info("Processing complete", map[string]interface{}{
		"trips_created":      totalTripsCreated,
		"pings_assigned":     totalPingsAssigned,
		"vehicles_processed": vehiclesProcessed,
		"vehicles_failed":    vehiclesFailed,
		"duration_seconds":   duration.Seconds(),
	})

	// Send success response
	response := TriggerProcessingResponse{
		Success:           true,
		Message:           "Trip processing completed successfully",
		TripsCreated:      totalTripsCreated,
		PingsAssigned:     totalPingsAssigned,
		VehiclesProcessed: vehiclesProcessed,
		VehiclesFailed:    vehiclesFailed,
		DurationSeconds:   duration.Seconds(),
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// HealthCheck handles GET /health
func (h *TripHandler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	response := map[string]interface{}{
		"status":  "healthy",
		"service": "trip-insights-service",
		"time":    time.Now().Format(time.RFC3339),
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// processVehicle processes a single vehicle
func (h *TripHandler) processVehicle(vehicleID int64, cutoffTime time.Time) (int, int, error) {
	// Fetch unassigned pings for this vehicle
	pings, err := h.pingRepo.GetUnassignedPings(vehicleID, cutoffTime)
	if err != nil {
		return 0, 0, err
	}

	if len(pings) == 0 {
		return 0, 0, nil
	}

	// Detect trips from pings
	candidates, err := h.tripDetector.DetectTrips(pings)
	if err != nil {
		return 0, 0, err
	}

	// Build and save each trip
	tripsCreated := 0
	pingsAssigned := 0
	for _, candidate := range candidates {
		if err := h.tripBuilder.BuildAndSaveTrip(candidate); err != nil {
			h.log.Error("Failed to build and save trip", err, map[string]interface{}{
				"vehicle_id": vehicleID,
				"ping_count": len(candidate.Pings),
			})
			continue
		}
		tripsCreated++
		pingsAssigned += len(candidate.Pings)
	}

	return tripsCreated, pingsAssigned, nil
}

// Reprocess handles POST /api/v1/trips/reprocess
func (h *TripHandler) Reprocess(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		h.sendError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Only POST method is allowed")
		return
	}

	// Parse request body
	var req ReprocessRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.sendError(w, http.StatusBadRequest, "INVALID_REQUEST", "Invalid request body")
		return
	}

	// Validate and parse timestamps
	if req.StartTime == "" || req.EndTime == "" {
		h.sendError(w, http.StatusBadRequest, "MISSING_PARAMETERS", "start_time and end_time are required")
		return
	}

	startTime, err := time.Parse(time.RFC3339, req.StartTime)
	if err != nil {
		h.sendError(w, http.StatusBadRequest, "INVALID_START_TIME", "start_time must be in RFC3339 format")
		return
	}

	endTime, err := time.Parse(time.RFC3339, req.EndTime)
	if err != nil {
		h.sendError(w, http.StatusBadRequest, "INVALID_END_TIME", "end_time must be in RFC3339 format")
		return
	}

	if endTime.Before(startTime) {
		h.sendError(w, http.StatusBadRequest, "INVALID_TIME_RANGE", "end_time must be after start_time")
		return
	}

	h.log.Info("Reprocessing triggered via API", map[string]interface{}{
		"start_time": startTime.Format(time.RFC3339),
		"end_time":   endTime.Format(time.RFC3339),
	})

	processingStart := time.Now()

	// Step 1: Unassign pings in the time range (must be done before deleting trips due to foreign key constraint)
	h.log.Info("Unassigning pings in time range", map[string]interface{}{
		"start_time": startTime.Format(time.RFC3339),
		"end_time":   endTime.Format(time.RFC3339),
	})

	pingsUnassigned, err := h.pingRepo.UnassignPingsInTimeRange(startTime, endTime)
	if err != nil {
		h.log.Error("Failed to unassign pings", err, nil)
		h.sendError(w, http.StatusInternalServerError, "UNASSIGN_FAILED", "Failed to unassign pings")
		return
	}

	// Step 2: Delete existing trips in the time range
	h.log.Info("Deleting existing trips in time range", map[string]interface{}{
		"start_time": startTime.Format(time.RFC3339),
		"end_time":   endTime.Format(time.RFC3339),
	})

	if err := h.tripRepo.DeleteTrips(startTime, endTime); err != nil {
		h.log.Error("Failed to delete trips", err, nil)
		h.sendError(w, http.StatusInternalServerError, "DELETE_FAILED", "Failed to delete existing trips")
		return
	}

	h.log.Info("Reprocessing preparation complete", map[string]interface{}{
		"pings_unassigned": pingsUnassigned,
	})

	// Step 3: Process all vehicles with unassigned pings
	vehicles, err := h.pingRepo.GetVehiclesWithUnassignedPings(endTime)
	if err != nil {
		h.log.Error("Failed to get vehicles", err, nil)
		h.sendError(w, http.StatusInternalServerError, "DATABASE_ERROR", "Failed to fetch vehicles")
		return
	}

	var totalTripsCreated int
	var totalPingsAssigned int
	var vehiclesProcessed int
	var vehiclesFailed int

	for _, vehicleID := range vehicles {
		tripsCreated, pingsAssigned, err := h.processVehicle(vehicleID, endTime)
		if err != nil {
			h.log.Error("Failed to process vehicle", err, map[string]interface{}{
				"vehicle_id": vehicleID,
			})
			vehiclesFailed++
			continue
		}

		vehiclesProcessed++
		totalTripsCreated += tripsCreated
		totalPingsAssigned += pingsAssigned
	}

	duration := time.Since(processingStart)

	h.log.Info("Reprocessing complete", map[string]interface{}{
		"pings_unassigned":   pingsUnassigned,
		"trips_created":      totalTripsCreated,
		"pings_assigned":     totalPingsAssigned,
		"vehicles_processed": vehiclesProcessed,
		"vehicles_failed":    vehiclesFailed,
		"duration_seconds":   duration.Seconds(),
	})

	// Send success response
	response := ReprocessResponse{
		Success:         true,
		Message:         "Reprocessing completed successfully",
		PingsUnassigned: pingsUnassigned,
		TripsCreated:    totalTripsCreated,
		PingsAssigned:   totalPingsAssigned,
		DurationSeconds: duration.Seconds(),
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// sendError sends an error response
func (h *TripHandler) sendError(w http.ResponseWriter, statusCode int, errorCode, message string) {
	response := ErrorResponse{
		Error:   errorCode,
		Message: message,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(response)
}
