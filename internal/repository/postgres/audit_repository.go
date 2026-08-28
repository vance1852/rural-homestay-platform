package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/vance1852/rural-homestay-platform/internal/domain"
)

type AuditRepository struct {
	db *DB
}

func NewAuditRepository(db *DB) *AuditRepository {
	return &AuditRepository{db: db}
}

func (r *AuditRepository) Create(ctx context.Context, tx *sql.Tx, log *domain.AuditLog) error {
	query := `INSERT INTO audit_logs (user_id, entity_type, entity_id, action, result, request_id, created_at) VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id, created_at`
	var created sql.NullTime
	err := tx.QueryRowContext(ctx, query, log.UserID, log.EntityType, log.EntityID, log.Action, log.Result, log.RequestID, log.CreatedAt).Scan(&log.ID, &created)
	if err != nil {
		return fmt.Errorf("failed to create audit log: %w", err)
	}
	if created.Valid {
		log.CreatedAt = created.Time
	}
	return nil
}

func (r *AuditRepository) List(ctx context.Context, entityType string, entityID int64, limit, offset int) ([]*domain.AuditLog, error) {
	query := `SELECT id, user_id, entity_type, entity_id, action, result, request_id, created_at FROM audit_logs WHERE entity_type = $1 AND entity_id = $2 ORDER BY created_at DESC LIMIT $3 OFFSET $4`
	rows, err := r.db.QueryContext(ctx, query, entityType, entityID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list audit logs: %w", err)
	}
	defer rows.Close()
	var logs []*domain.AuditLog
	for rows.Next() {
		log := &domain.AuditLog{}
		var userID sql.NullInt64
		if err := rows.Scan(&log.ID, &userID, &log.EntityType, &log.EntityID, &log.Action, &log.Result, &log.RequestID, &log.CreatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan audit log: %w", err)
		}
		if userID.Valid {
			uid := userID.Int64
			log.UserID = &uid
		}
		logs = append(logs, log)
	}
	return logs, rows.Err()
}
