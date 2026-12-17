# DOC-06-04-05 | SMS Provider Integration
**Pillar:** 06 | **Status:** PARTIALLY_IMPLEMENTED | **Reviewed:** 2026-12-10  
**Source:** `backend/internal/service/sms_service.go`, `backend/internal/models/sms.go`

## Architecture
SMSManager abstracts provider selection. Multiple providers can be configured in `provider_configs` DB table.

## Provider Selection
Active provider flagged in DB (`is_default=true`). Daily limits tracked (`daily_limit`, `daily_sent`).

## Configuration
Per-provider: `provider_code`, `provider_name`, `api_endpoint`, `sender_id`, `credentials` (jsonb), `daily_limit`

## OTP Gateway Setting
`platform_settings.otp_gateway = "sms"` to enable SMS delivery.
Default `"log"` = OTPs only appear in server logs.

## Delivery Audit
`SMSDeliveryLog`: masked phone, purpose, provider, status, error_category, retry_count

## Production Setup
1. Configure active SMS provider in `provider_configs` table or via platform settings
2. Set `otp_gateway = sms`
3. Set `sender_id` to HUNTIQ's registered sender ID
4. Test with `GET /admin/sms/test-otp` (admin endpoint)

## Admin Monitoring
`GET /admin/sms/logs` — delivery audit. Useful for diagnosing OTP delivery failures.
