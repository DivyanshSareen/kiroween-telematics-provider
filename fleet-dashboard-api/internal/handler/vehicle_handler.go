package handler

import (
	"net/http"
	"strconv"
	"strings"

	"fleet-dashboard-api/internal/middleware"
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
// Query parameters: page (optional), page_size (optional)
// Authentication: Requires fleet_manager role, fleet_id extracted from JWT
func (h *VehicleHandler) HandleVehicleList(w http.ResponseWriter, r *http.Request) {
	// Only allow GET method
	if r.Method != http.MethodGet {
		models.RespondWithError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Method not allowed", nil)
		return
	}

	// Extract fleet_id from JWT context
	fleetID, err := middleware.GetFleetID(r)
	if err != nil {
		models.RespondWithError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required", nil)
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

	// Call service layer with enhanced method
	response, err := h.vehicleService.ListVehicles(r.Context(), fleetID, page, pageSize)
	if err != nil {
		models.RespondWithInternalError(w, "Failed to retrieve vehicle list")
		return
	}

	// Return successful response
	models.RespondWithJSON(w, http.StatusOK, response)
}

// HandleVehicleDetails handles GET /api/vehicles/{id}
// Path parameter: id (vehicle ID)
// Authentication: Requires fleet_manager role, fleet_id extracted from JWT
func (h *VehicleHandler) HandleVehicleDetails(w http.ResponseWriter, r *http.Request) {
	// Only allow GET method
	if r.Method != http.MethodGet {
		models.RespondWithError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Method not allowed", nil)
		return
	}

	// Extract fleet_id from JWT context
	fleetID, err := middleware.GetFleetID(r)
	if err != nil {
		models.RespondWithError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required", nil)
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

	// Call enhanced service layer method with fleet filtering
	details, err := h.vehicleService.GetVehicleDetailsByFleet(r.Context(), vehicleID, fleetID)
	if err != nil {
		// Check if vehicle not found or belongs to different fleet
		if strings.Contains(err.Error(), "no rows") || strings.Contains(err.Error(), "not found") {
			models.RespondWithNotFound(w, "Vehicle not found")
			return
		}
		models.RespondWithInternalError(w, "Failed to retrieve vehicle details")
		return
	}

	// Return successful response
	models.RespondWithJSON(w, http.StatusOK, details)
}
