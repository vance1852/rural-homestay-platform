package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/vance1852/rural-homestay-platform/internal/domain"
	"github.com/vance1852/rural-homestay-platform/internal/repository"
)

// BookingRepository implements repository.BookingRepository using PostgreSQL.
type BookingRepository struct {
	db *DB
}

// NewBookingRepository creates a new BookingRepository.
func NewBookingRepository(db *DB) *BookingRepository {
	return &BookingRepository{db: db}
}

// Create creates a new booking.
func (r *BookingRepository) Create(ctx context.Context, tx *sql.Tx, booking *domain.Booking) error {
	query := `
		INSERT INTO bookings (property_id, guest_user_id, checkin_date, checkout_date, total_amount, status, idempotency_key, version, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id, created_at
	`

	var created sql.NullTime
	err := tx.QueryRowContext(ctx, query,
		booking.PropertyID,
		booking.GuestUserID,
		booking.CheckinDate,
		booking.CheckoutDate,
		booking.TotalAmount,
		booking.Status,
		booking.IdempotencyKey,
		booking.Version,
		booking.CreatedAt,
	).Scan(&booking.ID, &created)

	if err != nil {
		if strings.Contains(err.Error(), "duplicate key") {
			return domain.ErrAlreadyExists
		}
		return fmt.Errorf("failed to create booking: %w", err)
	}

	if created.Valid {
		booking.CreatedAt = created.Time
	}

	return nil
}

// GetByID retrieves a booking by ID.
func (r *BookingRepository) GetByID(ctx context.Context, id int64) (*domain.Booking, error) {
	query := `
		SELECT id, property_id, guest_user_id, checkin_date, checkout_date, total_amount, status, idempotency_key, version, created_at
		FROM bookings
		WHERE id = $1
	`

	booking := &domain.Booking{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&booking.ID,
		&booking.PropertyID,
		&booking.GuestUserID,
		&booking.CheckinDate,
		&booking.CheckoutDate,
		&booking.TotalAmount,
		&booking.Status,
		&booking.IdempotencyKey,
		&booking.Version,
		&booking.CreatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get booking by ID: %w", err)
	}

	return booking, nil
}

// GetByIDForUpdate retrieves a booking by ID with row lock for update.
func (r *BookingRepository) GetByIDForUpdate(ctx context.Context, tx *sql.Tx, id int64) (*domain.Booking, error) {
	query := `
		SELECT id, property_id, guest_user_id, checkin_date, checkout_date, total_amount, status, idempotency_key, version, created_at
		FROM bookings
		WHERE id = $1
		FOR UPDATE
	`

	booking := &domain.Booking{}
	err := tx.QueryRowContext(ctx, query, id).Scan(
		&booking.ID,
		&booking.PropertyID,
		&booking.GuestUserID,
		&booking.CheckinDate,
		&booking.CheckoutDate,
		&booking.TotalAmount,
		&booking.Status,
		&booking.IdempotencyKey,
		&booking.Version,
		&booking.CreatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get booking by ID for update: %w", err)
	}

	return booking, nil
}

// GetByIdempotencyKey retrieves a booking by idempotency key.
func (r *BookingRepository) GetByIdempotencyKey(ctx context.Context, key string) (*domain.Booking, error) {
	query := `
		SELECT id, property_id, guest_user_id, checkin_date, checkout_date, total_amount, status, idempotency_key, version, created_at
		FROM bookings
		WHERE idempotency_key = $1
	`

	booking := &domain.Booking{}
	err := r.db.QueryRowContext(ctx, query, key).Scan(
		&booking.ID,
		&booking.PropertyID,
		&booking.GuestUserID,
		&booking.CheckinDate,
		&booking.CheckoutDate,
		&booking.TotalAmount,
		&booking.Status,
		&booking.IdempotencyKey,
		&booking.Version,
		&booking.CreatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get booking by idempotency key: %w", err)
	}

	return booking, nil
}

// Update updates a booking with optimistic locking.
func (r *BookingRepository) Update(ctx context.Context, tx *sql.Tx, booking *domain.Booking) error {
	query := `
		UPDATE bookings
		SET status = $1, version = $2
		WHERE id = $3 AND version = $4
	`

	newVersion := booking.Version + 1
	result, err := tx.ExecContext(ctx, query,
		booking.Status,
		newVersion,
		booking.ID,
		booking.Version,
	)

	if err != nil {
		return fmt.Errorf("failed to update booking: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rows == 0 {
		return domain.ErrConflict
	}

	booking.Version = newVersion
	return nil
}

// List retrieves bookings with optional filters.
func (r *BookingRepository) List(ctx context.Context, filters repository.BookingFilters) ([]*domain.Booking, error) {
	conditions := []string{}
	args := []interface{}{}
	argIndex := 1

	if filters.GuestUserID != nil {
		conditions = append(conditions, fmt.Sprintf("guest_user_id = $%d", argIndex))
		args = append(args, *filters.GuestUserID)
		argIndex++
	}

	if filters.PropertyID != nil {
		conditions = append(conditions, fmt.Sprintf("property_id = $%d", argIndex))
		args = append(args, *filters.PropertyID)
		argIndex++
	}

	if filters.Status != nil {
		conditions = append(conditions, fmt.Sprintf("status = $%d", argIndex))
		args = append(args, *filters.Status)
		argIndex++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	query := fmt.Sprintf(`
		SELECT id, property_id, guest_user_id, checkin_date, checkout_date, total_amount, status, idempotency_key, version, created_at
		FROM bookings
		%s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIndex, argIndex+1)

	args = append(args, filters.Limit, filters.Offset)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list bookings: %w", err)
	}
	defer rows.Close()

	var bookings []*domain.Booking
	for rows.Next() {
		booking := &domain.Booking{}
		if err := rows.Scan(
			&booking.ID,
			&booking.PropertyID,
			&booking.GuestUserID,
			&booking.CheckinDate,
			&booking.CheckoutDate,
			&booking.TotalAmount,
			&booking.Status,
			&booking.IdempotencyKey,
			&booking.Version,
			&booking.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan booking: %w", err)
		}
		bookings = append(bookings, booking)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}

	return bookings, nil
}

// ListPendingExpired retrieves pending bookings created before the specified time.
func (r *BookingRepository) ListPendingExpired(ctx context.Context, before string) ([]*domain.Booking, error) {
	query := `
		SELECT id, property_id, guest_user_id, checkin_date, checkout_date, total_amount, status, idempotency_key, version, created_at
		FROM bookings
		WHERE status = $1 AND created_at < $2
		ORDER BY created_at ASC
		LIMIT 100
	`

	rows, err := r.db.QueryContext(ctx, query, domain.BookingStatusPending, before)
	if err != nil {
		return nil, fmt.Errorf("failed to list pending expired bookings: %w", err)
	}
	defer rows.Close()

	var bookings []*domain.Booking
	for rows.Next() {
		booking := &domain.Booking{}
		if err := rows.Scan(
			&booking.ID,
			&booking.PropertyID,
			&booking.GuestUserID,
			&booking.CheckinDate,
			&booking.CheckoutDate,
			&booking.TotalAmount,
			&booking.Status,
			&booking.IdempotencyKey,
			&booking.Version,
			&booking.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan booking: %w", err)
		}
		bookings = append(bookings, booking)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}

	return bookings, nil
}
