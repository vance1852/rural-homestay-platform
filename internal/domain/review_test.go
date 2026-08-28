package domain

import (
	"testing"
	"time"
)

func TestReview_Validate(t *testing.T) {
	now := time.Now()
	tests := []struct {
		name    string
		review  *Review
		wantErr bool
	}{
		{
			name: "valid review",
			review: &Review{
				ID:             1,
				BookingID:      1,
				ReviewerUserID: 1,
				Rating:         5,
				Comment:        "Great experience!",
				CreatedAt:      now,
			},
			wantErr: false,
		},
		{
			name: "rating too low",
			review: &Review{
				ID:             1,
				BookingID:      1,
				ReviewerUserID: 1,
				Rating:         0,
				Comment:        "Great experience!",
				CreatedAt:      now,
			},
			wantErr: true,
		},
		{
			name: "rating too high",
			review: &Review{
				ID:             1,
				BookingID:      1,
				ReviewerUserID: 1,
				Rating:         6,
				Comment:        "Great experience!",
				CreatedAt:      now,
			},
			wantErr: true,
		},
		{
			name: "empty comment",
			review: &Review{
				ID:             1,
				BookingID:      1,
				ReviewerUserID: 1,
				Rating:         5,
				Comment:        "",
				CreatedAt:      now,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.review.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Review.Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestReview_AddHostReply(t *testing.T) {
	t.Run("add reply to review without reply", func(t *testing.T) {
		review := &Review{
			ID:             1,
			BookingID:      1,
			ReviewerUserID: 1,
			Rating:         5,
			Comment:        "Great experience!",
			HostReply:      "",
		}
		reply := "Thank you for your kind words!"
		if err := review.AddHostReply(reply); err != nil {
			t.Errorf("AddHostReply() error = %v", err)
		}
		if review.HostReply != reply {
			t.Errorf("HostReply = %v, want %v", review.HostReply, reply)
		}
	})

	t.Run("cannot add reply when reply exists", func(t *testing.T) {
		review := &Review{
			ID:             1,
			BookingID:      1,
			ReviewerUserID: 1,
			Rating:         5,
			Comment:        "Great experience!",
			HostReply:      "Thank you!",
		}
		if err := review.AddHostReply("Another reply"); err == nil {
			t.Error("expected error when adding reply to review with existing reply")
		}
	})

	t.Run("cannot add empty reply", func(t *testing.T) {
		review := &Review{
			ID:             1,
			BookingID:      1,
			ReviewerUserID: 1,
			Rating:         5,
			Comment:        "Great experience!",
			HostReply:      "",
		}
		if err := review.AddHostReply(""); err == nil {
			t.Error("expected error when adding empty reply")
		}
	})
}
