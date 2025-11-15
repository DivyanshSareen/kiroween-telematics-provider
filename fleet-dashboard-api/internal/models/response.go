package models

import (
	"encoding/json"
	"net/http"
)

// ErrorResponse represents a standardized error response
type ErrorResponse struct {
	Error   string            `json:"error"`
	Message string            `json:"message"`
	Details map[string]string `json:"details,omitempty"`
}

// RespondWithError writes an error response to the HTTP response writer
func RespondWithError(w http.ResponseWriter, statusCode int, errorType, message string, details map[string]string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	response := ErrorResponse{
		Error:   errorType,
		Message: message,
		Details: details,
	}

	json.NewEncoder(w).Encode(response)
}

// RespondWithBadRequest writes a 400 Bad Request error response
func RespondWithBadRequest(w http.ResponseWriter, message string, details map[string]string) {
	RespondWithError(w, http.StatusBadRequest, "invalid_parameters", message, details)
}

// RespondWithNotFound writes a 404 Not Found error response
func RespondWithNotFound(w http.ResponseWriter, message string) {
	RespondWithError(w, http.StatusNotFound, "not_found", message, nil)
}

// RespondWithInternalError writes a 500 Internal Server Error response
func RespondWithInternalError(w http.ResponseWriter, message string) {
	RespondWithError(w, http.StatusInternalServerError, "internal_error", message, nil)
}

// RespondWithJSON writes a successful JSON response
func RespondWithJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}
