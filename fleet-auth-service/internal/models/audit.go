package models

import (
	"time"
)

// AuditEvent represents a security audit event
type AuditEvent struct {
	ID        string    `json:"id" db:"id"`
	UserID    string    `json:"user_id" db:"user_id"`
	Action    string    `json:"action" db:"action"`
	Resource  string    `json:"resource" db:"resource"`
	Outcome   string    `json:"outcome" db:"outcome"`
	Details   string    `json:"details" db:"details"`
	IPAddress string    `json:"ip_address" db:"ip_address"`
	Timestamp time.Time `json:"timestamp" db:"timestamp"`
}

// AuditFilters represents filters for querying audit events
type AuditFilters struct {
	UserID    string    `json:"user_id,omitempty"`
	Action    string    `json:"action,omitempty"`
	Resource  string    `json:"resource,omitempty"`
	Outcome   string    `json:"outcome,omitempty"`
	StartTime time.Time `json:"start_time,omitempty"`
	EndTime   time.Time `json:"end_time,omitempty"`
	Limit     int       `json:"limit,omitempty"`
	Offset    int       `json:"offset,omitempty"`
}

// Common audit actions
const (
	ActionLogin               = "login"
	ActionLoginFailed         = "login_failed"
	ActionLogout              = "logout"
	ActionRegister            = "register"
	ActionPasswordReset       = "password_reset"
	ActionCreateDriver        = "create_driver"
	ActionDeactivateDriver    = "deactivate_driver"
	ActionResetDriverPassword = "reset_driver_password"
	ActionAuthorizationFailed = "authorization_failed"
)

// Common audit outcomes
const (
	OutcomeSuccess = "success"
	OutcomeFailure = "failure"
)
