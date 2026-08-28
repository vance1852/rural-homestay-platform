package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/vance1852/rural-homestay-platform/internal/domain"
)

type SessionRepository struct {
	db *DB
}

func NewSessionRepository(db *DB) *SessionRepository {
	return &SessionRepository{db: db}
}

func (r *SessionRepository) Create(ctx context.Context, tx *sql.Tx, session *domain.Session) error {
	query := `INSERT INTO sessions (id, user_id, session_version, created_at, expires_at) VALUES ($1, $2, $3, $4, $5)`
	_, err := tx.ExecContext(ctx, query, session.ID, session.UserID, session.SessionVersion, session.CreatedAt, session.ExpiresAt)
	if err != nil {
		return fmt.Errorf("failed to create session: %w", err)
	}
	return nil
}

func (r *SessionRepository) GetByID(ctx context.Context, sessionID string) (*domain.Session, error) {
	query := `SELECT id, user_id, session_version, created_at, expires_at FROM sessions WHERE id = $1`
	session := &domain.Session{}
	err := r.db.QueryRowContext(ctx, query, sessionID).Scan(&session.ID, &session.UserID, &session.SessionVersion, &session.CreatedAt, &session.ExpiresAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get session: %w", err)
	}
	return session, nil
}

func (r *SessionRepository) Delete(ctx context.Context, tx *sql.Tx, sessionID string) error {
	query := `DELETE FROM sessions WHERE id = $1`
	result, err := tx.ExecContext(ctx, query, sessionID)
	if err != nil {
		return fmt.Errorf("failed to delete session: %w", err)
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

func (r *SessionRepository) DeleteExpired(ctx context.Context, tx *sql.Tx) error {
	query := `DELETE FROM sessions WHERE expires_at < NOW()`
	_, err := tx.ExecContext(ctx, query)
	if err != nil {
		return fmt.Errorf("failed to delete expired sessions: %w", err)
	}
	return nil
}
