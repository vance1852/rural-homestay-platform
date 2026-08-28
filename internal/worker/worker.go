package worker

import (
	"context"
	"database/sql"
	"log"
	"time"

	"github.com/vance1852/rural-homestay-platform/internal/domain"
	"github.com/vance1852/rural-homestay-platform/internal/repository"
	"github.com/vance1852/rural-homestay-platform/internal/repository/postgres"
)

type Worker struct {
	db          *postgres.DB
	bookingRepo repository.BookingRepository
	interval    time.Duration
}

func NewWorker(db *postgres.DB, bookingRepo repository.BookingRepository, interval time.Duration) *Worker {
	return &Worker{db: db, bookingRepo: bookingRepo, interval: interval}
}

func (w *Worker) Start(ctx context.Context) error {
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	log.Println("worker started")

	for {
		select {
		case <-ctx.Done():
			log.Println("worker stopped")
			return nil
		case <-ticker.C:
			if err := w.processPendingBookings(ctx); err != nil {
				log.Printf("worker error: %v", err)
			}
		}
	}
}

func (w *Worker) processPendingBookings(ctx context.Context) error {
	expiredBefore := time.Now().Add(-30 * time.Minute).Format(time.RFC3339)
	bookings, err := w.bookingRepo.ListPendingExpired(ctx, expiredBefore)
	if err != nil {
		return err
	}

	for _, booking := range bookings {
		if err := w.expireBooking(ctx, booking); err != nil {
			log.Printf("failed to expire booking %d: %v", booking.ID, err)
		}
	}

	return nil
}

func (w *Worker) expireBooking(ctx context.Context, booking *domain.Booking) error {
	return w.db.WithTx(ctx, func(tx *sql.Tx) error {
		current, err := w.bookingRepo.GetByIDForUpdate(ctx, tx, booking.ID)
		if err != nil {
			return err
		}
		if current.Status != domain.BookingStatusPending {
			return nil
		}
		current.Status = domain.BookingStatusCancelled
		return w.bookingRepo.Update(ctx, tx, current)
	})
}
