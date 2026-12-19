# SMS Notifications and OTP Delivery

**Pillar:** 06 — Communication and External Integrations  
**Status:** PARTIALLY_IMPLEMENTED — OTP routing and audit records exist; provider delivery depends on configuration and remains unverified.  
**Sources:** `backend/internal/service/sms_service.go`, `backend/internal/repository/sms_repo.go`, `backend/internal/service/auth_service.go`, `backend/internal/config/config.go`

## Routing and provider status

Normal phone OTP delivery reads the `otp_gateway` platform setting. With `sms`, `SMSManager` selects an enabled SMS provider row from `provider_configs`. AfroMessage credentials (`AFROMESSAGE_API_KEY`, `AFROMESSAGE_IDENTIFIER_ID`, `AFROMESSAGE_SENDER`) come from environment configuration. The checked-in AfroMessage adapter sends an authenticated HTTPS request and treats the provider's accepted response as `queued`; it does not verify handset delivery. Credentials and live provider operation were not inspected.

The Ethio Telecom adapter and unknown provider codes fail as integration pending/unavailable. A configured database row alone does not establish successful delivery. If the SMS manager is absent, the auth service logs a masked phone notice and returns without calling a provider.

## Audit records

Delivery attempts are stored in generic `audit_logs` under domain `sms_delivery`, with a masked phone, purpose, provider, status, and limited error/reference details. The current code does not implement delivery retries or a provider delivery callback in this path; the retry count is initialized to zero. “Queued” means provider acceptance, not confirmed delivery.

The admin route `GET /api/admin/sms/logs` is permission-gated. The route file does not register the `/admin/sms/test-otp` endpoint described in older documentation.

## OTP behavior

`AuthService.SendOTP` accepts normal OTP purposes and uses a separate national-identity OTP service for NIDP purposes. The default gateway is `log`. Production OTP delivery and SMS credentials remain deployment-dependent. See the identity and authentication documentation for OTP purpose separation, expiry, and verification rules.
