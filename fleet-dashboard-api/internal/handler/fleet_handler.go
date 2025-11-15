package handler

import (
	"net/http"
	"strconv"
	"time"

	"fleet-dashboard-api/internal/models"
	"fleet-dashboard-api/internal/service"
)

// FleetHandler handles fleet-related HTTP requests
type FleetHandler struct {
	fleetService *service.FleetService
}

// NewFleetHandler creates a new FleetHandler instance
func NewFleetHandler(fleetService *service.FleetService) *FleetHandler {
	return &FleetHandler{
		fleetService: fleetService,
	}
}

// HandleFleetOverview handles GET /api/fleet/overview
// Query parameters: fleet_id (required), start_date (optional), end_date (optional)
func (h *FleetHandler) HandleFleetOverview(w http.ResponseWriter, r *http.Request) {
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

	// Call service layer
	overview, err := h.fleetService.GetFleetOverview(r.Context(), fleetID, startDate, endDate)
	if err != nil {
		// Check if it's a validation error
		if err.Error() == "end_date must be greater than or equal to start_date" {
			models.RespondWithBadRequest(w, err.Error(), nil)
			return
		}
		models.RespondWithInternalError(w, "Failed to retrieve fleet overview")
		return
	}

	// Return successful response
	models.RespondWithJSON(w, http.StatusOK, overview)
}
