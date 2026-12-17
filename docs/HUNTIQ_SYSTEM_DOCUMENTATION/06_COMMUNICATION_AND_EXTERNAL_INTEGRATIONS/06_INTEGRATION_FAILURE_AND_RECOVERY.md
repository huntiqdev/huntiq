# DOC-06-06 | Integration Failure and Recovery
**Pillar:** 06 | **Status:** IMPLEMENTED | **Reviewed:** 2026-12-10

## Telebirr Failure
Payment order status remains `PENDING` on timeout.
User can poll `GET /api/payments/orders/:id` to check status.
Webhook retry: Telebirr retries delivery. Idempotency via `payment_provider_reference_claims` prevents double-processing.
If expired: order status = `EXPIRED`. User must initiate new checkout.

## Fayda/NIDP Failure
Returns `{Status: "unavailable"}`. User shown "Fayda not currently available" message.
`nidp_provider_mode` platform setting controls fallback behavior.

## AI Failure
If Python subprocess crashes: `PythonSupervisor` auto-restarts.
If Gemini API unavailable: AI returns error; frontend shows localized error message (4 languages in `AIAssistant.tsx`).
`platform_settings.ai_maintenance_mode = true` disables AI without deployment.

## SMS Failure
If SMS provider fails: OTP code logged to server (dev) or masked (prod).
In dev: `GET /api/dev/otp` to retrieve.
In prod: manual intervention required — admin must access server logs.
Production fix: inject real EmailSender as backup delivery channel.

## Redis Failure
Redis is optional. If unavailable, `SettingsCache` falls back to DB reads.
Application continues without caching — higher DB load but functional.
