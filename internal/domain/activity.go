package domain

import (
	"errors"
	"time"
)

// ActivityStatus represents the status of an activity.
type ActivityStatus string

const (
	ActivityStatusOpen      ActivityStatus = "open"
	ActivityStatusClosed    ActivityStatus = "closed"
	ActivityStatusCancelled ActivityStatus = "cancelled"
)

// Activity represents a local activity or event.
type Activity struct {
	ID                  int64
	OrganizerUserID     int64
	Name                string
	Description         string
	StartTime           time.Time
	Capacity            int
	CurrentParticipants int
	Status              ActivityStatus
	CreatedAt           time.Time
}

// Validate checks if activity data is valid.
func (a *Activity) Validate() error {
	if a.OrganizerUserID <= 0 {
		return errors.New("invalid organizer user ID")
	}
	if a.Name == "" {
		return errors.New("activity name is required")
	}
	if a.Capacity <= 0 {
		return errors.New("capacity must be positive")
	}
	if a.CurrentParticipants < 0 {
		return errors.New("current participants cannot be negative")
	}
	if a.CurrentParticipants > a.Capacity {
		return errors.New("current participants cannot exceed capacity")
	}
	if !a.IsValidStatus() {
		return errors.New("invalid activity status")
	}
	return nil
}

// IsValidStatus checks if the status is valid.
func (a *Activity) IsValidStatus() bool {
	return a.Status == ActivityStatusOpen ||
		a.Status == ActivityStatusClosed ||
		a.Status == ActivityStatusCancelled
}

// HasAvailableSlots checks if the activity has available slots.
func (a *Activity) HasAvailableSlots() bool {
	return a.CurrentParticipants < a.Capacity
}

// CanRegister checks if new participants can register.
func (a *Activity) CanRegister() bool {
	return a.Status == ActivityStatusOpen && a.HasAvailableSlots()
}

// Close closes the activity to new registrations.
func (a *Activity) Close() error {
	if a.Status != ActivityStatusOpen {
		return errors.New("can only close open activities")
	}
	a.Status = ActivityStatusClosed
	return nil
}

// Cancel cancels the activity.
func (a *Activity) Cancel() error {
	if a.Status == ActivityStatusCancelled {
		return errors.New("activity is already cancelled")
	}
	a.Status = ActivityStatusCancelled
	return nil
}

// RegistrationStatus represents the status of an activity registration.
type RegistrationStatus string

const (
	RegistrationStatusRegistered RegistrationStatus = "registered"
	RegistrationStatusWaitlist   RegistrationStatus = "waitlist"
	RegistrationStatusCancelled  RegistrationStatus = "cancelled"
)

// ActivityRegistration represents a user's registration for an activity.
type ActivityRegistration struct {
	ID           int64
	ActivityID   int64
	UserID       int64
	Status       RegistrationStatus
	RegisteredAt time.Time
}

// Validate checks if registration data is valid.
func (r *ActivityRegistration) Validate() error {
	if r.ActivityID <= 0 {
		return errors.New("invalid activity ID")
	}
	if r.UserID <= 0 {
		return errors.New("invalid user ID")
	}
	if !r.IsValidStatus() {
		return errors.New("invalid registration status")
	}
	return nil
}

// IsValidStatus checks if the status is valid.
func (r *ActivityRegistration) IsValidStatus() bool {
	return r.Status == RegistrationStatusRegistered ||
		r.Status == RegistrationStatusWaitlist ||
		r.Status == RegistrationStatusCancelled
}

// Cancel cancels the registration.
func (r *ActivityRegistration) Cancel() error {
	if r.Status == RegistrationStatusCancelled {
		return errors.New("registration is already cancelled")
	}
	r.Status = RegistrationStatusCancelled
	return nil
}
