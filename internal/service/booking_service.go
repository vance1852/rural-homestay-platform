package service

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/vance1852/rural-homestay-platform/internal/domain"
	"github.com/vance1852/rural-homestay-platform/internal/repository"
	"github.com/vance1852/rural-homestay-platform/internal/repository/postgres"
)

type BookingService struct {
	db          *postgres.DB
	bookingRepo repository.BookingRepository
	propertyRepo repository.PropertyRepository
	auditRepo   repository.AuditRepository
}

func NewBookingService(db *postgres.DB, bookingRepo repository.BookingRepository, propertyRepo repository.PropertyRepository, auditRepo repository.AuditRepository) *BookingService {
	return &BookingService{db: db, bookingRepo: bookingRepo, propertyRepo: propertyRepo, auditRepo: auditRepo}
}

func (s *BookingService) CreateBooking(ctx context.Context, propertyID, guestUserID int64, checkinDate, checkoutDate time.Time, requestID string) (*domain.Booking, error) {
	property, err := s.propertyRepo.GetByID(ctx, propertyID)
	if err != nil {
		return nil, fmt.Errorf("failed to get property: %w", err)
	}
	if !property.CanAcceptBooking() {
		return nil, fmt.Errorf("property cannot accept bookings")
	}
	totalAmount, err := domain.CalculateTotalAmount(property.PricePerNight, checkinDate, checkoutDate)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate total amount: %w", err)
	}
	idempotencyKey := uuid.New().String()
	booking := &domain.Booking{
		PropertyID:     propertyID,
		GuestUserID:    guestUserID,
		CheckinDate:    checkinDate,
		CheckoutDate:   checkoutDate,
		TotalAmount:    totalAmount,
		Status:         domain.BookingStatusPending,
		IdempotencyKey: idempotencyKey,
		Version:        0,
		CreatedAt:      time.Now(),
	}
	if err := booking.Validate(); err != nil {
		return nil, fmt.Errorf("invalid booking: %w", err)
	}
	var createdBooking *domain.Booking
	err = s.db.WithTx(ctx, func(tx *sql.Tx) error {
		if err := s.bookingRepo.Create(ctx, tx, booking); err != nil {
			return fmt.Errorf("failed to create booking: %w", err)
		}
		auditLog := &domain.AuditLog{
			UserID:     &guestUserID,
			EntityType: "booking",
			EntityID:   booking.ID,
			Action:     domain.AuditActionCreate,
			Result:     domain.AuditResultSuccess,
			RequestID:  requestID,
			CreatedAt:  time.Now(),
		}
		if err := s.auditRepo.Create(ctx, tx, auditLog); err != nil {
			return fmt.Errorf("failed to create audit log: %w", err)
		}
		createdBooking = booking
		return nil
	})
	if err != nil {
		return nil, err
	}
	return createdBooking, nil
}

func (s *BookingService) ConfirmBooking(ctx context.Context, bookingID, userID int64, requestID string) error {
	return s.db.WithTx(ctx, func(tx *sql.Tx) error {
		booking, err := s.bookingRepo.GetByIDForUpdate(ctx, tx, bookingID)
		if err != nil {
			return fmt.Errorf("failed to get booking: %w", err)
		}
		if err := booking.Confirm(); err != nil {
			return err
		}
		if err := s.bookingRepo.Update(ctx, tx, booking); err != nil {
			return fmt.Errorf("failed to update booking: %w", err)
		}
		auditLog := &domain.AuditLog{
			UserID:     &userID,
			EntityType: "booking",
			EntityID:   bookingID,
			Action:     domain.AuditActionUpdate,
			Result:     domain.AuditResultSuccess,
			RequestID:  requestID,
			CreatedAt:  time.Now(),
		}
		if err := s.auditRepo.Create(ctx, tx, auditLog); err != nil {
			return fmt.Errorf("failed to create audit log: %w", err)
		}
		return nil
	})
}

func (s *BookingService) CancelBooking(ctx context.Context, bookingID, userID int64, requestID string) error {
	return s.db.WithTx(ctx, func(tx *sql.Tx) error {
		booking, err := s.bookingRepo.GetByIDForUpdate(ctx, tx, bookingID)
		if err != nil {
			return fmt.Errorf("failed to get booking: %w", err)
		}
		if err := booking.Cancel(time.Now()); err != nil {
			return err
		}
		if err := s.bookingRepo.Update(ctx, tx, booking); err != nil {
			return fmt.Errorf("failed to update booking: %w", err)
		}
		auditLog := &domain.AuditLog{
			UserID:     &userID,
			EntityType: "booking",
			EntityID:   bookingID,
			Action:     domain.AuditActionUpdate,
			Result:     domain.AuditResultSuccess,
			RequestID:  requestID,
			CreatedAt:  time.Now(),
		}
		if err := s.auditRepo.Create(ctx, tx, auditLog); err != nil {
			return fmt.Errorf("failed to create audit log: %w", err)
		}
		return nil
	})
}

func (s *BookingService) GetBooking(ctx context.Context, bookingID int64) (*domain.Booking, error) {
	return s.bookingRepo.GetByID(ctx, bookingID)
}

func (s *BookingService) ListBookings(ctx context.Context, filters repository.BookingFilters) ([]*domain.Booking, error) {
	return s.bookingRepo.List(ctx, filters)
}
