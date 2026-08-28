package domain

import (
	"testing"
	"time"
)

func TestAuditLog_Validate(t *testing.T) {
	now := time.Now()
	userID := int64(1)
	tests := []struct {
		name    string
		log     *AuditLog
		wantErr bool
	}{
		{
			name: "valid audit log",
			log: &AuditLog{
				ID:         1,
				UserID:     &userID,
				EntityType: "booking",
				EntityID:   1,
				Action:     AuditActionCreate,
				Result:     AuditResultSuccess,
				RequestID:  "req-123",
				CreatedAt:  now,
			},
			wantErr: false,
		},
		{
			name: "system action without user",
			log: &AuditLog{
				ID:         1,
				UserID:     nil,
				EntityType: "booking",
				EntityID:   1,
				Action:     AuditActionUpdate,
				Result:     AuditResultSuccess,
				RequestID:  "req-123",
				CreatedAt:  now,
			},
			wantErr: false,
		},
		{
			name: "empty entity type",
			log: &AuditLog{
				ID:         1,
				UserID:     &userID,
				EntityType: "",
				EntityID:   1,
				Action:     AuditActionCreate,
				Result:     AuditResultSuccess,
				RequestID:  "req-123",
				CreatedAt:  now,
			},
			wantErr: true,
		},
		{
			name: "invalid action",
			log: &AuditLog{
				ID:         1,
				UserID:     &userID,
				EntityType: "booking",
				EntityID:   1,
				Action:     "invalid",
				Result:     AuditResultSuccess,
				RequestID:  "req-123",
				CreatedAt:  now,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.log.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("AuditLog.Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
