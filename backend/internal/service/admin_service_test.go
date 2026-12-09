package service

import "testing"

func TestValidateEnquiryAbuseSettings(t *testing.T) {
	tests := []struct {
		name     string
		settings map[string]string
		wantErr  bool
	}{
		{name: "defaults and disabled limits", settings: map[string]string{"enquiry_duplicate_cooldown_minutes": "0", "enquiry_account_limit_per_hour": "30"}},
		{name: "maximum supported values", settings: map[string]string{"enquiry_duplicate_cooldown_minutes": "10080", "enquiry_account_limit_per_hour": "10000"}},
		{name: "fractional cooldown rejected", settings: map[string]string{"enquiry_duplicate_cooldown_minutes": "1.5"}, wantErr: true},
		{name: "negative account limit rejected", settings: map[string]string{"enquiry_account_limit_per_hour": "-1"}, wantErr: true},
		{name: "cooldown capped", settings: map[string]string{"enquiry_duplicate_cooldown_minutes": "10081"}, wantErr: true},
		{name: "account limit capped", settings: map[string]string{"enquiry_account_limit_per_hour": "10001"}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateSettings(tt.settings)
			if (err != nil) != tt.wantErr {
				t.Fatalf("validateSettings() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
