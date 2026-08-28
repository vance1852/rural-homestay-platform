package domain

import (
	"testing"
	"time"
)

func TestUser_Validate(t *testing.T) {
	tests := []struct {
		name    string
		user    *User
		wantErr bool
	}{
		{
			name: "valid user",
			user: &User{
				ID:           1,
				Username:     "testuser",
				PasswordHash: "hashedpassword",
				Role:         RoleGuest,
				CreatedAt:    time.Now(),
			},
			wantErr: false,
		},
		{
			name: "empty username",
			user: &User{
				ID:           1,
				Username:     "",
				PasswordHash: "hashedpassword",
				Role:         RoleGuest,
				CreatedAt:    time.Now(),
			},
			wantErr: true,
		},
		{
			name: "invalid role",
			user: &User{
				ID:           1,
				Username:     "testuser",
				PasswordHash: "hashedpassword",
				Role:         "invalid",
				CreatedAt:    time.Now(),
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.user.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("User.Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestSession_IsExpired(t *testing.T) {
	now := time.Now()
	tests := []struct {
		name    string
		session *Session
		checkAt time.Time
		want    bool
	}{
		{
			name: "not expired",
			session: &Session{
				ID:        "session1",
				UserID:    1,
				CreatedAt: now,
				ExpiresAt: now.Add(1 * time.Hour),
			},
			checkAt: now,
			want:    false,
		},
		{
			name: "expired",
			session: &Session{
				ID:        "session1",
				UserID:    1,
				CreatedAt: now,
				ExpiresAt: now.Add(-1 * time.Hour),
			},
			checkAt: now,
			want:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.session.IsExpired(tt.checkAt)
			if got != tt.want {
				t.Errorf("Session.IsExpired() = %v, want %v", got, tt.want)
			}
		})
	}
}
