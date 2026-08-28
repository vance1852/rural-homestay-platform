package domain

import (
	"errors"
	"time"
)

// BookingStatus represents the status of a booking.
type BookingStatus string

const (
	BookingStatusPending    BookingStatus = "pending"
	BookingStatusConfirmed  BookingStatus = "confirmed"
	BookingStatusCheckedIn  BookingStatus = "checked_in"
	BookingStatusCompleted  BookingStatus = "completed"
	BookingStatusCancelled  BookingStatus = "cancelled"
)

// Booking represents a property booking order.
type Booking struct {
	ID             int64
	PropertyID     int64
	GuestUserID    int64
	CheckinDate    time.Time
	CheckoutDate   time.Time
	TotalAmount    int64 // in cents
	Status         BookingStatus
	IdempotencyKey string
	Version        int
	CreatedAt      time.Time
}

// Validate checks if booking data is valid.
func (b *Booking) Validate() error {
	if b.PropertyID <= 0 {
		return errors.New("invalid property ID")
	}
	if b.GuestUserID <= 0 {
		return errors.New("invalid guest user ID")
	}
	if b.CheckoutDate.Before(b.CheckinDate) || b.CheckoutDate.Equal(b.CheckinDate) {
		return errors.New("checkout date must be after checkin date")
	}
	if b.TotalAmount <= 0 {
		return errors.New("total amount must be positive")
	}
	if b.IdempotencyKey == "" {
		return errors.New("idempotency key is required")
	}
	if !b.IsValidStatus() {
		return errors.New("invalid booking status")
	}
	return nil
}

// IsValidStatus checks if the status is valid.
func (b *Booking) IsValidStatus() bool {
	return b.Status == BookingStatusPending ||
		b.Status == BookingStatusConfirmed ||
		b.Status == BookingStatusCheckedIn ||
		b.Status == BookingStatusCompleted ||
		b.Status == BookingStatusCancelled
}

// Confirm transitions booking to confirmed status.
func (b *Booking) Confirm() error {
	if b.Status != BookingStatusPending {
		return errors.New("can only confirm pending bookings")
	}
	b.Status = BookingStatusConfirmed
	return nil
}

// CheckIn transitions booking to checked-in status.
func (b *Booking) CheckIn() error {
	if b.Status != BookingStatusConfirmed {
		return errors.New("can only check in confirmed bookings")
	}
	b.Status = BookingStatusCheckedIn
	return nil
}

// Complete transitions booking to completed status.
func (b *Booking) Complete() error {
	if b.Status != BookingStatusCheckedIn {
		return errors.New("can only complete checked-in bookings")
	}
	b.Status = BookingStatusCompleted
	return nil
}

// Cancel transitions booking to cancelled status.
func (b *Booking) Cancel(now time.Time) error {
	if b.Status == BookingStatusCompleted || b.Status == BookingStatusCancelled {
		return errors.New("cannot cancel completed or already cancelled bookings")
	}
	// Must cancel at least 24 hours before checkin
	hoursUntilCheckin := b.CheckinDate.Sub(now).Hours()
	if hoursUntilCheckin < 24 {
		return errors.New("must cancel at least 24 hours before checkin")
	}
	b.Status = BookingStatusCancelled
	return nil
}

// CalculateTotalAmount calculates the total booking amount.
func CalculateTotalAmount(pricePerNight int64, checkin, checkout time.Time) (int64, error) {
	if checkout.Before(checkin) || checkout.Equal(checkin) {
		return 0, errors.New("checkout must be after checkin")
	}
	nights := int64(checkout.Sub(checkin).Hours() / 24)
	if nights <= 0 {
		return 0, errors.New("booking must be at least one night")
	}
	return pricePerNight * nights, nil
}
