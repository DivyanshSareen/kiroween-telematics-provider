package handler

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"fleet-dashboard-api/internal/middleware"
	"fleet-dashboard-api/internal/models"
	"fleet-dashboard-api/internal/service"
)

// TripHandler handles trip-related HTTP requests
type TripHandler struct {
	tripService *service.TripService
}

// NewTripHandler creates a new TripHandler instance
func NewTripHandler(tripService *service.TripService) *TripHandler {
	return &TripHandler{
		tripService: tripService,
	}
}

// HandleTripAnalytics handles GET /api/trips/analytics
// Query parameters: fleet_id (required), start_date (optional), end_date (optional)
func (h *TripHandler) HandleTripAnalytics(w http.ResponseWriter, r *http.Request) {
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
	analytics, err := h.tripService.GetTripAnalytics(r.Context(), fleetID, startDate, endDate)
	if err != nil {
		// Check if it's a validation error
		if err.Error() == "end_date must be greater than or equal to start_date" {
			models.RespondWithBadRequest(w, err.Error(), nil)
			return
		}
		models.RespondWithInternalError(w, "Failed to retrieve trip analytics")
		return
	}

	// Return successful response
	models.RespondWithJSON(w, http.StatusOK, analytics)
}

// ListTrips handles GET /api/trips
// Returns a paginated list of trips for the authenticated fleet manager's fleet
// Query parameters: page (optional, default: 1), page_size (optional, default: 20, max: 100)
func (h *TripHandler) ListTrips(w http.ResponseWriter, r *http.Request) {
	// Only allow GET method
	if r.Method != http.MethodGet {
		models.RespondWithError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Method not allowed", nil)
		return
	}

	// Extract fleet_id from JWT claims
	fleetID, err := middleware.GetFleetID(r)
	if err != nil {
		models.RespondWithError(w, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
		return
	}

	// Parse pagination parameters
	paginationParams, err := models.ParsePaginationParams(r)
	if err != nil {
		models.RespondWithBadRequest(w, err.Error(), nil)
		return
	}

	// Call service layer
	response, err := h.tripService.ListTrips(r.Context(), fleetID, paginationParams.Page, paginationParams.PageSize)
	if err != nil {
		models.RespondWithInternalError(w, "Failed to retrieve trips")
		return
	}

	// Return successful response
	models.RespondWithJSON(w, http.StatusOK, response)
}

// GetTripDetails handles GET /api/trips/{id}
// Returns detailed information about a specific trip
// Path parameter: id (trip ID)
func (h *TripHandler) GetTripDetails(w http.ResponseWriter, r *http.Request) {
	// Only allow GET method
	if r.Method != http.MethodGet {
		models.RespondWithError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Method not allowed", nil)
		return
	}

	// Extract fleet_id from JWT claims (for authorization)
	_, err := middleware.GetFleetID(r)
	if err != nil {
		models.RespondWithError(w, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
		return
	}

	// Extract trip ID from path
	// Expected path: /api/trips/{id}
	pathParts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(pathParts) < 3 {
		models.RespondWithBadRequest(w, "Trip ID is required in path", nil)
		return
	}

	tripIDStr := pathParts[len(pathParts)-1]
	tripID, err := strconv.ParseInt(tripIDStr, 10, 64)
	if err != nil {
		models.RespondWithBadRequest(w, "Invalid trip ID: must be a valid integer", nil)
		return
	}

	// Call service layer
	details, err := h.tripService.GetTripDetails(r.Context(), tripID)
	if err != nil {
		// Check if trip not found
		if strings.Contains(err.Error(), "no rows") {
			models.RespondWithNotFound(w, "Trip not found")
			return
		}
		models.RespondWithInternalError(w, "Failed to retrieve trip details")
		return
	}

	// Return successful response
	models.RespondWithJSON(w, http.StatusOK, details)
}

// HandleTripDetails handles GET /api/trips/{id}
// Path parameter: id (trip ID)
// DEPRECATED: Use GetTripDetails instead
func (h *TripHandler) HandleTripDetails(w http.ResponseWriter, r *http.Request) {
	h.GetTripDetails(w, r)
}

// HandleRecentTrips handles GET /api/trips/recent
// Query parameters: fleet_id (required), limit (optional), vehicle_id (optional), driver_id (optional)
func (h *TripHandler) HandleRecentTrips(w http.ResponseWriter, r *http.Request) {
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

	// Parse limit (optional, default: 50, max: 100)
	limit := 50
	limitStr := r.URL.Query().Get("limit")
	if limitStr != "" {
		limit, err = strconv.Atoi(limitStr)
		if err != nil || limit < 1 {
			models.RespondWithBadRequest(w, "Invalid limit: must be a positive integer", nil)
			return
		}
		if limit > 100 {
			models.RespondWithBadRequest(w, "Invalid limit: maximum is 100", nil)
			return
		}
	}

	// Parse vehicle_id (optional)
	var vehicleID *int64
	vehicleIDStr := r.URL.Query().Get("vehicle_id")
	if vehicleIDStr != "" {
		vid, err := strconv.ParseInt(vehicleIDStr, 10, 64)
		if err != nil {
			models.RespondWithBadRequest(w, "Invalid vehicle_id: must be a valid integer", nil)
			return
		}
		vehicleID = &vid
	}

	// Parse driver_id (optional)
	var driverID *int64
	driverIDStr := r.URL.Query().Get("driver_id")
	if driverIDStr != "" {
		did, err := strconv.ParseInt(driverIDStr, 10, 64)
		if err != nil {
			models.RespondWithBadRequest(w, "Invalid driver_id: must be a valid integer", nil)
			return
		}
		driverID = &did
	}

	// Build filters
	filters := models.TripFilters{
		FleetID:   fleetID,
		VehicleID: vehicleID,
		DriverID:  driverID,
		Limit:     limit,
	}

	// Call service layer
	trips, err := h.tripService.GetRecentTrips(r.Context(), filters)
	if err != nil {
		models.RespondWithInternalError(w, "Failed to retrieve recent trips")
		return
	}

	// Return successful response
	models.RespondWithJSON(w, http.StatusOK, trips)
}
