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

type PropertyService struct {
	db           *postgres.DB
	propertyRepo repository.PropertyRepository
	auditRepo    repository.AuditRepository
}

func NewPropertyService(db *postgres.DB, propertyRepo repository.PropertyRepository, auditRepo repository.AuditRepository) *PropertyService {
	return &PropertyService{db: db, propertyRepo: propertyRepo, auditRepo: auditRepo}
}

func (s *PropertyService) CreateProperty(ctx context.Context, ownerUserID int64, name, location string, capacity int, pricePerNight int64, requestID string) (*domain.Property, error) {
	property := &domain.Property{
		OwnerUserID:   ownerUserID,
		Name:          name,
		Location:      location,
		Capacity:      capacity,
		PricePerNight: pricePerNight,
		Status:        domain.PropertyStatusDraft,
		CreatedAt:     time.Now(),
	}
	if err := property.Validate(); err != nil {
		return nil, fmt.Errorf("invalid property: %w", err)
	}
	var createdProperty *domain.Property
	err := s.db.WithTx(ctx, func(tx *sql.Tx) error {
		if err := s.propertyRepo.Create(ctx, tx, property); err != nil {
			return fmt.Errorf("failed to create property: %w", err)
		}
		auditLog := &domain.AuditLog{
			UserID:     &ownerUserID,
			EntityType: "property",
			EntityID:   property.ID,
			Action:     domain.AuditActionCreate,
			Result:     domain.AuditResultSuccess,
			RequestID:  requestID,
			CreatedAt:  time.Now(),
		}
		if err := s.auditRepo.Create(ctx, tx, auditLog); err != nil {
			return fmt.Errorf("failed to create audit log: %w", err)
		}
		createdProperty = property
		return nil
	})
	if err != nil {
		return nil, err
	}
	return createdProperty, nil
}

func (s *PropertyService) ActivateProperty(ctx context.Context, propertyID, userID int64, requestID string) error {
	return s.db.WithTx(ctx, func(tx *sql.Tx) error {
		property, err := s.propertyRepo.GetByID(ctx, propertyID)
		if err != nil {
			return fmt.Errorf("failed to get property: %w", err)
		}
		if property.OwnerUserID != userID {
			return domain.ErrPermissionDenied
		}
		if err := property.Activate(); err != nil {
			return err
		}
		if err := s.propertyRepo.Update(ctx, tx, property); err != nil {
			return fmt.Errorf("failed to update property: %w", err)
		}
		auditLog := &domain.AuditLog{
			UserID:     &userID,
			EntityType: "property",
			EntityID:   propertyID,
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

func (s *PropertyService) SuspendProperty(ctx context.Context, propertyID, userID int64, requestID string) error {
	return s.db.WithTx(ctx, func(tx *sql.Tx) error {
		property, err := s.propertyRepo.GetByID(ctx, propertyID)
		if err != nil {
			return fmt.Errorf("failed to get property: %w", err)
		}
		if property.OwnerUserID != userID {
			return domain.ErrPermissionDenied
		}
		if err := property.Suspend(); err != nil {
			return err
		}
		if err := s.propertyRepo.Update(ctx, tx, property); err != nil {
			return fmt.Errorf("failed to update property: %w", err)
		}
		auditLog := &domain.AuditLog{
			UserID:     &userID,
			EntityType: "property",
			EntityID:   propertyID,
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

func (s *PropertyService) GetProperty(ctx context.Context, propertyID int64) (*domain.Property, error) {
	return s.propertyRepo.GetByID(ctx, propertyID)
}

func (s *PropertyService) ListProperties(ctx context.Context, limit, offset int) ([]*domain.Property, error) {
	return s.propertyRepo.List(ctx, limit, offset)
}
