package service

import (
	"testing"

	apperrors "github.com/your-org/used-tools-marketplace/pkg/errors"
)

func TestReuploadAndKYCAppErrors(t *testing.T) {
	reup := apperrors.PayReuploadPaymentRequired()
	if reup.Code != apperrors.ErrPayReuploadPaymentRequired || reup.HTTPStatus != 402 {
		t.Fatalf("unexpected PayReuploadPaymentRequired: code=%s status=%d", reup.Code, reup.HTTPStatus)
	}

	nid := apperrors.KYCNationalIDRequired("gold")
	if nid.Code != apperrors.ErrKYCNationalIDRequired || nid.HTTPStatus != 400 {
		t.Fatalf("unexpected KYCNationalIDRequired: code=%s status=%d", nid.Code, nid.HTTPStatus)
	}

	phoneErr := apperrors.KYCIntegratedPhoneRequired()
	if phoneErr.Code != apperrors.ErrKYCIntegratedPhoneRequired || phoneErr.HTTPStatus != 400 {
		t.Fatalf("unexpected KYCIntegratedPhoneRequired: code=%s status=%d", phoneErr.Code, phoneErr.HTTPStatus)
	}
}
