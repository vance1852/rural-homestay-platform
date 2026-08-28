package domain

import (
	"testing"
	"time"
)

func TestBooking_Validate(t *testing.T) {
	now := time.Now()
	tests := []struct {
		name    string
		booking *Booking
		wantErr bool
	}{
		{
			name: "valid booking",
			booking: &Booking{
				ID:             1,
				PropertyID:     1,
				GuestUserID:    1,
				CheckinDate:    now,
				CheckoutDate:   now.AddDate(0, 0, 2),
				TotalAmount:    20000,
				Status:         BookingStatusPending,
				IdempotencyKey: "key1",
				Version:        0,
			},
			wantErr: false,
		},
		{
			name: "checkout before checkin",
			booking: &Booking{
				ID:             1,
				PropertyID:     1,
				GuestUserID:    1,
				CheckinDate:    now.AddDate(0, 0, 2),
				CheckoutDate:   now,
				TotalAmount:    20000,
				Status:         BookingStatusPending,
				IdempotencyKey: "key1",
				Version:        0,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.booking.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Booking.Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestBooking_StateTransitions(t *testing.T) {
	now := time.Now()

	t.Run("confirm pending booking", func(t *testing.T) {
		booking := &Booking{Status: BookingStatusPending}
		if err := booking.Confirm(); err != nil {
			t.Errorf("Confirm() error = %v", err)
		}
		if booking.Status != BookingStatusConfirmed {
			t.Errorf("expected status %v, got %v", BookingStatusConfirmed, booking.Status)
		}
	})

	t.Run("cannot confirm confirmed booking", func(t *testing.T) {
		booking := &Booking{Status: BookingStatusConfirmed}
		if err := booking.Confirm(); err == nil {
			t.Error("expected error when confirming confirmed booking")
		}
	})

	t.Run("cancel with valid time", func(t *testing.T) {
		booking := &Booking{
			Status:      BookingStatusPending,
			CheckinDate: now.Add(48 * time.Hour),
		}
		if err := booking.Cancel(now); err != nil {
			t.Errorf("Cancel() error = %v", err)
		}
		if booking.Status != BookingStatusCancelled {
			t.Errorf("expected status %v, got %v", BookingStatusCancelled, booking.Status)
		}
	})

	t.Run("cannot cancel within 24 hours", func(t *testing.T) {
		booking := &Booking{
			Status:      BookingStatusPending,
			CheckinDate: now.Add(12 * time.Hour),
		}
		if err := booking.Cancel(now); err == nil {
			t.Error("expected error when cancelling within 24 hours")
		}
	})
}

func TestCalculateTotalAmount(t *testing.T) {
	now := time.Now()
	tests := []struct {
		name          string
		pricePerNight int64
		checkin       time.Time
		checkout      time.Time
		want          int64
		wantErr       bool
	}{
		{
			name:          "two nights",
			pricePerNight: 10000,
			checkin:       now,
			checkout:      now.AddDate(0, 0, 2),
			want:          20000,
			wantErr:       false,
		},
		{
			name:          "invalid dates",
			pricePerNight: 10000,
			checkin:       now,
			checkout:      now,
			want:          0,
			wantErr:       true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := CalculateTotalAmount(tt.pricePerNight, tt.checkin, tt.checkout)
			if (err != nil) != tt.wantErr {
				t.Errorf("CalculateTotalAmount() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("CalculateTotalAmount() = %v, want %v", got, tt.want)
			}
		})
	}
}
