package validations

import (
	"testing"
)

func TestValidateEthiopianPhone(t *testing.T) {
	tests := []struct {
		name       string
		phone      string
		wantValid  bool
		wantNorm   string
		wantErrMsg string
	}{
		// Valid Ethio Telecom variants
		{name: "local 09", phone: "0911223344", wantValid: true, wantNorm: "+251911223344"},
		{name: "international +2519", phone: "+251911223344", wantValid: true, wantNorm: "+251911223344"},
		{name: "international with spaces", phone: "+251 911 22 33 44", wantValid: true, wantNorm: "+251911223344"},
		{name: "dashed format", phone: "0911-22-33-44", wantValid: true, wantNorm: "+251911223344"},
		{name: "9 digits starting with 9", phone: "911223344", wantValid: true, wantNorm: "+251911223344"},
		{name: "2519 without plus", phone: "251911223344", wantValid: true, wantNorm: "+251911223344"},
		{name: "seeded admin phone", phone: "0911000000", wantValid: true, wantNorm: "+251911000000"},

		// Safaricom rejected
		{name: "safaricom local 07", phone: "0711223344", wantValid: false, wantErrMsg: "safaricom_not_supported"},
		{name: "safaricom intl +2517", phone: "+251711223344", wantValid: false, wantErrMsg: "safaricom_not_supported"},

		// Foreign country rejected
		{name: "US phone", phone: "+15551234567", wantValid: false, wantErrMsg: "only_ethiopian_numbers_allowed"},
		{name: "UK phone", phone: "+447911123456", wantValid: false, wantErrMsg: "only_ethiopian_numbers_allowed"},

		// Bogus / consecutive / repeated rejected
		{name: "ascending 912345678", phone: "0912345678", wantValid: false, wantErrMsg: "phone_bogus_or_sequential"},
		{name: "descending 987654321", phone: "0987654321", wantValid: false, wantErrMsg: "phone_bogus_or_sequential"},
		{name: "all 1s", phone: "0911111111", wantValid: false, wantErrMsg: "phone_bogus_or_sequential"},
		{name: "all 2s", phone: "0922222222", wantValid: false, wantErrMsg: "phone_bogus_or_sequential"},
		{name: "repeated blocks 11112222", phone: "0911112222", wantValid: false, wantErrMsg: "phone_bogus_or_sequential"},
		{name: "alternating 12121212", phone: "0912121212", wantValid: false, wantErrMsg: "phone_bogus_or_sequential"},
		{name: "all zeros", phone: "0900000000", wantValid: false, wantErrMsg: "phone_bogus_or_sequential"},

		// Invalid lengths
		{name: "empty", phone: "", wantValid: false, wantErrMsg: "phone_required"},
		{name: "too short", phone: "09112233", wantValid: false, wantErrMsg: "phone_invalid"},
		{name: "too long", phone: "091122334455", wantValid: false, wantErrMsg: "phone_invalid"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := ValidateEthiopianPhone(tt.phone)
			if res.Valid != tt.wantValid {
				t.Errorf("ValidateEthiopianPhone(%q) valid = %v, want %v (error: %s)", tt.phone, res.Valid, tt.wantValid, res.Error)
			}
			if tt.wantValid && res.Normalized != tt.wantNorm {
				t.Errorf("ValidateEthiopianPhone(%q) norm = %q, want %q", tt.phone, res.Normalized, tt.wantNorm)
			}
			if !tt.wantValid && tt.wantErrMsg != "" && res.Error != tt.wantErrMsg {
				t.Errorf("ValidateEthiopianPhone(%q) error = %q, want %q", tt.phone, res.Error, tt.wantErrMsg)
			}
		})
	}
}
