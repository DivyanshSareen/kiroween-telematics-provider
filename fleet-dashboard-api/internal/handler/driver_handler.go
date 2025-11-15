package handler

import (
	"net/http"
	"strconv"
	"time"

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

// HandleDriverPerformance handles GET /api/drivers/performance
// Query parameters: fleet_id (required), start_date (optional), end_date (optional), sort_by (optional), order (optional)
func (h *DriverHandler) HandleDriverPerformance(w http.ResponseWriter, r *http.Request) {
	// Only allow GET method
	if r.Method != http.MethodGet {
		models.RespondWithError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Method not allowed", nil)
		return
	}

	// Parse fleet_id (required)
	fleetIDStr := r.URL.Query().Get("fleet_id")
	if fleetIDStr == "" {
		models.RespondWithBadRequest(w, "fleet_id is required", nil)
		return
	}

	fleetID, err := strconv.ParseInt(fleetIDStr, 10, 64)
	if err != nil {
		models.RespondWithBadRequest(w, "Invalid fleet_id: must be a valid integer", nil)
		return
	}

	// Parse start_date (optional)
	var startDate time.Time
	startDateStr := r.URL.Query().Get("start_date")
	if startDateStr != "" {
		startDate, err = time.Parse(time.RFC3339, startDateStr)
		if err != nil {
			models.RespondWithBadRequest(w, "Invalid start_date: must be in ISO 8601 format", nil)
			return
		}
	}

	// Parse end_date (optional)
	var endDate time.Time
	endDateStr := r.URL.Query().Get("end_date")
	if endDateStr != "" {
		endDate, err = time.Parse(time.RFC3339, endDateStr)
		if err != nil {
			models.RespondWithBadRequest(w, "Invalid end_date: must be in ISO 8601 format", nil)
			return
		}
	}

	// Parse sort_by (optional)
	sortBy := r.URL.Query().Get("sort_by")
	// Validation will be done in service layer

	// Parse order (optional)
	order := r.URL.Query().Get("order")
	// Validation will be done in service layer

	// Call service layer
	performance, err := h.driverService.GetDriverPerformance(r.Context(), fleetID, startDate, endDate, sortBy, order)
	if err != nil {
		// Check if it's a validation error
		if err.Error() == "end_date must be greater than or equal to start_date" ||
			err.Error() == "invalid sort_by parameter: must be one of trip_count, distance, avg_speed, max_speed, idle_time" ||
			err.Error() == "invalid order parameter: must be asc or desc" {
			models.RespondWithBadRequest(w, err.Error(), nil)
			return
		}
		models.RespondWithInternalError(w, "Failed to retrieve driver performance")
		return
	}

	// Return successful response
	models.RespondWithJSON(w, http.StatusOK, performance)
}
