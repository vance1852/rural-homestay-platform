package domain

import (
	"testing"
)

func TestProperty_Validate(t *testing.T) {
	tests := []struct {
		name    string
		property *Property
		wantErr bool
	}{
		{
			name: "valid property",
			property: &Property{
				ID:            1,
				OwnerUserID:   1,
				Name:          "Mountain View Cottage",
				Location:      "Village A",
				Capacity:      4,
				PricePerNight: 15000,
				Status:        PropertyStatusActive,
			},
			wantErr: false,
		},
		{
			name: "empty name",
			property: &Property{
				ID:            1,
				OwnerUserID:   1,
				Name:          "",
				Location:      "Village A",
				Capacity:      4,
				PricePerNight: 15000,
				Status:        PropertyStatusActive,
			},
			wantErr: true,
		},
		{
			name: "invalid capacity",
			property: &Property{
				ID:            1,
				OwnerUserID:   1,
				Name:          "Mountain View Cottage",
				Location:      "Village A",
				Capacity:      0,
				PricePerNight: 15000,
				Status:        PropertyStatusActive,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.property.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Property.Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestProperty_StateTransitions(t *testing.T) {
	t.Run("activate draft property", func(t *testing.T) {
		property := &Property{Status: PropertyStatusDraft}
		if err := property.Activate(); err != nil {
			t.Errorf("Activate() error = %v", err)
		}
		if property.Status != PropertyStatusActive {
			t.Errorf("expected status %v, got %v", PropertyStatusActive, property.Status)
		}
	})

	t.Run("suspend active property", func(t *testing.T) {
		property := &Property{Status: PropertyStatusActive}
		if err := property.Suspend(); err != nil {
			t.Errorf("Suspend() error = %v", err)
		}
		if property.Status != PropertyStatusSuspended {
			t.Errorf("expected status %v, got %v", PropertyStatusSuspended, property.Status)
		}
	})

	t.Run("cannot suspend draft property", func(t *testing.T) {
		property := &Property{Status: PropertyStatusDraft}
		if err := property.Suspend(); err == nil {
			t.Error("expected error when suspending draft property")
		}
	})
}

func TestProperty_CanAcceptBooking(t *testing.T) {
	tests := []struct {
		name   string
		status PropertyStatus
		want   bool
	}{
		{"active property", PropertyStatusActive, true},
		{"draft property", PropertyStatusDraft, false},
		{"suspended property", PropertyStatusSuspended, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			property := &Property{Status: tt.status}
			got := property.CanAcceptBooking()
			if got != tt.want {
				t.Errorf("CanAcceptBooking() = %v, want %v", got, tt.want)
			}
		})
	}
}
