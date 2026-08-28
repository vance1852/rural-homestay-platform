package domain

import (
	"errors"
	"time"
)

// Review represents a guest's review of a property.
type Review struct {
	ID             int64
	BookingID      int64
	ReviewerUserID int64
	Rating         int
	Comment        string
	HostReply      string
	CreatedAt      time.Time
}

// Validate checks if review data is valid.
func (r *Review) Validate() error {
	if r.BookingID <= 0 {
		return errors.New("invalid booking ID")
	}
	if r.ReviewerUserID <= 0 {
		return errors.New("invalid reviewer user ID")
	}
	if r.Rating < 1 || r.Rating > 5 {
		return errors.New("rating must be between 1 and 5")
	}
	if r.Comment == "" {
		return errors.New("comment is required")
	}
	return nil
}

// AddHostReply adds a host's reply to the review.
func (r *Review) AddHostReply(reply string) error {
	if reply == "" {
		return errors.New("host reply cannot be empty")
	}
	if r.HostReply != "" {
		return errors.New("host reply already exists")
	}
	r.HostReply = reply
	return nil
}
