package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/vance1852/rural-homestay-platform/internal/domain"
)

type ReviewRepository struct {
	db *DB
}

func NewReviewRepository(db *DB) *ReviewRepository {
	return &ReviewRepository{db: db}
}

func (r *ReviewRepository) Create(ctx context.Context, tx *sql.Tx, review *domain.Review) error {
	query := `INSERT INTO reviews (booking_id, reviewer_user_id, rating, comment, host_reply, created_at) VALUES ($1, $2, $3, $4, $5, $6) RETURNING id, created_at`
	var created sql.NullTime
	err := tx.QueryRowContext(ctx, query, review.BookingID, review.ReviewerUserID, review.Rating, review.Comment, review.HostReply, review.CreatedAt).Scan(&review.ID, &created)
	if err != nil {
		return fmt.Errorf("failed to create review: %w", err)
	}
	if created.Valid {
		review.CreatedAt = created.Time
	}
	return nil
}

func (r *ReviewRepository) GetByID(ctx context.Context, id int64) (*domain.Review, error) {
	query := `SELECT id, booking_id, reviewer_user_id, rating, comment, host_reply, created_at FROM reviews WHERE id = $1`
	review := &domain.Review{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(&review.ID, &review.BookingID, &review.ReviewerUserID, &review.Rating, &review.Comment, &review.HostReply, &review.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get review: %w", err)
	}
	return review, nil
}

func (r *ReviewRepository) GetByBookingID(ctx context.Context, bookingID int64) (*domain.Review, error) {
	query := `SELECT id, booking_id, reviewer_user_id, rating, comment, host_reply, created_at FROM reviews WHERE booking_id = $1`
	review := &domain.Review{}
	err := r.db.QueryRowContext(ctx, query, bookingID).Scan(&review.ID, &review.BookingID, &review.ReviewerUserID, &review.Rating, &review.Comment, &review.HostReply, &review.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get review: %w", err)
	}
	return review, nil
}

func (r *ReviewRepository) Update(ctx context.Context, tx *sql.Tx, review *domain.Review) error {
	query := `UPDATE reviews SET host_reply = $1 WHERE id = $2`
	result, err := tx.ExecContext(ctx, query, review.HostReply, review.ID)
	if err != nil {
		return fmt.Errorf("failed to update review: %w", err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	if rows == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *ReviewRepository) ListByProperty(ctx context.Context, propertyID int64, limit, offset int) ([]*domain.Review, error) {
	query := `SELECT r.id, r.booking_id, r.reviewer_user_id, r.rating, r.comment, r.host_reply, r.created_at FROM reviews r JOIN bookings b ON r.booking_id = b.id WHERE b.property_id = $1 ORDER BY r.created_at DESC LIMIT $2 OFFSET $3`
	rows, err := r.db.QueryContext(ctx, query, propertyID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list reviews: %w", err)
	}
	defer rows.Close()
	var reviews []*domain.Review
	for rows.Next() {
		review := &domain.Review{}
		if err := rows.Scan(&review.ID, &review.BookingID, &review.ReviewerUserID, &review.Rating, &review.Comment, &review.HostReply, &review.CreatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan review: %w", err)
		}
		reviews = append(reviews, review)
	}
	return reviews, rows.Err()
}
