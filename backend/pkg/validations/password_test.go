package validations

import (
	"testing"
)

func TestValidateAccountPassword(t *testing.T) {
	tests := []struct {
		name        string
		password    string
		phone       string
		wantValid   bool
		wantErrKey  string
	}{
		// Valid cases
		{
			name:       "valid 6-digit random PIN",
			password:   "482915",
			phone:      "0911223344",
			wantValid:  true,
			wantErrKey: "",
		},
		{
			name:       "valid PIN with pairs",
			password:   "112233",
			phone:      "0920456123",
			wantValid:  true,
			wantErrKey: "",
		},
		{
			name:       "valid PIN with single repeated digit (twice)",
			password:   "951357",
			phone:      "0911223344",
			wantValid:  true,
			wantErrKey: "",
		},
		// Length and format errors
		{
			name:       "too short - 5 digits",
			password:   "12345",
			phone:      "0911223344",
			wantValid:  false,
			wantErrKey: "account_password_must_be_6_digits",
		},
		{
			name:       "too long - 7 digits",
			password:   "1234567",
			phone:      "0911223344",
			wantValid:  false,
			wantErrKey: "account_password_must_be_6_digits",
		},
		{
			name:       "non-numeric characters",
			password:   "12345a",
			phone:      "0911223344",
			wantValid:  false,
			wantErrKey: "account_password_must_be_6_digits",
		},
		// Phone substring errors
		{
			name:       "matches phone slice",
			password:   "112233",
			phone:      "0911223344", // contains 112233
			wantValid:  false,
			wantErrKey: "account_password_phone_substring",
		},
		{
			name:       "matches international phone slice",
			password:   "251911",
			phone:      "+251911223344", // contains 251911
			wantValid:  false,
			wantErrKey: "account_password_phone_substring",
		},
		{
			name:       "matches reversed phone slice",
			password:   "443322",
			phone:      "0911223344", // reverse contains 443322
			wantValid:  false,
			wantErrKey: "account_password_phone_substring",
		},
		// Consecutive sequences
		{
			name:       "increasing consecutive 123456",
			password:   "123456",
			phone:      "0911223344",
			wantValid:  false,
			wantErrKey: "account_password_consecutive",
		},
		{
			name:       "increasing consecutive 234567",
			password:   "234567",
			phone:      "0911223344",
			wantValid:  false,
			wantErrKey: "account_password_consecutive",
		},
		{
			name:       "increasing consecutive 012345",
			password:   "012345",
			phone:      "0911223344",
			wantValid:  false,
			wantErrKey: "account_password_consecutive",
		},
		{
			name:       "decreasing consecutive 654321",
			password:   "654321",
			phone:      "0911223344",
			wantValid:  false,
			wantErrKey: "account_password_consecutive",
		},
		{
			name:       "decreasing consecutive 987654",
			password:   "987654",
			phone:      "0911223344",
			wantValid:  false,
			wantErrKey: "account_password_consecutive",
		},
		// Repeated digits limit (> 2 occurrences)
		{
			name:       "single digit repeated 3 times",
			password:   "111234",
			phone:      "0920456123",
			wantValid:  false,
			wantErrKey: "account_password_repeat_limit",
		},
		{
			name:       "single digit repeated 3 times spread out",
			password:   "121314",
			phone:      "0920456123",
			wantValid:  false,
			wantErrKey: "account_password_repeat_limit",
		},
		{
			name:       "all same digit 111111",
			password:   "111111",
			phone:      "0920456123",
			wantValid:  false,
			wantErrKey: "account_password_repeat_limit",
		},
		// Distinct numbers count (< 3 distinct)
		{
			name:       "only 2 distinct digits 112211",
			password:   "112211",
			phone:      "0920456123",
			wantValid:  false,
			wantErrKey: "account_password_repeat_limit", // '1' is repeated 4 times
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotValid, gotErrKey := ValidateAccountPassword(tt.password, tt.phone)
			if gotValid != tt.wantValid {
				t.Errorf("ValidateAccountPassword(%q, %q) gotValid = %v, want %v", tt.password, tt.phone, gotValid, tt.wantValid)
			}
			if gotErrKey != tt.wantErrKey {
				t.Errorf("ValidateAccountPassword(%q, %q) gotErrKey = %q, want %q", tt.password, tt.phone, gotErrKey, tt.wantErrKey)
			}
		})
	}
}
