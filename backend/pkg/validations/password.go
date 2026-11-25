package validations

import (
	"strings"
	"unicode"
)

const MinPasswordLength = 6
const AccountPasswordLength = 6

// ValidateAccountPassword validates the HUNTIQ 6-digit numeric PIN security policy:
// 1. Exactly 6 numeric digits (0-9).
// 2. Cannot match any 6-digit substring of the user's phone number or reversed phone number.
// 3. Cannot be consecutive increasing numbers (e.g. 123456, 234567, 345678, 456789, 567890, 012345).
// 4. Cannot be consecutive decreasing numbers (e.g. 654321, 987654, 876543, 765432, 543210, 432109).
// 5. No digit can be repeated more than 2 times (e.g. 111234 or 121314 is rejected, 112233 is allowed).
// 6. Must contain at least 3 distinct digits (e.g. 111111 or 112211 is rejected).
func ValidateAccountPassword(password string, phone string) (bool, string) {
	// Rule 1: Exactly 6 characters
	if len(password) != AccountPasswordLength {
		return false, "account_password_must_be_6_digits"
	}

	// Rule 1b: Numbers only
	for _, ch := range password {
		if !unicode.IsDigit(ch) {
			return false, "account_password_must_be_6_digits"
		}
	}

	// Rule 2: Cannot contain phone number sequence (forward or reverse)
	if phone != "" {
		phoneDigits := extractDigits(phone)
		if len(phoneDigits) >= 6 {
			if strings.Contains(phoneDigits, password) {
				return false, "account_password_phone_substring"
			}
			revPhone := reverseString(phoneDigits)
			if strings.Contains(revPhone, password) {
				return false, "account_password_phone_substring"
			}
		}
	}

	// Rule 3: Cannot be consecutive increasing or decreasing numbers
	digits := []byte(password)
	isIncreasing := true
	isDecreasing := true
	for i := 0; i < 5; i++ {
		if int(digits[i+1])-int(digits[i]) != 1 {
			isIncreasing = false
		}
		if int(digits[i])-int(digits[i+1]) != 1 {
			isDecreasing = false
		}
	}
	if isIncreasing || isDecreasing {
		return false, "account_password_consecutive"
	}

	// Rule 4: No digit repeated more than 2 times
	freq := make(map[byte]int)
	for _, b := range digits {
		freq[b]++
		if freq[b] > 2 {
			return false, "account_password_repeat_limit"
		}
	}

	// Rule 5: At least 3 different numbers
	if len(freq) < 3 {
		return false, "account_password_min_distinct"
	}

	return true, ""
}

func extractDigits(s string) string {
	var b strings.Builder
	for _, ch := range s {
		if unicode.IsDigit(ch) {
			b.WriteRune(ch)
		}
	}
	return b.String()
}

func reverseString(s string) string {
	r := []rune(s)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}
	return string(r)
}

func isAllDigits(s string) bool {
	if len(s) == 0 {
		return false
	}
	for _, ch := range s {
		if !unicode.IsDigit(ch) {
			return false
		}
	}
	return true
}

// ValidatePassword validates password requirements.
// For 6-digit numeric passwords, enforces the account PIN policy.
// For admin/staff passwords, enforces complex password rules (min 8 characters, upper, lower, digit).
func ValidatePassword(password string) (bool, string) {
	if len(password) == AccountPasswordLength && isAllDigits(password) {
		return ValidateAccountPassword(password, "")
	}

	if len(password) < 8 {
		return false, "account_password_must_be_6_digits"
	}

	var hasUpper, hasLower, hasDigit bool
	for _, ch := range password {
		switch {
		case unicode.IsUpper(ch):
			hasUpper = true
		case unicode.IsLower(ch):
			hasLower = true
		case unicode.IsDigit(ch):
			hasDigit = true
		}
	}

	if !hasUpper {
		return false, "password_needs_upper"
	}
	if !hasLower {
		return false, "password_needs_lower"
	}
	if !hasDigit {
		return false, "password_needs_digit"
	}

	return true, ""
}

// PasswordErrorMessage converts a validation error key to a human-readable message.
func PasswordErrorMessage(errKey string) string {
	switch errKey {
	case "account_password_must_be_6_digits":
		return "password must be exactly 6 digits (numbers only)"
	case "account_password_phone_substring":
		return "password cannot match or be part of your phone number"
	case "account_password_consecutive":
		return "password cannot be consecutive numbers (e.g. 123456 or 654321)"
	case "account_password_repeat_limit":
		return "no number can be repeated more than 2 times"
	case "account_password_min_distinct":
		return "password must contain at least 3 different numbers"
	case "password_min":
		return "password must be at least 6 digits"
	case "password_needs_upper":
		return "password must contain at least one uppercase letter"
	case "password_needs_lower":
		return "password must contain at least one lowercase letter"
	case "password_needs_digit":
		return "password must contain at least one number"
	default:
		return "invalid password"
	}
}
