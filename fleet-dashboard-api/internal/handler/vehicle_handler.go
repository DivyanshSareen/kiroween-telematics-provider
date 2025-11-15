package handler

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"fleet-dashboard-api/internal/models"
	"fleet-dashboard-api/internal/service"
)

// VehicleHandler handles vehicle-related HTTP requests
type VehicleHandler struct {
	vehicleService *service.VehicleService
}

// NewVehicleHandler creates a new VehicleHandler instance
func NewVehicleHandler(vehicleService *service.VehicleService) *VehicleHandler {
	return &VehicleHandler{
		vehicleService: vehicleService,
	}
}

// HandleVehicleList handles GET /api/vehicles
// Query parameters: fleet_id (required), page (optional), page_size (optional)
func (h *VehicleHandler) HandleVehicleList(w http.ResponseWriter, r *http.Request) {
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

	// Parse page (optional, default: 1)
	page := 1
	pageStr := r.URL.Query().Get("page")
	if pageStr != "" {
		page, err = strconv.Atoi(pageStr)
		if err != nil || page < 1 {
			models.RespondWithBadRequest(w, "Invalid page: must be a positive integer", nil)
			return
		}
	}

	// Parse page_size (optional, default: 20, max: 100)
	pageSize := 20
	pageSizeStr := r.URL.Query().Get("page_size")
	if pageSizeStr != "" {
		pageSize, err = strconv.Atoi(pageSizeStr)
		if err != nil || pageSize < 1 {
			models.RespondWithBadRequest(w, "Invalid page_size: must be a positive integer", nil)
			return
		}
		if pageSize > 100 {
			models.RespondWithBadRequest(w, "Invalid page_size: maximum is 100", nil)
			return
		}
	}

	// Call service layer
	response, err := h.vehicleService.GetVehicleList(r.Context(), fleetID, page, pageSize)
	if err != nil {
		models.RespondWithInternalError(w, "Failed to retrieve vehicle list")
		return
	}

	// Return successful response
	models.RespondWithJSON(w, http.StatusOK, response)
}

// HandleVehicleDetails handles GET /api/vehicles/{id}
// Path parameter: id (vehicle ID)
// Query parameters: start_date (optional), end_date (optional)
func (h *VehicleHandler) HandleVehicleDetails(w http.ResponseWriter, r *http.Request) {
	// Only allow GET method
	if r.Method != http.MethodGet {
		models.RespondWithError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Method not allowed", nil)
		return
	}

	// Extract vehicle ID from path
	// Expected path: /api/vehicles/{id}
	pathParts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(pathParts) < 3 {
		models.RespondWithBadRequest(w, "Vehicle ID is required in path", nil)
		return
	}

	vehicleIDStr := pathParts[len(pathParts)-1]
	vehicleID, err := strconv.ParseInt(vehicleIDStr, 10, 64)
	if err != nil {
		models.RespondWithBadRequest(w, "Invalid vehicle ID: must be a valid integer", nil)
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
	details, err := h.vehicleService.GetVehicleDetails(r.Context(), vehicleID, startDate, endDate)
	if err != nil {
		// Check if it's a validation error
		if err.Error() == "end_date must be greater than or equal to start_date" {
			models.RespondWithBadRequest(w, err.Error(), nil)
			return
		}
		// Check if vehicle not found
		if strings.Contains(err.Error(), "no rows") {
			models.RespondWithNotFound(w, "Vehicle not found")
			return
		}
		models.RespondWithInternalError(w, "Failed to retrieve vehicle details")
		return
	}

	// Return successful response
	models.RespondWithJSON(w, http.StatusOK, details)
}
