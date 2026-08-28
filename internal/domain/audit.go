package domain

import (
	"errors"
	"time"
)

// AuditAction represents the type of action being audited.
type AuditAction string

const (
	AuditActionCreate AuditAction = "create"
	AuditActionUpdate AuditAction = "update"
	AuditActionDelete AuditAction = "delete"
)

// AuditResult represents the result of an audited action.
type AuditResult string

const (
	AuditResultSuccess AuditResult = "success"
	AuditResultFailure AuditResult = "failure"
)

// AuditLog represents an audit log entry.
type AuditLog struct {
	ID         int64
	UserID     *int64 // nullable for system actions
	EntityType string
	EntityID   int64
	Action     AuditAction
	Result     AuditResult
	RequestID  string
	CreatedAt  time.Time
}

// Validate checks if audit log data is valid.
func (a *AuditLog) Validate() error {
	if a.EntityType == "" {
		return errors.New("entity type is required")
	}
	if a.EntityID <= 0 {
		return errors.New("invalid entity ID")
	}
	if !a.IsValidAction() {
		return errors.New("invalid audit action")
	}
	if !a.IsValidResult() {
		return errors.New("invalid audit result")
	}
	if a.RequestID == "" {
		return errors.New("request ID is required")
	}
	return nil
}

// IsValidAction checks if the action is valid.
func (a *AuditLog) IsValidAction() bool {
	return a.Action == AuditActionCreate ||
		a.Action == AuditActionUpdate ||
		a.Action == AuditActionDelete
}

// IsValidResult checks if the result is valid.
func (a *AuditLog) IsValidResult() bool {
	return a.Result == AuditResultSuccess ||
		a.Result == AuditResultFailure
}
