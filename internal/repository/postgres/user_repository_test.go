package postgres

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/vance1852/rural-homestay-platform/internal/domain"
)

func TestUserRepository_CreateAndGet(t *testing.T) {
	// This is an integration test that would require a real database
	// Skipping in unit test mode
	t.Skip("Integration test - requires database")

	db, err := New("postgres://test:test@localhost:5432/test_db?sslmode=disable")
	if err != nil {
		t.Fatalf("failed to connect to database: %v", err)
	}
	defer db.Close()

	repo := NewUserRepository(db)
	ctx := context.Background()

	user := &domain.User{
		Username:       "testuser",
		PasswordHash:   "hashedpassword",
		Role:           domain.RoleGuest,
		SessionVersion: 0,
		CreatedAt:      time.Now(),
	}

	err = db.WithTx(ctx, func(tx *sql.Tx) error {
		return repo.Create(ctx, tx, user)
	})
	if err != nil {
		t.Fatalf("failed to create user: %v", err)
	}

	if user.ID == 0 {
		t.Error("expected user ID to be set")
	}

	retrieved, err := repo.GetByID(ctx, user.ID)
	if err != nil {
		t.Fatalf("failed to get user: %v", err)
	}

	if retrieved.Username != user.Username {
		t.Errorf("username = %v, want %v", retrieved.Username, user.Username)
	}
	if retrieved.Role != user.Role {
		t.Errorf("role = %v, want %v", retrieved.Role, user.Role)
	}
}

func TestUserRepository_GetByUsername(t *testing.T) {
	t.Skip("Integration test - requires database")
}

func TestUserRepository_IncrementSessionVersion(t *testing.T) {
	t.Skip("Integration test - requires database")
}

func TestUserRepository_NotFound(t *testing.T) {
	t.Skip("Integration test - requires database")
}
