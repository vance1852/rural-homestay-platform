package domain

import (
	"errors"
	"time"
)

// PropertyStatus represents the status of a property listing.
type PropertyStatus string

const (
	PropertyStatusDraft     PropertyStatus = "draft"
	PropertyStatusActive    PropertyStatus = "active"
	PropertyStatusSuspended PropertyStatus = "suspended"
)

// Property represents a homestay property listing.
type Property struct {
	ID           int64
	OwnerUserID  int64
	Name         string
	Location     string
	Capacity     int
	PricePerNight int64 // in cents
	Status       PropertyStatus
	CreatedAt    time.Time
}

// Validate checks if property data is valid.
func (p *Property) Validate() error {
	if p.OwnerUserID <= 0 {
		return errors.New("invalid owner user ID")
	}
	if p.Name == "" {
		return errors.New("property name is required")
	}
	if p.Location == "" {
		return errors.New("location is required")
	}
	if p.Capacity <= 0 {
		return errors.New("capacity must be positive")
	}
	if p.PricePerNight <= 0 {
		return errors.New("price per night must be positive")
	}
	if !p.IsValidStatus() {
		return errors.New("invalid property status")
	}
	return nil
}

// IsValidStatus checks if the status is valid.
func (p *Property) IsValidStatus() bool {
	return p.Status == PropertyStatusDraft ||
		p.Status == PropertyStatusActive ||
		p.Status == PropertyStatusSuspended
}

// CanAcceptBooking checks if the property can accept new bookings.
func (p *Property) CanAcceptBooking() bool {
	return p.Status == PropertyStatusActive
}

// Activate changes the property status to active.
func (p *Property) Activate() error {
	if p.Status != PropertyStatusDraft && p.Status != PropertyStatusSuspended {
		return errors.New("can only activate draft or suspended properties")
	}
	p.Status = PropertyStatusActive
	return nil
}

// Suspend changes the property status to suspended.
func (p *Property) Suspend() error {
	if p.Status != PropertyStatusActive {
		return errors.New("can only suspend active properties")
	}
	p.Status = PropertyStatusSuspended
	return nil
}
