package service

import (
	"context"
	"log"

	"github.com/your-org/used-tools-marketplace/internal/models"
	"github.com/your-org/used-tools-marketplace/internal/repository"
	apperrors "github.com/your-org/used-tools-marketplace/pkg/errors"
	"github.com/your-org/used-tools-marketplace/pkg/validations"
)

// NormalSMSOTPService handles System #1: regular account SMS OTPs (register, login, reset_password, phone_change, account_security).
// Completely isolated from National ID OTP workflows.
type NormalSMSOTPService struct {
	repo    *repository.DualOTPRepo
	sms     *SMSManager
	devMode bool
}

func NewNormalSMSOTPService(repo *repository.DualOTPRepo, sms *SMSManager, devMode bool) *NormalSMSOTPService {
	return &NormalSMSOTPService{repo: repo, sms: sms, devMode: devMode}
}

func (s *NormalSMSOTPService) SendPhoneOTP(ctx context.Context, rawPhone, purpose, userType, requestIP string, userID *int) error {
	if !repository.AllowedNormalSMSPurposes[purpose] {
		if repository.AllowedNationalIDPurposes[purpose] {
			return apperrors.OTPWrongSystem("National ID verification OTPs must use the National ID OTP channel")
		}
		return apperrors.ValRequired("valid purpose")
	}
	pr := validations.ValidateEthiopianPhone(rawPhone)
	if !pr.Valid {
		return apperrors.ValPhoneInvalid()
	}
	plainCode, err := s.repo.CreateNormalSMSOTP(ctx, pr.Normalized, "", purpose, userType, requestIP, userID, 10)
	if err != nil {
		return err
	}
	if s.sms != nil {
		if err := s.sms.SendOTPMessage(ctx, pr.Normalized, plainCode, purpose); err != nil && !s.devMode {
			return err
		}
	}
	if s.devMode {
		log.Printf("[NORMAL_SMS_OTP] Dispatched to %s purpose=%s (code hashed in DB)", MaskPhoneNumber(pr.Normalized), purpose)
	}
	return nil
}

func (s *NormalSMSOTPService) VerifyPhoneOTP(ctx context.Context, rawPhone, code, purpose string) error {
	pr := validations.ValidateEthiopianPhone(rawPhone)
	if !pr.Valid {
		return apperrors.ValPhoneInvalid()
	}
	return s.repo.VerifyNormalSMSOTP(ctx, pr.Normalized, "", code, purpose)
}

// NationalIDOTPService handles System #2: official National ID Provider-bound OTP workflows.
// Only sends to the phone hash registered with the official ID provider session; rejects client-arbitrary phones and normal auth purposes.
type NationalIDOTPService struct {
	repo    *repository.DualOTPRepo
	sms     *SMSManager
	devMode bool
}

func NewNationalIDOTPService(repo *repository.DualOTPRepo, sms *SMSManager, devMode bool) *NationalIDOTPService {
	return &NationalIDOTPService{repo: repo, sms: sms, devMode: devMode}
}

func (s *NationalIDOTPService) SendProviderBoundOTP(ctx context.Context, userID int, identitySessionID *int, purpose, providerCode, providerPhoneE164, providerPhoneMasked string) (*models.NationalIDOTPSession, error) {
	if !repository.AllowedNationalIDPurposes[purpose] {
		return nil, apperrors.OTPWrongSystem("Normal authentication OTP purposes cannot use National ID OTP")
	}
	pr := validations.ValidateEthiopianPhone(providerPhoneE164)
	if !pr.Valid {
		return nil, apperrors.NIDPUnavailable("official National ID provider response did not include a valid Ethiopian phone number")
	}
	sess, plainCode, err := s.repo.CreateNationalIDOTPSession(ctx, userID, identitySessionID, purpose, providerCode, pr.Normalized, providerPhoneMasked, 5)
	if err != nil {
		return nil, err
	}
	if s.sms != nil {
		if err := s.sms.SendOTPMessage(ctx, pr.Normalized, plainCode, "nid_"+purpose); err != nil && !s.devMode {
			return nil, err
		}
	}
	return sess, nil
}

func (s *NationalIDOTPService) VerifyProviderBoundOTP(ctx context.Context, userID int, sessionUID, purpose, code string) (*models.NationalIDOTPSession, error) {
	return s.repo.VerifyNationalIDOTPSession(ctx, userID, sessionUID, purpose, code)
}
