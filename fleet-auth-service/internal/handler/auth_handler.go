package handler

import (
	"encoding/json"
	"fleet-auth-service/internal/models"
	"fleet-auth-service/internal/service"
	"net/http"
	"strings"

	"github.com/go-playground/validator/v10"
)

// AuthHandler handles authentication-related HTTP requests
type AuthHandler struct {
	authService service.AuthService
	validator   *validator.Validate
}

// NewAuthHandler creates a new authentication handler
func NewAuthHandler(authService service.AuthService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		validator:   validator.New(),
	}
}

// RegisterFleetManager handles fleet manager registration
func (h *AuthHandler) RegisterFleetManager(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		h.writeErrorResponse(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Method not allowed", "")
		return
	}

	var req models.FleetManagerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeErrorResponse(w, http.StatusBadRequest, "INVALID_JSON", "Invalid JSON format", err.Error())
		return
	}

	// Validate request
	if err := h.validator.Struct(req); err != nil {
		h.writeErrorResponse(w, http.StatusBadRequest, "VALIDATION_ERROR", "Validation failed", err.Error())
		return
	}

	// Register fleet manager
	user, err := h.authService.RegisterFleetManager(req)
	if err != nil {
		if strings.Contains(err.Error(), "password validation failed") {
			h.writeErrorResponse(w, http.StatusBadRequest, "WEAK_PASSWORD", "Password does not meet complexity requirements", err.Error())
			return
		}
		if strings.Contains(err.Error(), "already exists") || strings.Contains(err.Error(), "duplicate") {
			h.writeErrorResponse(w, http.StatusConflict, "USER_EXISTS", "User already exists", "")
			return
		}
		h.writeErrorResponse(w, http.StatusInternalServerError, "REGISTRATION_FAILED", "Registration failed", err.Error())
		return
	}

	// Return success response
	response := map[string]interface{}{
		"message": "Fleet manager registered successfully",
		"user": map[string]interface{}{
			"id":        user.ID,
			"email":     user.Email,
			"role":      user.Role,
			"fleet_id":  user.FleetID,
			"full_name": user.FullName,
		},
	}

	h.writeJSONResponse(w, http.StatusCreated, response)
}

// RegisterDriver handles driver registration (typically called by fleet managers)
func (h *AuthHandler) RegisterDriver(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		h.writeErrorResponse(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Method not allowed", "")
		return
	}

	var req struct {
		Username string `json:"username" validate:"required"`
		Password string `json:"password" validate:"required,min=8"`
		FleetID  int64  `json:"fleet_id" validate:"required"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeErrorResponse(w, http.StatusBadRequest, "INVALID_JSON", "Invalid JSON format", err.Error())
		return
	}

	// Validate request
	if err := h.validator.Struct(req); err != nil {
		h.writeErrorResponse(w, http.StatusBadRequest, "VALIDATION_ERROR", "Validation failed", err.Error())
		return
	}

	// Register driver
	user, err := h.authService.RegisterDriver(req.Username, req.Password, req.FleetID)
	if err != nil {
		if strings.Contains(err.Error(), "password validation failed") {
			h.writeErrorResponse(w, http.StatusBadRequest, "WEAK_PASSWORD", "Password does not meet complexity requirements", err.Error())
			return
		}
		if strings.Contains(err.Error(), "already exists") || strings.Contains(err.Error(), "duplicate") {
			h.writeErrorResponse(w, http.StatusConflict, "USER_EXISTS", "User already exists", "")
			return
		}
		h.writeErrorResponse(w, http.StatusInternalServerError, "REGISTRATION_FAILED", "Registration failed", err.Error())
		return
	}

	// Return success response
	response := map[string]interface{}{
		"message": "Driver registered successfully",
		"user": map[string]interface{}{
			"id":       user.ID,
			"username": user.Username,
			"role":     user.Role,
			"fleet_id": user.FleetID,
		},
	}

	h.writeJSONResponse(w, http.StatusCreated, response)
}

// Login handles user authentication
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		h.writeErrorResponse(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Method not allowed", "")
		return
	}

	var req models.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeErrorResponse(w, http.StatusBadRequest, "INVALID_JSON", "Invalid JSON format", err.Error())
		return
	}

	// Validate that either email or username is provided
	if req.Email == "" && req.Username == "" {
		h.writeErrorResponse(w, http.StatusBadRequest, "MISSING_CREDENTIALS", "Email or username is required", "")
		return
	}

	if req.Password == "" {
		h.writeErrorResponse(w, http.StatusBadRequest, "MISSING_PASSWORD", "Password is required", "")
		return
	}

	// Authenticate user
	authResponse, err := h.authService.Login(req)
	if err != nil {
		if strings.Contains(err.Error(), "authentication failed") {
			h.writeErrorResponse(w, http.StatusUnauthorized, "INVALID_CREDENTIALS", "Invalid credentials", "")
			return
		}
		h.writeErrorResponse(w, http.StatusInternalServerError, "LOGIN_FAILED", "Login failed", err.Error())
		return
	}

	h.writeJSONResponse(w, http.StatusOK, authResponse)
}

// RefreshToken handles token refresh
func (h *AuthHandler) RefreshToken(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		h.writeErrorResponse(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Method not allowed", "")
		return
	}

	var req struct {
		RefreshToken string `json:"refresh_token" validate:"required"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeErrorResponse(w, http.StatusBadRequest, "INVALID_JSON", "Invalid JSON format", err.Error())
		return
	}

	// Validate request
	if err := h.validator.Struct(req); err != nil {
		h.writeErrorResponse(w, http.StatusBadRequest, "VALIDATION_ERROR", "Validation failed", err.Error())
		return
	}

	// Refresh token
	authResponse, err := h.authService.RefreshToken(req.RefreshToken)
	if err != nil {
		if strings.Contains(err.Error(), "invalid") || strings.Contains(err.Error(), "expired") {
			h.writeErrorResponse(w, http.StatusUnauthorized, "INVALID_TOKEN", "Invalid or expired refresh token", "")
			return
		}
		h.writeErrorResponse(w, http.StatusInternalServerError, "TOKEN_REFRESH_FAILED", "Token refresh failed", err.Error())
		return
	}

	h.writeJSONResponse(w, http.StatusOK, authResponse)
}

// ResetPassword handles password reset requests
func (h *AuthHandler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		h.writeErrorResponse(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Method not allowed", "")
		return
	}

	var req struct {
		Email string `json:"email" validate:"required,email"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeErrorResponse(w, http.StatusBadRequest, "INVALID_JSON", "Invalid JSON format", err.Error())
		return
	}

	// Validate request
	if err := h.validator.Struct(req); err != nil {
		h.writeErrorResponse(w, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid email format", err.Error())
		return
	}

	// Initiate password reset
	err := h.authService.ResetPassword(req.Email)
	if err != nil {
		// For security reasons, we don't reveal whether the email exists or not
		// Always return success to prevent email enumeration attacks
	}

	response := map[string]interface{}{
		"message": "If the email exists in our system, a password reset link has been sent",
	}

	h.writeJSONResponse(w, http.StatusOK, response)
}

// Helper methods

// writeJSONResponse writes a JSON response
func (h *AuthHandler) writeJSONResponse(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}

// writeErrorResponse writes an error response in a consistent format
func (h *AuthHandler) writeErrorResponse(w http.ResponseWriter, statusCode int, code, message, details string) {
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
