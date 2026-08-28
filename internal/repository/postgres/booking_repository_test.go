package postgres

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/vance1852/rural-homestay-platform/internal/domain"
)

func TestBookingRepository_CreateAndGet(t *testing.T) {
	t.Skip("Integration test - requires database")

	db, err := New("postgres://test:test@localhost:5432/test_db?sslmode=disable")
	if err != nil {
		t.Fatalf("failed to connect to database: %v", err)
	}
	defer db.Close()

	repo := NewBookingRepository(db)
	ctx := context.Background()

	now := time.Now()
	booking := &domain.Booking{
		PropertyID:     1,
		GuestUserID:    1,
		CheckinDate:    now,
		CheckoutDate:   now.AddDate(0, 0, 2),
		TotalAmount:    20000,
		Status:         domain.BookingStatusPending,
		IdempotencyKey: "test-key-1",
		Version:        0,
		CreatedAt:      now,
	}

	err = db.WithTx(ctx, func(tx *sql.Tx) error {
		return repo.Create(ctx, tx, booking)
	})
	if err != nil {
		t.Fatalf("failed to create booking: %v", err)
	}

	if booking.ID == 0 {
		t.Error("expected booking ID to be set")
	}

	retrieved, err := repo.GetByID(ctx, booking.ID)
	if err != nil {
		t.Fatalf("failed to get booking: %v", err)
	}

	if retrieved.Status != booking.Status {
		t.Errorf("status = %v, want %v", retrieved.Status, booking.Status)
	}
	if retrieved.TotalAmount != booking.TotalAmount {
		t.Errorf("totalAmount = %v, want %v", retrieved.TotalAmount, booking.TotalAmount)
	}
}

func TestBookingRepository_UpdateWithOptimisticLocking(t *testing.T) {
	t.Skip("Integration test - requires database")
}

func TestBookingRepository_GetByIdempotencyKey(t *testing.T) {
	t.Skip("Integration test - requires database")
}

func TestBookingRepository_ListWithFilters(t *testing.T) {
	t.Skip("Integration test - requires database")
}

func TestBookingRepository_ListPendingExpired(t *testing.T) {
	t.Skip("Integration test - requires database")
}

func TestBookingRepository_ConcurrentUpdate(t *testing.T) {
	t.Skip("Integration test - requires database")
}
