package domain

import (
	"errors"
	"time"
)

// Role represents user roles in the system.
type Role string

const (
	RoleHost  Role = "host"
	RoleGuest Role = "guest"
	RoleAdmin Role = "admin"
)

// ValidRoles returns all valid roles.
func ValidRoles() []Role {
	return []Role{RoleHost, RoleGuest, RoleAdmin}
}

// IsValid checks if the role is valid.
func (r Role) IsValid() bool {
	for _, valid := range ValidRoles() {
		if r == valid {
			return true
		}
	}
	return false
}

// User represents a system user.
type User struct {
	ID             int64
	Username       string
	PasswordHash   string
	Role           Role
	SessionVersion int
	CreatedAt      time.Time
}

// Session represents an active user session.
type Session struct {
	ID             string
	UserID         int64
	SessionVersion int
	CreatedAt      time.Time
	ExpiresAt      time.Time
}

// IsExpired checks if the session has expired.
func (s *Session) IsExpired(now time.Time) bool {
	return now.After(s.ExpiresAt)
}

// Validate checks if user data is valid.
func (u *User) Validate() error {
	if u.Username == "" {
		return errors.New("username is required")
	}
	if u.PasswordHash == "" {
		return errors.New("password hash is required")
	}
	if !u.Role.IsValid() {
		return errors.New("invalid role")
	}
	return nil
}
