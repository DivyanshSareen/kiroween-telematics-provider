package service

import (
	"fleet-auth-service/internal/client"
	"fleet-auth-service/internal/models"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
)

// auditService implements the AuditService interface
type auditService struct {
	supabaseClient *client.SupabaseClient
}

// NewAuditService creates a new audit service
func NewAuditService(supabaseClient *client.SupabaseClient) AuditService {
	return &auditService{
		supabaseClient: supabaseClient,
	}
}

// LogAuthenticationAttempt logs an authentication attempt
func (s *auditService) LogAuthenticationAttempt(userID, outcome, details string) {
	s.LogAuthenticationAttemptWithIP(userID, outcome, details, "")
}

// LogAuthenticationAttemptWithIP logs an authentication attempt with IP address
func (s *auditService) LogAuthenticationAttemptWithIP(userID, outcome, details, ipAddress string) {
	action := models.ActionLogin
	if outcome == models.OutcomeFailure {
		action = models.ActionLoginFailed
	}

	event := models.AuditEvent{
		ID:        uuid.New().String(),
		UserID:    userID,
		Action:    action,
		Resource:  "authentication",
		Outcome:   outcome,
		Details:   details,
		IPAddress: ipAddress,
		Timestamp: time.Now(),
	}

	if err := s.storeAuditEvent(event); err != nil {
		log.Printf("Failed to store audit event: %v", err)
	}

	// Also log to stdout for immediate visibility
	log.Printf("AUDIT: %s - User: %s, Action: %s, Outcome: %s, Details: %s, IP: %s",
		event.Timestamp.Format(time.RFC3339),
		event.UserID,
		event.Action,
		event.Outcome,
		event.Details,
		event.IPAddress)
}

// LogAuthorizationFailure logs an authorization failure
func (s *auditService) LogAuthorizationFailure(userID, resource, action string) {
	s.LogAuthorizationFailureWithIP(userID, resource, action, "")
}

// LogAuthorizationFailureWithIP logs an authorization failure with IP address
func (s *auditService) LogAuthorizationFailureWithIP(userID, resource, action, ipAddress string) {
	event := models.AuditEvent{
		ID:        uuid.New().String(),
		UserID:    userID,
		Action:    models.ActionAuthorizationFailed,
		Resource:  resource,
		Outcome:   models.OutcomeFailure,
		Details:   action,
		IPAddress: ipAddress,
		Timestamp: time.Now(),
	}

	if err := s.storeAuditEvent(event); err != nil {
		log.Printf("Failed to store audit event: %v", err)
	}

	log.Printf("AUDIT: %s - User: %s, Action: %s, Resource: %s, Details: %s, IP: %s",
		event.Timestamp.Format(time.RFC3339),
		event.UserID,
		event.Action,
		event.Resource,
		event.Details,
		event.IPAddress)
}

// LogAccountManagement logs account management actions
func (s *auditService) LogAccountManagement(managerID, action, targetUserID string) {
	s.LogAccountManagementWithIP(managerID, action, targetUserID, "")
}

// LogAccountManagementWithIP logs account management actions with IP address
func (s *auditService) LogAccountManagementWithIP(managerID, action, targetUserID, ipAddress string) {
	event := models.AuditEvent{
		ID:        uuid.New().String(),
		UserID:    managerID,
		Action:    action,
		Resource:  "user_management",
		Outcome:   models.OutcomeSuccess,
		Details:   targetUserID,
		IPAddress: ipAddress,
		Timestamp: time.Now(),
	}

	if err := s.storeAuditEvent(event); err != nil {
		log.Printf("Failed to store audit event: %v", err)
	}

	log.Printf("AUDIT: %s - Manager: %s, Action: %s, Target: %s, IP: %s",
		event.Timestamp.Format(time.RFC3339),
		event.UserID,
		event.Action,
		event.Details,
		event.IPAddress)
}

// QueryAuditTrail queries audit events with filtering capabilities
func (s *auditService) QueryAuditTrail(filters models.AuditFilters) ([]models.AuditEvent, error) {
	// TODO: Implement database query when audit_events table is created
	// For now, return empty slice as this is a placeholder implementation
	// The database schema and table creation will be handled in task 8.2

	log.Printf("QueryAuditTrail called with filters: UserID=%s, Action=%s, Resource=%s, Outcome=%s, StartTime=%v, EndTime=%v, Limit=%d, Offset=%d",
		filters.UserID, filters.Action, filters.Resource, filters.Outcome,
		filters.StartTime, filters.EndTime, filters.Limit, filters.Offset)

	// Validate filters
	if err := s.validateAuditFilters(filters); err != nil {
		return nil, fmt.Errorf("invalid filters: %w", err)
	}

	// Return empty slice for now - will be implemented with proper database queries
	// When implemented, this will:
	// 1. Build SQL query with WHERE clauses based on filters
	// 2. Apply ordering by timestamp DESC
	// 3. Apply LIMIT and OFFSET for pagination
	// 4. Execute query and return results
	return []models.AuditEvent{}, nil
}

// storeAuditEvent stores an audit event in the database
func (s *auditService) storeAuditEvent(event models.AuditEvent) error {
	// TODO: Implement database storage when audit_events table is created
	// For now, we'll just log the event - the database schema will be handled in task 8.2

	log.Printf("AUDIT_STORE: ID=%s, UserID=%s, Action=%s, Resource=%s, Outcome=%s, Details=%s, IP=%s, Timestamp=%s",
		event.ID, event.UserID, event.Action, event.Resource, event.Outcome,
		event.Details, event.IPAddress, event.Timestamp.Format(time.RFC3339))

	return nil
}

// QueryUserAuditTrail queries audit events for a specific user
func (s *auditService) QueryUserAuditTrail(userID string, limit int) ([]models.AuditEvent, error) {
	filters := models.AuditFilters{
		UserID: userID,
		Limit:  limit,
	}
	return s.QueryAuditTrail(filters)
}

// QueryRecentAuditEvents queries the most recent audit events
func (s *auditService) QueryRecentAuditEvents(limit int) ([]models.AuditEvent, error) {
	if limit <= 0 {
		limit = 50 // Default limit
	}

	filters := models.AuditFilters{
		Limit: limit,
	}
	return s.QueryAuditTrail(filters)
}

// QueryFailedAuthenticationAttempts queries failed authentication attempts within a time range
func (s *auditService) QueryFailedAuthenticationAttempts(startTime, endTime time.Time, limit int) ([]models.AuditEvent, error) {
	filters := models.AuditFilters{
		Action:    models.ActionLoginFailed,
		Outcome:   models.OutcomeFailure,
		StartTime: startTime,
		EndTime:   endTime,
		Limit:     limit,
	}
	return s.QueryAuditTrail(filters)
}

// QueryAuthorizationFailures queries authorization failures within a time range
func (s *auditService) QueryAuthorizationFailures(startTime, endTime time.Time, limit int) ([]models.AuditEvent, error) {
	filters := models.AuditFilters{
		Action:    models.ActionAuthorizationFailed,
		Outcome:   models.OutcomeFailure,
		StartTime: startTime,
		EndTime:   endTime,
		Limit:     limit,
	}
	return s.QueryAuditTrail(filters)
}

// QueryAccountManagementEvents queries account management events for a specific manager
func (s *auditService) QueryAccountManagementEvents(managerID string, startTime, endTime time.Time, limit int) ([]models.AuditEvent, error) {
	filters := models.AuditFilters{
		UserID:    managerID,
		Resource:  "user_management",
		StartTime: startTime,
		EndTime:   endTime,
		Limit:     limit,
	}
	return s.QueryAuditTrail(filters)
}

// validateAuditFilters validates the audit filters
func (s *auditService) validateAuditFilters(filters models.AuditFilters) error {
	// Validate time range
	if !filters.StartTime.IsZero() && !filters.EndTime.IsZero() {
		if filters.StartTime.After(filters.EndTime) {
			return fmt.Errorf("start time cannot be after end time")
		}
	}

	// Validate limit
	if filters.Limit < 0 {
		return fmt.Errorf("limit cannot be negative")
	}
	if filters.Limit > 1000 {
		return fmt.Errorf("limit cannot exceed 1000")
	}

	// Validate offset
	if filters.Offset < 0 {
		return fmt.Errorf("offset cannot be negative")
	}

	// Validate action if provided
	if filters.Action != "" {
		validActions := []string{
			models.ActionLogin,
			models.ActionLoginFailed,
			models.ActionLogout,
			models.ActionRegister,
			models.ActionPasswordReset,
			models.ActionCreateDriver,
			models.ActionDeactivateDriver,
			models.ActionResetDriverPassword,
			models.ActionAuthorizationFailed,
		}

		isValid := false
		for _, validAction := range validActions {
			if filters.Action == validAction {
				isValid = true
				break
			}
		}

		if !isValid {
			return fmt.Errorf("invalid action: %s", filters.Action)
		}
	}

	// Validate outcome if provided
	if filters.Outcome != "" {
		if filters.Outcome != models.OutcomeSuccess && filters.Outcome != models.OutcomeFailure {
			return fmt.Errorf("invalid outcome: %s", filters.Outcome)
		}
	}

	return nil
}
