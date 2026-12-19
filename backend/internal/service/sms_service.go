package service

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math/big"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/your-org/used-tools-marketplace/internal/models"
	"github.com/your-org/used-tools-marketplace/internal/repository"
)

var (
	// Ethiopian phone numbers: Ethio Telecom (09... / +2519...). Safaricom (07) is removed.
	ethiopianPhoneRegex = regexp.MustCompile(`^(\+?251|0)?(9\d{8})$`)
)

var ErrSMSIntegrationPending = errors.New("SMS provider integration is unavailable or missing verified merchant configuration")

// NormalizeEthiopianPhone standardizes an Ethiopian phone number to canonical E.164 (+2519XXXXXXXX).
func NormalizeEthiopianPhone(raw string) (string, error) {
	cleaned := strings.TrimSpace(raw)
	cleaned = strings.ReplaceAll(cleaned, " ", "")
	cleaned = strings.ReplaceAll(cleaned, "-", "")
	cleaned = strings.ReplaceAll(cleaned, "(", "")
	cleaned = strings.ReplaceAll(cleaned, ")", "")

	matches := ethiopianPhoneRegex.FindStringSubmatch(cleaned)
	if len(matches) != 3 {
		return "", fmt.Errorf("invalid Ethiopian phone number format: %s", raw)
	}

	return "+251" + matches[2], nil
}

// MaskPhoneNumber masks middle digits of a phone number for secure logging (e.g., +25191****345).
func MaskPhoneNumber(phone string) string {
	if len(phone) < 7 {
		return "******"
	}
	prefix := phone[:6]
	suffix := phone[len(phone)-3:]
	return prefix + "****" + suffix
}

// GenerateSecureOTP generates a cryptographically secure 6-digit numeric OTP.
func GenerateSecureOTP() (string, error) {
	maxVal := big.NewInt(1000000)
	n, err := rand.Int(rand.Reader, maxVal)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}

// SMSDeliveryResult holds the outcome of an SMS delivery attempt.
type SMSDeliveryResult struct {
	ProviderRef   *string
	Status        string // queued, delivered, failed, rejected
	ErrorCategory *string
}

// SMSProvider defines the contract for outbound SMS gateways.
type SMSProvider interface {
	SendSMS(ctx context.Context, phone, message string) (*SMSDeliveryResult, error)
	HealthCheck(ctx context.Context) error
	ProviderCode() string
}

// EthioTelecomProvider implements the Ethio Telecom SMS gateway adapter.
type EthioTelecomProvider struct {
	config     *models.SMSProviderConfig
	httpClient *http.Client
}

func NewEthioTelecomProvider(cfg *models.SMSProviderConfig) *EthioTelecomProvider {
	return &EthioTelecomProvider{
		config: cfg,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (p *EthioTelecomProvider) ProviderCode() string {
	return "ethio_telecom"
}

func (p *EthioTelecomProvider) HealthCheck(ctx context.Context) error {
	return ErrSMSIntegrationPending
}

func (p *EthioTelecomProvider) SendSMS(ctx context.Context, phone, message string) (*SMSDeliveryResult, error) {
	return &SMSDeliveryResult{Status: "failed", ErrorCategory: stringPointer("integration_pending")}, ErrSMSIntegrationPending
}

func stringPointer(value string) *string { return &value }

type AfroMessageProvider struct {
	apiKey       string
	identifierID string
	sender       string
	endpoint     string
	client       *http.Client
}

func NewAfroMessageProvider(apiKey, identifierID, sender string) *AfroMessageProvider {
	return &AfroMessageProvider{
		apiKey:       strings.TrimSpace(apiKey),
		identifierID: strings.TrimSpace(identifierID),
		sender:       strings.TrimSpace(sender),
		endpoint:     "https://api.afromessage.com/api/send",
		client:       &http.Client{Timeout: 10 * time.Second},
	}
}

func (p *AfroMessageProvider) ProviderCode() string { return "afromessage" }

func (p *AfroMessageProvider) HealthCheck(ctx context.Context) error {
	if p.apiKey == "" || p.identifierID == "" || p.sender == "" {
		return ErrSMSIntegrationPending
	}
	endpoint := "https://api.afromessage.com/api/balance"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+p.apiKey)
	req.Header.Set("Accept", "application/json")
	resp, err := p.client.Do(req)
	if err != nil {
		return errors.New("AfroMessage connectivity check failed")
	}
	defer resp.Body.Close()
	var result afroMessageResponse
	if resp.StatusCode != http.StatusOK || json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&result) != nil || result.Acknowledge != "success" {
		return errors.New("AfroMessage connectivity check was rejected")
	}
	return nil
}

func (p *AfroMessageProvider) SendSMS(ctx context.Context, phone, message string) (*SMSDeliveryResult, error) {
	if p.apiKey == "" || p.identifierID == "" || p.sender == "" {
		return &SMSDeliveryResult{Status: "failed", ErrorCategory: stringPointer("configuration_missing")}, ErrSMSIntegrationPending
	}
	payload, err := json.Marshal(map[string]string{
		"from": p.identifierID, "sender": p.sender, "to": phone, "message": message,
	})
	if err != nil {
		return &SMSDeliveryResult{Status: "failed", ErrorCategory: stringPointer("request_encoding")}, errors.New("SMS request could not be encoded")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.endpoint, bytes.NewReader(payload))
	if err != nil {
		return &SMSDeliveryResult{Status: "failed", ErrorCategory: stringPointer("request_build")}, errors.New("SMS request could not be built")
	}
	req.Header.Set("Authorization", "Bearer "+p.apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	resp, err := p.client.Do(req)
	if err != nil {
		return &SMSDeliveryResult{Status: "failed", ErrorCategory: stringPointer("network_error")}, errors.New("AfroMessage request failed")
	}
	defer resp.Body.Close()
	var result afroMessageResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&result); err != nil || resp.StatusCode != http.StatusOK {
		return &SMSDeliveryResult{Status: "failed", ErrorCategory: stringPointer("provider_http_error")}, errors.New("AfroMessage rejected the SMS request")
	}
	if result.Acknowledge != "success" {
		return &SMSDeliveryResult{Status: "failed", ErrorCategory: stringPointer("provider_rejected")}, errors.New("AfroMessage rejected the SMS request")
	}
	var ref *string
	if strings.TrimSpace(result.Response.MessageID) != "" {
		value := strings.TrimSpace(result.Response.MessageID)
		ref = &value
	}
	return &SMSDeliveryResult{Status: "queued", ProviderRef: ref}, nil
}

type afroMessageResponse struct {
	Acknowledge string `json:"acknowledge"`
	Response    struct {
		MessageID string `json:"message_id"`
		Status    string `json:"status"`
	} `json:"response"`
}

type unavailableSMSProvider struct{ code string }

func (p unavailableSMSProvider) ProviderCode() string              { return p.code }
func (p unavailableSMSProvider) HealthCheck(context.Context) error { return ErrSMSIntegrationPending }
func (p unavailableSMSProvider) SendSMS(context.Context, string, string) (*SMSDeliveryResult, error) {
	return &SMSDeliveryResult{Status: "failed", ErrorCategory: stringPointer("provider_unavailable")}, ErrSMSIntegrationPending
}

// SMSManager orchestrates provider resolution, delivery logging, and phone validation.
type SMSManager struct {
	repo              *repository.SMSRepo
	deliveryObserver  func(phone, otpCode, purpose string)
	afroMessageAPIKey string
	afroMessageID     string
	afroMessageSender string
}

func NewSMSManager(repo *repository.SMSRepo) *SMSManager {
	return &SMSManager{repo: repo}
}

func (m *SMSManager) WithAfroMessageCredentials(apiKey, identifierID, sender string) *SMSManager {
	m.afroMessageAPIKey = strings.TrimSpace(apiKey)
	m.afroMessageID = strings.TrimSpace(identifierID)
	m.afroMessageSender = strings.TrimSpace(sender)
	return m
}

// SetDeliveryObserver registers an in-process callback invoked after each OTP SMS is dispatched.
// Used in tests to intercept OTP codes without touching the real SMS gateway.
func (m *SMSManager) SetDeliveryObserver(fn func(phone, otpCode, purpose string)) {
	m.deliveryObserver = fn
}

// SendOTPMessage normalizes phone, records delivery audit, dispatches SMS, and updates audit status.
func (m *SMSManager) SendOTPMessage(ctx context.Context, rawPhone, otpCode, purpose string) error {
	normalizedPhone, err := NormalizeEthiopianPhone(rawPhone)
	if err != nil {
		return err
	}

	maskedPhone := MaskPhoneNumber(normalizedPhone)
	message := fmt.Sprintf("Your HUNTIQ verification code is %s. Valid for 5 minutes. Do not share this code.", otpCode)

	var provider SMSProvider
	var providerCode string
	var providerID int

	cfg, err := m.repo.GetActiveProviderConfig(ctx)
	if err == nil && cfg != nil && cfg.IsActive && cfg.APIEndpoint != "" {
		providerCode = cfg.ProviderCode
		providerID = cfg.ID
		switch cfg.ProviderCode {
		case "fida":
			provider = unavailableSMSProvider{code: cfg.ProviderCode}
		case "ethio_telecom":
			provider = NewEthioTelecomProvider(cfg)
		case "afromessage":
			provider = NewAfroMessageProvider(m.afroMessageAPIKey, m.afroMessageID, m.afroMessageSender)
		default:
			provider = unavailableSMSProvider{code: cfg.ProviderCode}
		}
	} else {
		providerCode = "unconfigured"
		provider = unavailableSMSProvider{code: providerCode}
	}

	// 1. Create audit log entry with status 'queued'
	logEntry := &models.SMSDeliveryLog{
		PhoneMasked: maskedPhone,
		Purpose:     purpose,
		Provider:    providerCode,
		Status:      "queued",
		RetryCount:  0,
	}

	logID, err := m.repo.SaveDeliveryLog(ctx, logEntry)
	if err != nil {
		log.Printf("[SMSManager] Warning: failed to save delivery log: %v", err)
	}

	// 2. Dispatch SMS
	result, sendErr := provider.SendSMS(ctx, normalizedPhone, message)

	// 3. Update audit log
	if logID > 0 {
		if result != nil {
			_ = m.repo.UpdateDeliveryLogStatus(ctx, logID, result.Status, result.ProviderRef, result.ErrorCategory)
		} else if sendErr != nil {
			errCat := "dispatch_exception"
			_ = m.repo.UpdateDeliveryLogStatus(ctx, logID, "failed", nil, &errCat)
		}
	}

	if providerID > 0 && result != nil && (result.Status == "queued" || result.Status == "delivered") {
		_ = m.repo.IncrementDailySent(ctx, providerID)
	}

	// Notify in-process observer (used in tests to capture OTP without real SMS gateway).
	if m.deliveryObserver != nil {
		m.deliveryObserver(normalizedPhone, otpCode, purpose)
	}

	return sendErr
}
