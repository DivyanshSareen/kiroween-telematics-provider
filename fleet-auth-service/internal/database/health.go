package database

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// HealthStatus represents the health status of the database
type HealthStatus struct {
	Status       string                 `json:"status"`
	Message      string                 `json:"message"`
	Timestamp    time.Time              `json:"timestamp"`
	Details      map[string]interface{} `json:"details,omitempty"`
	ResponseTime time.Duration          `json:"response_time"`
}

// HealthChecker provides database health checking functionality
type HealthChecker struct {
	db      *sql.DB
	timeout time.Duration
}

// NewHealthChecker creates a new database health checker
func NewHealthChecker(db *sql.DB, timeout time.Duration) *HealthChecker {
	if timeout == 0 {
		timeout = 5 * time.Second
	}

	return &HealthChecker{
		db:      db,
		timeout: timeout,
	}
}

// CheckHealth performs a comprehensive database health check
func (h *HealthChecker) CheckHealth() *HealthStatus {
	start := time.Now()

	ctx, cancel := context.WithTimeout(context.Background(), h.timeout)
	defer cancel()

	status := &HealthStatus{
		Timestamp: start,
		Details:   make(map[string]interface{}),
	}

	// Test basic connectivity
	if err := h.db.PingContext(ctx); err != nil {
		status.Status = "unhealthy"
		status.Message = fmt.Sprintf("Database ping failed: %v", err)
		status.ResponseTime = time.Since(start)
		return status
	}

	// Test query execution
	var result int
	query := "SELECT 1"
	if err := h.db.QueryRowContext(ctx, query).Scan(&result); err != nil {
		status.Status = "unhealthy"
		status.Message = fmt.Sprintf("Database query failed: %v", err)
		status.ResponseTime = time.Since(start)
		return status
	}

	// Get connection statistics
	stats := h.db.Stats()
	status.Details["connection_stats"] = map[string]interface{}{
		"max_open_connections": stats.MaxOpenConnections,
		"open_connections":     stats.OpenConnections,
		"in_use":               stats.InUse,
		"idle":                 stats.Idle,
		"wait_count":           stats.WaitCount,
		"wait_duration":        stats.WaitDuration.String(),
	}

	// Check migration status
	migrationStatus, err := h.checkMigrationStatus(ctx)
	if err != nil {
		status.Details["migration_error"] = err.Error()
	} else {
		status.Details["migrations"] = migrationStatus
	}

	status.Status = "healthy"
	status.Message = "Database is healthy"
	status.ResponseTime = time.Since(start)

	return status
}

// checkMigrationStatus checks if all migrations are applied
func (h *HealthChecker) checkMigrationStatus(ctx context.Context) (map[string]interface{}, error) {
	// Check if schema_migrations table exists
	var exists bool
	query := `
		SELECT EXISTS (
			SELECT FROM information_schema.tables 
			WHERE table_schema = 'public' 
			AND table_name = 'schema_migrations'
		)
	`

	if err := h.db.QueryRowContext(ctx, query).Scan(&exists); err != nil {
		return nil, fmt.Errorf("failed to check schema_migrations table: %w", err)
	}

	if !exists {
		return map[string]interface{}{
			"status":  "not_initialized",
			"message": "schema_migrations table does not exist",
		}, nil
	}

	// Count applied migrations
	var count int
	countQuery := "SELECT COUNT(*) FROM schema_migrations"
	if err := h.db.QueryRowContext(ctx, countQuery).Scan(&count); err != nil {
		return nil, fmt.Errorf("failed to count migrations: %w", err)
	}

	return map[string]interface{}{
		"status":             "initialized",
		"applied_migrations": count,
	}, nil
}

// CheckTables verifies that required tables exist
func (h *HealthChecker) CheckTables(requiredTables []string) map[string]bool {
	results := make(map[string]bool)

	for _, table := range requiredTables {
		var exists bool
		query := `
			SELECT EXISTS (
				SELECT FROM information_schema.tables 
				WHERE table_schema = 'public' 
				AND table_name = $1
			)
		`

		err := h.db.QueryRow(query, table).Scan(&exists)
		results[table] = err == nil && exists
	}

	return results
}
