package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/vance1852/rural-homestay-platform/internal/domain"
)

type ActivityRepository struct {
	db *DB
}

func NewActivityRepository(db *DB) *ActivityRepository {
	return &ActivityRepository{db: db}
}

func (r *ActivityRepository) Create(ctx context.Context, tx *sql.Tx, activity *domain.Activity) error {
	query := `INSERT INTO activities (organizer_user_id, name, description, start_time, capacity, current_participants, status, created_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id, created_at`
	var created sql.NullTime
	err := tx.QueryRowContext(ctx, query, activity.OrganizerUserID, activity.Name, activity.Description, activity.StartTime, activity.Capacity, activity.CurrentParticipants, activity.Status, activity.CreatedAt).Scan(&activity.ID, &created)
	if err != nil {
		return fmt.Errorf("failed to create activity: %w", err)
	}
	if created.Valid {
		activity.CreatedAt = created.Time
	}
	return nil
}

func (r *ActivityRepository) GetByID(ctx context.Context, id int64) (*domain.Activity, error) {
	query := `SELECT id, organizer_user_id, name, description, start_time, capacity, current_participants, status, created_at FROM activities WHERE id = $1`
	activity := &domain.Activity{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(&activity.ID, &activity.OrganizerUserID, &activity.Name, &activity.Description, &activity.StartTime, &activity.Capacity, &activity.CurrentParticipants, &activity.Status, &activity.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get activity: %w", err)
	}
	return activity, nil
}

func (r *ActivityRepository) GetByIDForUpdate(ctx context.Context, tx *sql.Tx, id int64) (*domain.Activity, error) {
	query := `SELECT id, organizer_user_id, name, description, start_time, capacity, current_participants, status, created_at FROM activities WHERE id = $1 FOR UPDATE`
	activity := &domain.Activity{}
	err := tx.QueryRowContext(ctx, query, id).Scan(&activity.ID, &activity.OrganizerUserID, &activity.Name, &activity.Description, &activity.StartTime, &activity.Capacity, &activity.CurrentParticipants, &activity.Status, &activity.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get activity for update: %w", err)
	}
	return activity, nil
}

func (r *ActivityRepository) Update(ctx context.Context, tx *sql.Tx, activity *domain.Activity) error {
	query := `UPDATE activities SET current_participants = $1, status = $2 WHERE id = $3`
	result, err := tx.ExecContext(ctx, query, activity.CurrentParticipants, activity.Status, activity.ID)
	if err != nil {
		return fmt.Errorf("failed to update activity: %w", err)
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

func (r *ActivityRepository) List(ctx context.Context, limit, offset int) ([]*domain.Activity, error) {
	query := `SELECT id, organizer_user_id, name, description, start_time, capacity, current_participants, status, created_at FROM activities ORDER BY start_time ASC LIMIT $1 OFFSET $2`
	rows, err := r.db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list activities: %w", err)
	}
	defer rows.Close()
	var activities []*domain.Activity
	for rows.Next() {
		activity := &domain.Activity{}
		if err := rows.Scan(&activity.ID, &activity.OrganizerUserID, &activity.Name, &activity.Description, &activity.StartTime, &activity.Capacity, &activity.CurrentParticipants, &activity.Status, &activity.CreatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan activity: %w", err)
		}
		activities = append(activities, activity)
	}
	return activities, rows.Err()
}

type ActivityRegistrationRepository struct {
	db *DB
}

func NewActivityRegistrationRepository(db *DB) *ActivityRegistrationRepository {
	return &ActivityRegistrationRepository{db: db}
}

func (r *ActivityRegistrationRepository) Create(ctx context.Context, tx *sql.Tx, registration *domain.ActivityRegistration) error {
	query := `INSERT INTO activity_registrations (activity_id, user_id, status, registered_at) VALUES ($1, $2, $3, $4) RETURNING id, registered_at`
	var registeredAt sql.NullTime
	err := tx.QueryRowContext(ctx, query, registration.ActivityID, registration.UserID, registration.Status, registration.RegisteredAt).Scan(&registration.ID, &registeredAt)
	if err != nil {
		return fmt.Errorf("failed to create registration: %w", err)
	}
	if registeredAt.Valid {
		registration.RegisteredAt = registeredAt.Time
	}
	return nil
}

func (r *ActivityRegistrationRepository) GetByID(ctx context.Context, id int64) (*domain.ActivityRegistration, error) {
	query := `SELECT id, activity_id, user_id, status, registered_at FROM activity_registrations WHERE id = $1`
	registration := &domain.ActivityRegistration{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(&registration.ID, &registration.ActivityID, &registration.UserID, &registration.Status, &registration.RegisteredAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get registration: %w", err)
	}
	return registration, nil
}

func (r *ActivityRegistrationRepository) GetByActivityAndUser(ctx context.Context, activityID, userID int64) (*domain.ActivityRegistration, error) {
	query := `SELECT id, activity_id, user_id, status, registered_at FROM activity_registrations WHERE activity_id = $1 AND user_id = $2`
	registration := &domain.ActivityRegistration{}
	err := r.db.QueryRowContext(ctx, query, activityID, userID).Scan(&registration.ID, &registration.ActivityID, &registration.UserID, &registration.Status, &registration.RegisteredAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get registration: %w", err)
	}
	return registration, nil
}

func (r *ActivityRegistrationRepository) Update(ctx context.Context, tx *sql.Tx, registration *domain.ActivityRegistration) error {
	query := `UPDATE activity_registrations SET status = $1 WHERE id = $2`
	result, err := tx.ExecContext(ctx, query, registration.Status, registration.ID)
	if err != nil {
		return fmt.Errorf("failed to update registration: %w", err)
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

func (r *ActivityRegistrationRepository) ListByActivity(ctx context.Context, activityID int64) ([]*domain.ActivityRegistration, error) {
	query := `SELECT id, activity_id, user_id, status, registered_at FROM activity_registrations WHERE activity_id = $1 ORDER BY registered_at ASC`
	rows, err := r.db.QueryContext(ctx, query, activityID)
	if err != nil {
		return nil, fmt.Errorf("failed to list registrations: %w", err)
	}
	defer rows.Close()
	var registrations []*domain.ActivityRegistration
	for rows.Next() {
		registration := &domain.ActivityRegistration{}
		if err := rows.Scan(&registration.ID, &registration.ActivityID, &registration.UserID, &registration.Status, &registration.RegisteredAt); err != nil {
			return nil, fmt.Errorf("failed to scan registration: %w", err)
		}
		registrations = append(registrations, registration)
	}
	return registrations, rows.Err()
}
