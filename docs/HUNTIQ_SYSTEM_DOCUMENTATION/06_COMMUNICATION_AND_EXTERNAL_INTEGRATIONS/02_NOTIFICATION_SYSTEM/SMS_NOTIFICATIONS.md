# DOC-06-02-04 | SMS Notifications
**Pillar:** 06 | **Status:** IMPLEMENTED | **Reviewed:** 2026-12-10  
**Source:** `backend/internal/service/sms_service.go`, `backend/internal/models/sms.go`

## SMSManager
Manages SMS delivery across configurable providers.
`smsMgr.SendOTPMessage(ctx, phone, code, purpose)` — primary OTP delivery.

## SMS Provider Configuration
Stored in DB: `SMSProviderConfig` with provider_code, provider_name, api_endpoint, sender_id, credentials (jsonb), daily_limit.

## SMS Delivery Audit
`SMSDeliveryLog`: phone_masked, purpose, provider, provider_ref, status(queued/delivered/failed/rejected), error_category, retry_count

## OTP Gateway Setting
`platform_settings.otp_gateway`: `log` (default) | `sms` | `email`
Production must set `sms` and configure an active SMS provider.

## Admin Audit
`GET /admin/sms/logs` — delivery audit log
`GET /admin/sms/test-otp` — test OTP delivery (admin only)
