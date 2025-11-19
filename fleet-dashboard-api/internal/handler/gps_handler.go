package handler

import (
	"net/http"
	"strings"
	"time"

	"fleet-dashboard-api/internal/middleware"
	"fleet-dashboard-api/internal/models"
	"fleet-dashboard-api/internal/service"
)

// GPSHandler handles GPS tracking-related HTTP requests
type GPSHandler struct {
	gpsService *service.GPSService
}

// NewGPSHandler creates a new GPSHandler instance
func NewGPSHandler(gpsService *service.GPSService) *GPSHandler {
	return &GPSHandler{
		gpsService: gpsService,
	}
}

// GetDriverGPSTracking handles GET /api/drivers/{id}/gps-tracking
// Query parameters: start_date (required, RFC3339), end_date (required, RFC3339)
// Authentication: Requires fleet_manager role, fleet_id extracted from JWT
// Requirements: 7.1, 7.2, 7.3, 7.4, 7.5, 7.6, 7.7, 7.8, 9.1, 9.3
func (h *GPSHandler) GetDriverGPSTracking(w http.ResponseWriter, r *http.Request) {
	// Only allow GET method
	if r.Method != http.MethodGet {
		models.RespondWithError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Method not allowed", nil)
		return
	}

	// Extract fleet_id from authenticated user context (Requirement 9.1)
	fleetID, err := middleware.GetFleetID(r)
	if err != nil {
		models.RespondWithError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required", nil)
		return
	}

	// Extract driver ID from URL path
	// Expected format: /api/drivers/{id}/gps-tracking
	path := r.URL.Path
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) < 3 {
		models.RespondWithBadRequest(w, "Driver ID is required", nil)
		return
	}
	driverID := parts[2]

	if driverID == "" {
		models.RespondWithBadRequest(w, "Driver ID is required", nil)
		return
	}

	// Parse and validate date range query parameters (Requirement 7.1, 7.8)
	startDateStr := r.URL.Query().Get("start_date")
	endDateStr := r.URL.Query().Get("end_date")

	if startDateStr == "" {
		models.RespondWithBadRequest(w, "start_date query parameter is required (RFC3339 format)", nil)
		return
	}

	if endDateStr == "" {
		models.RespondWithBadRequest(w, "end_date query parameter is required (RFC3339 format)", nil)
		return
	}

	// Parse start_date
	startDate, err := time.Parse(time.RFC3339, startDateStr)
	if err != nil {
		models.RespondWithBadRequest(w, "Invalid start_date format: must be RFC3339 (e.g., 2024-01-15T00:00:00Z)", nil)
		return
	}

	// Parse end_date
	endDate, err := time.Parse(time.RFC3339, endDateStr)
	if err != nil {
		models.RespondWithBadRequest(w, "Invalid end_date format: must be RFC3339 (e.g., 2024-01-15T23:59:59Z)", nil)
		return
	}

	// Call service layer with date range validation (Requirements 7.2, 7.8)
	response, err := h.gpsService.GetDriverGPSTracking(r.Context(), driverID, fleetID, startDate, endDate)
	if err != nil {
		// Check for validation errors
		if strings.Contains(err.Error(), "end date must be after start date") {
			models.RespondWithBadRequest(w, "Invalid date range: end_date must be after start_date", nil)
			return
		}
		if strings.Contains(err.Error(), "date range cannot exceed 5 days") {
			models.RespondWithBadRequest(w, "Invalid date range: maximum allowed range is 5 days", nil)
			return
		}
		// Check if driver not found
		if strings.Contains(err.Error(), "no rows") || strings.Contains(err.Error(), "not found") {
			models.RespondWithNotFound(w, "Driver not found")
			return
		}
		models.RespondWithInternalError(w, "Failed to retrieve GPS tracking data")
		return
	}

	// Return successful response (Requirements 7.3, 7.4, 7.5, 7.6, 7.7)
	models.RespondWithJSON(w, http.StatusOK, response)
}
