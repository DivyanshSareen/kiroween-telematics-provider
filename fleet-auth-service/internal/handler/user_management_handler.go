package handler

import (
	"encoding/json"
	"fleet-auth-service/internal/middleware"
	"fleet-auth-service/internal/models"
	"fleet-auth-service/internal/service"
	"net/http"
	"strings"

	"github.com/go-playground/validator/v10"
)

// UserManagementHandler handles user management HTTP requests
type UserManagementHandler struct {
	userManagementService service.UserManagementService
	validator             *validator.Validate
}

// NewUserManagementHandler creates a new user management handler
func NewUserManagementHandler(userManagementService service.UserManagementService) *UserManagementHandler {
	return &UserManagementHandler{
		userManagementService: userManagementService,
		validator:             validator.New(),
	}
}

// CreateDriverAccount handles driver account creation by fleet managers
func (h *UserManagementHandler) CreateDriverAccount(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		h.writeErrorResponse(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Method not allowed", "")
		return
	}

	// Extract fleet manager ID from request context (set by auth middleware)
	userContext, ok := r.Context().Value(middleware.UserContextKey).(*models.UserContext)
	if !ok {
		h.writeErrorResponse(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required", "")
		return
	}

	// Verify the user is a fleet manager
	if userContext.Role != models.RoleFleetManager {
		h.writeErrorResponse(w, http.StatusForbidden, "INSUFFICIENT_PERMISSIONS", "Only fleet managers can create driver accounts", "")
		return
	}

	var req models.DriverRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeErrorResponse(w, http.StatusBadRequest, "INVALID_JSON", "Invalid JSON format", err.Error())
		return
	}

	// Validate request
	if err := h.validator.Struct(req); err != nil {
		h.writeErrorResponse(w, http.StatusBadRequest, "VALIDATION_ERROR", "Validation failed", err.Error())
		return
	}

	// Create driver account
	user, vehicle, tempPassword, err := h.userManagementService.CreateDriverAccount(userContext.UserID, req)
	if err != nil {
		if strings.Contains(err.Error(), "only fleet managers") {
			h.writeErrorResponse(w, http.StatusForbidden, "INSUFFICIENT_PERMISSIONS", "Only fleet managers can create driver accounts", "")
			return
		}
		if strings.Contains(err.Error(), "already exists") || strings.Contains(err.Error(), "duplicate") {
			h.writeErrorResponse(w, http.StatusConflict, "USER_EXISTS", "Driver with this username already exists", "")
			return
		}
		h.writeErrorResponse(w, http.StatusInternalServerError, "ACCOUNT_CREATION_FAILED", "Failed to create driver account", err.Error())
		return
	}

	// Return success response with temporary password and vehicle details
	response := map[string]interface{}{
		"message": "Driver account created successfully",
		"driver": map[string]interface{}{
			"id":           user.ID,
			"username":     user.Username,
			"full_name":    user.FullName,
			"phone_number": user.PhoneNumber,
			"vehicle_id":   user.VehicleID,
			"fleet_id":     user.FleetID,
			"role":         user.Role,
		},
		"vehicle": map[string]interface{}{
			"id":    vehicle.ID,
			"name":  vehicle.Name,
			"make":  vehicle.Make,
			"model": vehicle.Model,
			"year":  vehicle.Year,
			"vin":   vehicle.VIN,
		},
		"temporary_password": tempPassword,
		"instructions":       "Please provide this temporary password to the driver. They should change it upon first login.",
	}

	h.writeJSONResponse(w, http.StatusCreated, response)
}

// Helper methods

// writeJSONResponse writes a JSON response
func (h *UserManagementHandler) writeJSONResponse(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}

// writeErrorResponse writes an error response in a consistent format
func (h *UserManagementHandler) writeErrorResponse(w http.ResponseWriter, statusCode int, code, message, details string) {
	errorResponse := models.ErrorResponse{
		Error:   http.StatusText(statusCode),
		Code:    code,
		Message: message,
		Details: details,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(errorResponse)
}
