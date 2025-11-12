package handler

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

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
		h.handleBatch(w, rawBody)
	} else {
		// Single request
		h.handleSingle(w, rawBody)
	}
}

// handleSingle processes a single GPS ping
func (h *GPSHandler) handleSingle(w http.ResponseWriter, rawBody json.RawMessage) {
	var req models.GPSPingRequest
	if err := json.Unmarshal(rawBody, &req); err != nil {
		log.Printf("Failed to parse GPS ping: %v", err)
		h.sendError(w, http.StatusBadRequest, "invalid_json", "Failed to parse GPS ping data", nil)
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
func (h *GPSHandler) handleBatch(w http.ResponseWriter, rawBody json.RawMessage) {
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

// HandleHealth checks the health of the service and database
func (h *GPSHandler) HandleHealth(w http.ResponseWriter, r *http.Request) {
	response := models.HealthCheckResponse{
		Status:    "healthy",
		Database:  "connected",
		Timestamp: time.Now(),
	}

	// Check database connection
	if err := h.repo.HealthCheck(); err != nil {
		log.Printf("Health check failed: %v", err)
		response.Status = "unhealthy"
		response.Database = "disconnected"
		w.WriteHeader(http.StatusServiceUnavailable)
	} else {
		w.WriteHeader(http.StatusOK)
	}

	w.Header().Set("Content-Type", "application/json")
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
