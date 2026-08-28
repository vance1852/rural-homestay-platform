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

type ActivityService struct {
	db          *postgres.DB
	activityRepo repository.ActivityRepository
	registrationRepo repository.ActivityRegistrationRepository
	auditRepo   repository.AuditRepository
}

func NewActivityService(db *postgres.DB, activityRepo repository.ActivityRepository, registrationRepo repository.ActivityRegistrationRepository, auditRepo repository.AuditRepository) *ActivityService {
	return &ActivityService{db: db, activityRepo: activityRepo, registrationRepo: registrationRepo, auditRepo: auditRepo}
}

func (s *ActivityService) Register(ctx context.Context, activityID, userID int64, requestID string) error {
	return s.db.WithTx(ctx, func(tx *sql.Tx) error {
		activity, err := s.activityRepo.GetByIDForUpdate(ctx, tx, activityID)
		if err != nil {
			return fmt.Errorf("failed to get activity: %w", err)
		}
		if !activity.CanRegister() {
			return fmt.Errorf("activity is not open or is full")
		}
		existing, err := s.registrationRepo.GetByActivityAndUser(ctx, activityID, userID)
		if err != nil && err != domain.ErrNotFound {
			return fmt.Errorf("failed to check existing registration: %w", err)
		}
		if existing != nil && existing.Status == domain.RegistrationStatusRegistered {
			return domain.ErrAlreadyExists
		}
		registration := &domain.ActivityRegistration{
			ActivityID:   activityID,
			UserID:       userID,
			Status:       domain.RegistrationStatusRegistered,
			RegisteredAt: time.Now(),
		}
		if err := registration.Validate(); err != nil {
			return fmt.Errorf("invalid registration: %w", err)
		}
		if existing != nil {
			existing.Status = domain.RegistrationStatusRegistered
			if err := s.registrationRepo.Update(ctx, tx, existing); err != nil {
				return fmt.Errorf("failed to update registration: %w", err)
			}
		} else {
			if err := s.registrationRepo.Create(ctx, tx, registration); err != nil {
				return fmt.Errorf("failed to create registration: %w", err)
			}
		}
		activity.CurrentParticipants++
		if err := s.activityRepo.Update(ctx, tx, activity); err != nil {
			return fmt.Errorf("failed to update activity: %w", err)
		}
		auditLog := &domain.AuditLog{
			UserID:     &userID,
			EntityType: "activity_registration",
			EntityID:   registration.ID,
			Action:     domain.AuditActionCreate,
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

func (s *ActivityService) CancelRegistration(ctx context.Context, activityID, userID int64, requestID string) error {
	return s.db.WithTx(ctx, func(tx *sql.Tx) error {
		activity, err := s.activityRepo.GetByIDForUpdate(ctx, tx, activityID)
		if err != nil {
			return fmt.Errorf("failed to get activity: %w", err)
		}
		registration, err := s.registrationRepo.GetByActivityAndUser(ctx, activityID, userID)
		if err != nil {
			return fmt.Errorf("failed to get registration: %w", err)
		}
		if registration.Status != domain.RegistrationStatusRegistered {
			return fmt.Errorf("registration is not active")
		}
		if err := registration.Cancel(); err != nil {
			return err
		}
		if err := s.registrationRepo.Update(ctx, tx, registration); err != nil {
			return fmt.Errorf("failed to update registration: %w", err)
		}
		activity.CurrentParticipants--
		if err := s.activityRepo.Update(ctx, tx, activity); err != nil {
			return fmt.Errorf("failed to update activity: %w", err)
		}
		auditLog := &domain.AuditLog{
			UserID:     &userID,
			EntityType: "activity_registration",
			EntityID:   registration.ID,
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

func (s *ActivityService) GetActivity(ctx context.Context, activityID int64) (*domain.Activity, error) {
	return s.activityRepo.GetByID(ctx, activityID)
}

func (s *ActivityService) ListActivities(ctx context.Context, limit, offset int) ([]*domain.Activity, error) {
	return s.activityRepo.List(ctx, limit, offset)
}
