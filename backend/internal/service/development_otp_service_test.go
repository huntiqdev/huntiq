package service

import (
	"context"
	"errors"
	"testing"
)

func TestDevelopmentOTPServiceFailsClosedWhenDisabled(t *testing.T) {
	svc := NewDevelopmentOTPService(nil, nil, false, []int{42})
	if _, err := svc.Generate(context.Background(), 42, "register"); !errors.Is(err, ErrDevelopmentOTPUnavailable) {
		t.Fatalf("Generate() error = %v, want ErrDevelopmentOTPUnavailable", err)
	}
}

func TestDevelopmentOTPServiceRequiresConfiguredTestIdentity(t *testing.T) {
	svc := NewDevelopmentOTPService(nil, nil, true, nil)
	if _, err := svc.Generate(context.Background(), 42, "register"); !errors.Is(err, ErrDevelopmentOTPUnavailable) {
		t.Fatalf("Generate() error = %v, want ErrDevelopmentOTPUnavailable", err)
	}
}

func TestDevelopmentOTPKeySeparatesIdentityAndPurpose(t *testing.T) {
	first := developmentOTPKey(1, "REGISTER")
	if first != "1:register" {
		t.Fatalf("unexpected OTP key: %q", first)
	}
	if first == developmentOTPKey(11, "register") || first == developmentOTPKey(1, "login") {
		t.Fatal("OTP keys collided across users or purposes")
	}
}
