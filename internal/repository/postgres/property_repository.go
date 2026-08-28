package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/vance1852/rural-homestay-platform/internal/domain"
)

type PropertyRepository struct {
	db *DB
}

func NewPropertyRepository(db *DB) *PropertyRepository {
	return &PropertyRepository{db: db}
}

func (r *PropertyRepository) Create(ctx context.Context, tx *sql.Tx, property *domain.Property) error {
	query := `INSERT INTO properties (owner_user_id, name, location, capacity, price_per_night, status, created_at) VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id, created_at`
	var created sql.NullTime
	err := tx.QueryRowContext(ctx, query, property.OwnerUserID, property.Name, property.Location, property.Capacity, property.PricePerNight, property.Status, property.CreatedAt).Scan(&property.ID, &created)
	if err != nil {
		return fmt.Errorf("failed to create property: %w", err)
	}
	if created.Valid {
		property.CreatedAt = created.Time
	}
	return nil
}

func (r *PropertyRepository) GetByID(ctx context.Context, id int64) (*domain.Property, error) {
	query := `SELECT id, owner_user_id, name, location, capacity, price_per_night, status, created_at FROM properties WHERE id = $1`
	property := &domain.Property{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(&property.ID, &property.OwnerUserID, &property.Name, &property.Location, &property.Capacity, &property.PricePerNight, &property.Status, &property.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get property: %w", err)
	}
	return property, nil
}

func (r *PropertyRepository) Update(ctx context.Context, tx *sql.Tx, property *domain.Property) error {
	query := `UPDATE properties SET name = $1, location = $2, capacity = $3, price_per_night = $4, status = $5 WHERE id = $6`
	result, err := tx.ExecContext(ctx, query, property.Name, property.Location, property.Capacity, property.PricePerNight, property.Status, property.ID)
	if err != nil {
		return fmt.Errorf("failed to update property: %w", err)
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

func (r *PropertyRepository) List(ctx context.Context, limit, offset int) ([]*domain.Property, error) {
	query := `SELECT id, owner_user_id, name, location, capacity, price_per_night, status, created_at FROM properties ORDER BY created_at DESC LIMIT $1 OFFSET $2`
	rows, err := r.db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list properties: %w", err)
	}
	defer rows.Close()
	var properties []*domain.Property
	for rows.Next() {
		property := &domain.Property{}
		if err := rows.Scan(&property.ID, &property.OwnerUserID, &property.Name, &property.Location, &property.Capacity, &property.PricePerNight, &property.Status, &property.CreatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan property: %w", err)
		}
		properties = append(properties, property)
	}
	return properties, rows.Err()
}
