package handler

import (
	"net/http"
	"time"

	"fleet-dashboard-api/internal/models"
	"fleet-dashboard-api/internal/repository"
)

// HealthHandler handles health check requests
type HealthHandler struct {
	db *repository.Database
}

// NewHealthHandler creates a new HealthHandler instance
func NewHealthHandler(db *repository.Database) *HealthHandler {
	return &HealthHandler{
		db: db,
	}
}

// HealthResponse represents the health check response
type HealthResponse struct {
	Status    string    `json:"status"`
	Database  string    `json:"database"`
	Timestamp time.Time `json:"timestamp"`
}

// HandleHealth handles GET /health
// Checks database connectivity and returns status
func (h *HealthHandler) HandleHealth(w http.ResponseWriter, r *http.Request) {
	// Only allow GET method
	if r.Method != http.MethodGet {
		models.RespondWithError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Method not allowed", nil)
		return
	}

	// Check database connectivity
	dbStatus := "connected"
	overallStatus := "healthy"
	statusCode := http.StatusOK

	err := h.db.Ping(r.Context())
	if err != nil {
		dbStatus = "disconnected"
		overallStatus = "unhealthy"
		statusCode = http.StatusServiceUnavailable
	}

	response := HealthResponse{
		Status:    overallStatus,
		Database:  dbStatus,
		Timestamp: time.Now().UTC(),
	}

	models.RespondWithJSON(w, statusCode, response)
}
