package handler

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"

	"vehicle-telematics-api/internal/middleware"
	"vehicle-telematics-api/internal/models"
	"vehicle-telematics-api/internal/repository"
	"vehicle-telematics-api/internal/service"

	"github.com/go-playground/validator/v10"
)

// GPSHandler handles GPS webhook requests
type GPSHandler struct {
	service service.GPSService
	repo    repository.GPSRepository
}

// NewGPSHandler creates a new GPS handler instance
func NewGPSHandler(service service.GPSService, repo repository.GPSRepository) *GPSHandler {
	return &GPSHandler{
		service: service,
		repo:    repo,
	}
}

// HandleGPSIngest processes incoming GPS ping requests (single or batch)
func (h *GPSHandler) HandleGPSIngest(w http.ResponseWriter, r *http.Request) {
	// Log incoming request
	log.Printf("Received GPS ingest request from %s", r.RemoteAddr)

	// Only accept POST requests
	if r.Method != http.MethodPost {
		h.sendError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Only POST method is allowed", nil)
		return
	}

	// Read raw body to detect if it's array or object
	var rawBody json.RawMessage
	if err := json.NewDecoder(r.Body).Decode(&rawBody); err != nil {
		log.Printf("Failed to parse request body: %v", err)
		h.sendError(w, http.StatusBadRequest, "invalid_json", "Failed to parse JSON request body", nil)
		return
	}

	// Check if it's an array or single object
	if len(rawBody) > 0 && rawBody[0] == '[' {
		// Batch request
		h.handleBatch(w, r, rawBody)
	} else {
		// Single request
		h.handleSingle(w, r, rawBody)
	}
}

// handleSingle processes a single GPS ping
func (h *GPSHandler) handleSingle(w http.ResponseWriter, r *http.Request, rawBody json.RawMessage) {
	var req models.GPSPingRequest
	if err := json.Unmarshal(rawBody, &req); err != nil {
		log.Printf("Failed to parse GPS ping: %v", err)
		h.sendError(w, http.StatusBadRequest, "invalid_json", "Failed to parse GPS ping data", nil)
		return
	}

	// Extract user_id and vehicle_id from token and populate the request
	if err := h.populateFromToken(r, &req); err != nil {
		log.Printf("Failed to extract token data: %v", err)
		h.sendError(w, http.StatusBadRequest, "invalid_token_data", err.Error(), nil)
		return
	}

	// Process GPS ping
	id, err := h.service.ProcessGPSPing(&req)
	if err != nil {
		// Check if it's a validation error
		if strings.Contains(err.Error(), "validation failed") {
			details := h.extractValidationErrors(err)
			h.sendError(w, http.StatusBadRequest, "validation_error", "GPS ping validation failed", details)
			return
		}

		// Database or other errors
		log.Printf("Failed to process GPS ping: %v", err)
		h.sendError(w, http.StatusInternalServerError, "internal_error", "Failed to store GPS ping", nil)
		return
	}

	// Send success response
	h.sendSuccess(w, http.StatusCreated, "GPS ping stored successfully", id, nil)
}

// handleBatch processes multiple GPS pings
func (h *GPSHandler) handleBatch(w http.ResponseWriter, r *http.Request, rawBody json.RawMessage) {
	var reqs []*models.GPSPingRequest
	if err := json.Unmarshal(rawBody, &reqs); err != nil {
		log.Printf("Failed to parse GPS ping batch: %v", err)
		h.sendError(w, http.StatusBadRequest, "invalid_json", "Failed to parse GPS ping batch data", nil)
		return
	}

	if len(reqs) == 0 {
		h.sendError(w, http.StatusBadRequest, "empty_batch", "Batch cannot be empty", nil)
		return
	}

	// Extract user_id and vehicle_id from token and populate all requests
	for _, req := range reqs {
		if err := h.populateFromToken(r, req); err != nil {
			log.Printf("Failed to extract token data: %v", err)
			h.sendError(w, http.StatusBadRequest, "invalid_token_data", err.Error(), nil)
			return
		}
	}

	// Process GPS ping batch
	ids, err := h.service.ProcessGPSPingBatch(reqs)
	if err != nil {
		// Check if it's a validation error
		if strings.Contains(err.Error(), "validation failed") {
			details := h.extractValidationErrors(err)
			h.sendError(w, http.StatusBadRequest, "validation_error", "GPS ping batch validation failed", details)
			return
		}

		// Database or other errors
		log.Printf("Failed to process GPS ping batch: %v", err)
		h.sendError(w, http.StatusInternalServerError, "internal_error", "Failed to store GPS ping batch", nil)
		return
	}

	// Send success response
	message := fmt.Sprintf("Successfully stored %d GPS pings", len(ids))
	h.sendSuccess(w, http.StatusCreated, message, 0, ids)
}

// HandleHealth returns a simple health check without database calls
func (h *GPSHandler) HandleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	response := map[string]string{
		"status":  "healthy",
		"service": "vehicle-telematics-api",
	}

	json.NewEncoder(w).Encode(response)
}

// sendError sends a JSON error response
func (h *GPSHandler) sendError(w http.ResponseWriter, status int, errorType, message string, details map[string]string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	response := models.ErrorResponse{
		Error:   errorType,
		Message: message,
		Details: details,
	}

	json.NewEncoder(w).Encode(response)
}

// sendSuccess sends a JSON success response
func (h *GPSHandler) sendSuccess(w http.ResponseWriter, status int, message string, id int64, ids []int64) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	response := models.SuccessResponse{
		Message: message,
	}

	if id > 0 {
		response.ID = id
	}

	if len(ids) > 0 {
		response.IDs = ids
		response.Count = len(ids)
	}

	json.NewEncoder(w).Encode(response)
}

// extractValidationErrors extracts field-level validation errors
func (h *GPSHandler) extractValidationErrors(err error) map[string]string {
	details := make(map[string]string)

	// Try to extract validator.ValidationErrors
	if validationErrs, ok := err.(validator.ValidationErrors); ok {
		for _, fieldErr := range validationErrs {
			field := strings.ToLower(fieldErr.Field())
			switch fieldErr.Tag() {
			case "required":
				details[field] = "This field is required"
			case "min":
				details[field] = fmt.Sprintf("Value must be at least %s", fieldErr.Param())
			case "max":
				details[field] = fmt.Sprintf("Value must be at most %s", fieldErr.Param())
			default:
				details[field] = "Invalid value"
			}
		}
	}

	return details
}

// populateFromToken extracts user_id and vehicle_id from JWT token and populates the request
// This ensures drivers can only create GPS data for their own user and vehicle
func (h *GPSHandler) populateFromToken(r *http.Request, req *models.GPSPingRequest) error {
	// Extract user_id from token
	userID, err := middleware.GetDriverID(r)
	if err != nil {
		return fmt.Errorf("failed to extract user_id from token: %w", err)
	}

	// Extract vehicle_id from token (stored as string to avoid int conversion issues)
	vehicleIDStr, err := middleware.GetVehicleID(r)
	if err != nil {
		return fmt.Errorf("failed to extract vehicle_id from token: %w", err)
	}

	// Validate that vehicle_id exists in token
	if vehicleIDStr == "" {
		return fmt.Errorf("vehicle_id not found in token metadata")
	}

	// Convert vehicle_id from string to int64
	vehicleID, err := strconv.ParseInt(vehicleIDStr, 10, 64)
	if err != nil {
		return fmt.Errorf("invalid vehicle_id format in token: %w", err)
	}

	// Populate the request with token data (overriding any values from request body)
	req.UserID = userID
	req.VehicleID = vehicleID

	log.Printf("Populated GPS request with user_id=%s, vehicle_id=%d from token", userID, vehicleID)
	return nil
}
