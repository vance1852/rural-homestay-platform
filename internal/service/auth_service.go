package service

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/vance1852/rural-homestay-platform/internal/domain"
	"github.com/vance1852/rural-homestay-platform/internal/repository"
	"github.com/vance1852/rural-homestay-platform/internal/repository/postgres"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	db             *postgres.DB
	userRepo       repository.UserRepository
	sessionRepo    repository.SessionRepository
	sessionTTL     time.Duration
}

func NewAuthService(db *postgres.DB, userRepo repository.UserRepository, sessionRepo repository.SessionRepository, sessionTTL time.Duration) *AuthService {
	return &AuthService{db: db, userRepo: userRepo, sessionRepo: sessionRepo, sessionTTL: sessionTTL}
}

func (s *AuthService) Login(ctx context.Context, username, password string) (*domain.Session, error) {
	user, err := s.userRepo.GetByUsername(ctx, username)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, domain.ErrUnauthorized
	}
	sessionID, err := generateSessionID()
	if err != nil {
		return nil, fmt.Errorf("failed to generate session ID: %w", err)
	}
	now := time.Now()
	session := &domain.Session{
		ID:             sessionID,
		UserID:         user.ID,
		SessionVersion: user.SessionVersion,
		CreatedAt:      now,
		ExpiresAt:      now.Add(s.sessionTTL),
	}
	if err := s.db.WithTx(ctx, func(tx *sql.Tx) error {
		return s.sessionRepo.Create(ctx, tx, session)
	}); err != nil {
		return nil, fmt.Errorf("failed to create session: %w", err)
	}
	return session, nil
}

func (s *AuthService) Logout(ctx context.Context, sessionID string) error {
	return s.db.WithTx(ctx, func(tx *sql.Tx) error {
		return s.sessionRepo.Delete(ctx, tx, sessionID)
	})
}

func (s *AuthService) ValidateSession(ctx context.Context, sessionID string) (*domain.User, error) {
	session, err := s.sessionRepo.GetByID(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	if session.IsExpired(time.Now()) {
		return nil, domain.ErrSessionExpired
	}
	user, err := s.userRepo.GetByID(ctx, session.UserID)
	if err != nil {
		return nil, err
	}
	if user.SessionVersion != session.SessionVersion {
		return nil, domain.ErrSessionInvalid
	}
	return user, nil
}

func generateSessionID() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}
