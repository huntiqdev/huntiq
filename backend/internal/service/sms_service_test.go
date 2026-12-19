package service

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestAfroMessageUsesDocumentedAuthenticatedRequestAndReportsQueued(t *testing.T) {
	provider := NewAfroMessageProvider("test-token", "identifier-1", "HUNTIQ")
	provider.client = &http.Client{Transport: testRoundTripper(func(r *http.Request) (*http.Response, error) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/send" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer test-token" {
			t.Errorf("Authorization = %q, want bearer token", got)
		}
		var payload map[string]string
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Errorf("decode request: %v", err)
		}
		if payload["from"] != "identifier-1" || payload["sender"] != "HUNTIQ" || payload["to"] != "+251911000000" || payload["message"] != "Your HUNTIQ verification code is 123456" {
			t.Errorf("request payload does not match provider contract: %#v", payload)
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(`{"acknowledge":"success","response":{"status":"Send is in progress...","message_id":"sms-123"}}`)), Header: make(http.Header)}, nil
	})}
	result, err := provider.SendSMS(context.Background(), "+251911000000", "Your HUNTIQ verification code is 123456")
	if err != nil {
		t.Fatalf("SendSMS() error = %v", err)
	}
	if result.Status != "queued" {
		t.Fatalf("status = %q, want queued", result.Status)
	}
	if result.ProviderRef == nil || *result.ProviderRef != "sms-123" {
		t.Fatalf("provider reference = %v, want sms-123", result.ProviderRef)
	}
}

func TestAfroMessageRejectsProviderErrorWithoutReturningSensitiveBody(t *testing.T) {
	provider := NewAfroMessageProvider("test-token", "identifier-1", "HUNTIQ")
	provider.client = &http.Client{Transport: testRoundTripper(func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(`{"acknowledge":"error","response":{"errors":["recipient rejected"]}}`)), Header: make(http.Header)}, nil
	})}
	result, err := provider.SendSMS(context.Background(), "+251911000000", "code 123456")
	if err == nil || result == nil || result.Status != "failed" {
		t.Fatalf("SendSMS() = (%+v, %v), want failed result and error", result, err)
	}
	if strings.Contains(err.Error(), "recipient rejected") || strings.Contains(err.Error(), "123456") {
		t.Fatalf("provider response or message leaked through error: %v", err)
	}
}

type testRoundTripper func(*http.Request) (*http.Response, error)

func (f testRoundTripper) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestAfroMessageDoesNotPretendToSendWithoutCredentials(t *testing.T) {
	provider := NewAfroMessageProvider("", "", "")
	result, err := provider.SendSMS(context.Background(), "+251911000000", "test")
	if err == nil || result == nil || result.Status != "failed" {
		t.Fatalf("SendSMS() = (%+v, %v), want explicit failed/unavailable", result, err)
	}
	if err := provider.HealthCheck(context.Background()); err == nil {
		t.Fatal("HealthCheck() must fail when credentials are absent")
	}
}
