# DOC-06-02-03 | Email Notifications
**Pillar:** 06 | **Status:** PARTIALLY_IMPLEMENTED | **Reviewed:** 2026-12-10

## Current State
Email delivery is defined as an interface but no implementation is injected.

```go
type EmailSender interface {
    SendOTP(to, code, purpose string) error
}
// Injected via authSvc.WithEmailSender(e EmailSender)
```

If `emailSender == nil` and `otp_gateway=email`, the OTP code is logged to server stdout only.

## Admin Email (Primary Use Case)
Admin accounts require email (for 2FA OTP in production).
If no EmailSender configured: code visible in server logs only — admin may be locked out without server access.

## Production Requirement (P0)
Inject a real EmailSender before production:
- SendGrid, AWS SES, SMTP, or similar
- Must implement `SendOTP(to, code, purpose string) error`
- Required for admin 2FA in production

## Marketplace Users
Email is optional for marketplace users. No email verification flow.
Email placeholder generated if omitted: `{role}_{4randhex}@noemail.local`
