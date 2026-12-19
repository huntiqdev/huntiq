# Email Notifications

**Pillar:** 06 — Communication and External Integrations  
**Status:** NOT_IMPLEMENTED for provider delivery in the reviewed application wiring.  
**Sources:** `backend/internal/service/auth_service.go`, `backend/cmd/api/` service construction

`AuthService` defines an `EmailSender` interface and a `WithEmailSender` injection point. No production email sender was found wired into application initialization. Therefore email delivery is not established merely by setting `otp_gateway=email`.

For phone OTP delivery with the email gateway, the service sends only when it can find the account email and an `EmailSender` is injected; it ignores sender errors. For the admin email OTP path, a provider is called only when injected and the gateway is `email`. In production, fallback logging masks the OTP, so server logs do not provide a usable delivery channel.

No general marketplace email-notification workflow or email verification flow was found in the reviewed code. Provider configuration and successful delivery remain unverified.
