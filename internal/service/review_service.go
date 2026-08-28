package service

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/vance1852/rural-homestay-platform/internal/domain"
	"github.com/vance1852/rural-homestay-platform/internal/repository"
	"github.com/vance1852/rural-homestay-platform/internal/repository/postgres"
)

type ReviewService struct {
	db          *postgres.DB
	reviewRepo  repository.ReviewRepository
	bookingRepo repository.BookingRepository
	auditRepo   repository.AuditRepository
}

func NewReviewService(db *postgres.DB, reviewRepo repository.ReviewRepository, bookingRepo repository.BookingRepository, auditRepo repository.AuditRepository) *ReviewService {
	return &ReviewService{db: db, reviewRepo: reviewRepo, bookingRepo: bookingRepo, auditRepo: auditRepo}
}

func (s *ReviewService) CreateReview(ctx context.Context, bookingID, reviewerUserID int64, rating int, comment, requestID string) (*domain.Review, error) {
	booking, err := s.bookingRepo.GetByID(ctx, bookingID)
	if err != nil {
		return nil, fmt.Errorf("failed to get booking: %w", err)
	}
	if booking.GuestUserID != reviewerUserID {
		return nil, domain.ErrPermissionDenied
	}
	if booking.Status != domain.BookingStatusCompleted {
		return nil, fmt.Errorf("can only review completed bookings")
	}
	existing, err := s.reviewRepo.GetByBookingID(ctx, bookingID)
	if err != nil && err != domain.ErrNotFound {
		return nil, fmt.Errorf("failed to check existing review: %w", err)
	}
	if existing != nil {
		return nil, domain.ErrAlreadyExists
	}
	review := &domain.Review{
		BookingID:      bookingID,
		ReviewerUserID: reviewerUserID,
		Rating:         rating,
		Comment:        comment,
		CreatedAt:      time.Now(),
	}
	if err := review.Validate(); err != nil {
		return nil, fmt.Errorf("invalid review: %w", err)
	}
	var createdReview *domain.Review
	err = s.db.WithTx(ctx, func(tx *sql.Tx) error {
		if err := s.reviewRepo.Create(ctx, tx, review); err != nil {
			return fmt.Errorf("failed to create review: %w", err)
		}
		auditLog := &domain.AuditLog{
			UserID:     &reviewerUserID,
			EntityType: "review",
			EntityID:   review.ID,
			Action:     domain.AuditActionCreate,
			Result:     domain.AuditResultSuccess,
			RequestID:  requestID,
			CreatedAt:  time.Now(),
		}
		if err := s.auditRepo.Create(ctx, tx, auditLog); err != nil {
			return fmt.Errorf("failed to create audit log: %w", err)
		}
		createdReview = review
		return nil
	})
	if err != nil {
		return nil, err
	}
	return createdReview, nil
}

func (s *ReviewService) AddHostReply(ctx context.Context, reviewID, hostUserID int64, reply, requestID string) error {
	review, err := s.reviewRepo.GetByID(ctx, reviewID)
	if err != nil {
		return fmt.Errorf("failed to get review: %w", err)
	}
	if err := review.AddHostReply(reply); err != nil {
		return err
	}
	return s.db.WithTx(ctx, func(tx *sql.Tx) error {
		if err := s.reviewRepo.Update(ctx, tx, review); err != nil {
			return fmt.Errorf("failed to update review: %w", err)
		}
		auditLog := &domain.AuditLog{
			UserID:     &hostUserID,
			EntityType: "review",
			EntityID:   reviewID,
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

func (s *ReviewService) GetReview(ctx context.Context, reviewID int64) (*domain.Review, error) {
	return s.reviewRepo.GetByID(ctx, reviewID)
}

func (s *ReviewService) ListPropertyReviews(ctx context.Context, propertyID int64, limit, offset int) ([]*domain.Review, error) {
	return s.reviewRepo.ListByProperty(ctx, propertyID, limit, offset)
}
