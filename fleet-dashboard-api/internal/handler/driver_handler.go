package handler

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"fleet-dashboard-api/internal/middleware"
	"fleet-dashboard-api/internal/models"
	"fleet-dashboard-api/internal/service"
)

// DriverHandler handles driver-related HTTP requests
type DriverHandler struct {
	driverService *service.DriverService
}

// NewDriverHandler creates a new DriverHandler instance
func NewDriverHandler(driverService *service.DriverService) *DriverHandler {
	return &DriverHandler{
		driverService: driverService,
	}
}

// ListDrivers handles GET /api/drivers
// Returns a paginated list of drivers with their basic information
func (h *DriverHandler) ListDrivers(w http.ResponseWriter, r *http.Request) {
	// Only allow GET method
	if r.Method != http.MethodGet {
		models.RespondWithError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Method not allowed", nil)
		return
	}

	// Extract fleet_id from authenticated user context
	fleetID, err := middleware.GetFleetID(r)
	if err != nil {
		models.RespondWithError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required", nil)
		return
	}

	// Parse pagination parameters with defaults
	page := 1
	pageSize := 20

	if pageStr := r.URL.Query().Get("page"); pageStr != "" {
		page, err = strconv.Atoi(pageStr)
		if err != nil || page < 1 {
			models.RespondWithBadRequest(w, "Invalid page parameter: must be a positive integer", nil)
			return
		}
	}

	if pageSizeStr := r.URL.Query().Get("page_size"); pageSizeStr != "" {
		pageSize, err = strconv.Atoi(pageSizeStr)
		if err != nil || pageSize < 1 {
			models.RespondWithBadRequest(w, "Invalid page_size parameter: must be a positive integer", nil)
			return
		}
	}

	// Call service layer
	response, err := h.driverService.ListDrivers(r.Context(), fleetID, page, pageSize)
	if err != nil {
		// Check if it's a validation error
		if strings.Contains(err.Error(), "page_size must be between") ||
			strings.Contains(err.Error(), "page must be at least") {
			models.RespondWithBadRequest(w, err.Error(), nil)
			return
		}
		models.RespondWithInternalError(w, "Failed to retrieve drivers")
		return
	}

	// Return successful response
	models.RespondWithJSON(w, http.StatusOK, response)
}

// GetDriverDetails handles GET /api/drivers/{id}
// Returns detailed information about a specific driver
func (h *DriverHandler) GetDriverDetails(w http.ResponseWriter, r *http.Request) {
	// Only allow GET method
	if r.Method != http.MethodGet {
		models.RespondWithError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Method not allowed", nil)
		return
	}

	// Extract fleet_id from authenticated user context
	fleetID, err := middleware.GetFleetID(r)
	if err != nil {
		models.RespondWithError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required", nil)
		return
	}

	// Extract driver ID from URL path
	// Expected format: /api/drivers/{id}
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

	// Call service layer
	details, err := h.driverService.GetDriverDetails(r.Context(), driverID, fleetID)
	if err != nil {
		// Check if it's a not found error
		if errors.Is(err, sql.ErrNoRows) || strings.Contains(err.Error(), "not found") {
			models.RespondWithNotFound(w, "Driver not found")
			return
		}
		models.RespondWithInternalError(w, "Failed to retrieve driver details")
		return
	}

	// Return successful response
	models.RespondWithJSON(w, http.StatusOK, details)
}
