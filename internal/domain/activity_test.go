package domain

import (
	"testing"
	"time"
)

func TestActivity_Validate(t *testing.T) {
	now := time.Now()
	tests := []struct {
		name    string
		activity *Activity
		wantErr bool
	}{
		{
			name: "valid activity",
			activity: &Activity{
				ID:                  1,
				OrganizerUserID:     1,
				Name:                "Tea Picking Experience",
				Description:         "Join us for traditional tea picking",
				StartTime:           now.Add(24 * time.Hour),
				Capacity:            20,
				CurrentParticipants: 5,
				Status:              ActivityStatusOpen,
			},
			wantErr: false,
		},
		{
			name: "empty name",
			activity: &Activity{
				ID:                  1,
				OrganizerUserID:     1,
				Name:                "",
				Description:         "Join us for traditional tea picking",
				StartTime:           now.Add(24 * time.Hour),
				Capacity:            20,
				CurrentParticipants: 5,
				Status:              ActivityStatusOpen,
			},
			wantErr: true,
		},
		{
			name: "participants exceed capacity",
			activity: &Activity{
				ID:                  1,
				OrganizerUserID:     1,
				Name:                "Tea Picking Experience",
				Description:         "Join us for traditional tea picking",
				StartTime:           now.Add(24 * time.Hour),
				Capacity:            20,
				CurrentParticipants: 25,
				Status:              ActivityStatusOpen,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.activity.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Activity.Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestActivity_StateTransitions(t *testing.T) {
	t.Run("close open activity", func(t *testing.T) {
		activity := &Activity{Status: ActivityStatusOpen}
		if err := activity.Close(); err != nil {
			t.Errorf("Close() error = %v", err)
		}
		if activity.Status != ActivityStatusClosed {
			t.Errorf("expected status %v, got %v", ActivityStatusClosed, activity.Status)
		}
	})

	t.Run("cancel activity", func(t *testing.T) {
		activity := &Activity{Status: ActivityStatusOpen}
		if err := activity.Cancel(); err != nil {
			t.Errorf("Cancel() error = %v", err)
		}
		if activity.Status != ActivityStatusCancelled {
			t.Errorf("expected status %v, got %v", ActivityStatusCancelled, activity.Status)
		}
	})

	t.Run("cannot close already closed activity", func(t *testing.T) {
		activity := &Activity{Status: ActivityStatusClosed}
		if err := activity.Close(); err == nil {
			t.Error("expected error when closing already closed activity")
		}
	})
}

func TestActivity_CanRegister(t *testing.T) {
	tests := []struct {
		name                string
		status              ActivityStatus
		capacity            int
		currentParticipants int
		want                bool
	}{
		{"open with slots", ActivityStatusOpen, 20, 10, true},
		{"open but full", ActivityStatusOpen, 20, 20, false},
		{"closed", ActivityStatusClosed, 20, 10, false},
		{"cancelled", ActivityStatusCancelled, 20, 10, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			activity := &Activity{
				Status:              tt.status,
				Capacity:            tt.capacity,
				CurrentParticipants: tt.currentParticipants,
			}
			got := activity.CanRegister()
			if got != tt.want {
				t.Errorf("CanRegister() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestActivityRegistration_Validate(t *testing.T) {
	now := time.Now()
	tests := []struct {
		name    string
		reg     *ActivityRegistration
		wantErr bool
	}{
		{
			name: "valid registration",
			reg: &ActivityRegistration{
				ID:           1,
				ActivityID:   1,
				UserID:       1,
				Status:       RegistrationStatusRegistered,
				RegisteredAt: now,
			},
			wantErr: false,
		},
		{
			name: "invalid activity ID",
			reg: &ActivityRegistration{
				ID:           1,
				ActivityID:   0,
				UserID:       1,
				Status:       RegistrationStatusRegistered,
				RegisteredAt: now,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.reg.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("ActivityRegistration.Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
