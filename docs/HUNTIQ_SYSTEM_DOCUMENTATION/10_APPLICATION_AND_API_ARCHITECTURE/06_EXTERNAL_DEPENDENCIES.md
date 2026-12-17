# External Dependencies

**Source:** `backend/internal/config/config.go`, `backend/cmd/api/routes.go`, `backend/ai/script.py`

## External Service Register

| Service | Direction | Transport | Auth | Status |
|---------|-----------|-----------|------|--------|
| Google Gemini API | Outbound (Python engine) | HTTPS REST via stdlib `urllib` | `GEMINI_API_KEY` env | ✅ Implemented; model selected by `GEMINI_MODEL` |
| Telebirr payment gateway | Outbound + inbound webhook | HTTPS JSON | `TELEBIRR_APP_ID`, `TELEBIRR_APP_KEY`, `TELEBIRR_SHORT_CODE` | ✅ Implemented; operating mode `demo` (config-keyed) |
| Chapa payment gateway | Inbound webhook | HTTPS webhook path `/api/chapa/webhook` | Provider signature | ⚠️ Stub only — no live integration implemented |
| CBE (Commercial Bank of Ethiopia) | Inbound webhook | HTTPS webhook path `/api/cbe/webhook` | Provider signature | ⚠️ Stub only — no live integration implemented |
| NIDP / Fayda eKYC | Outbound + inbound callback | HTTPS JSON | `NIDP_CLIENT_ID`, `NIDP_CLIENT_SECRET`, webhook secret | ⚠️ Implemented adapter; provider mode `unavailable` (`NIDP_ENABLED=false`) |
| Google DNS / CNAME verification (ULTRA domains) | Outbound DNS checks for custom domain verification | DNS | none | Part of ULTRA domain verify flow |
| Cloudflare CDN / reverse proxy | Inbound | TLS termination for both apps | infra-level | Deployment-level dependency |
| PostgreSQL | Outbound | TCP pgx binary protocol | `DB_USER`/`DB_PASSWORD` or `DATABASE_URL` | ✅ Required |
| Redis | Outbound | TCP RESP | optional `REDIS_PASSWORD` | Optional |

## Explicitly Confirmed Absent Integrations

| Capability | Status |
|-----------|--------|
| WebSocket server | ❌ Absent — no websocket routes or libraries |
| LinkedIn OAuth | ❌ Absent — no LinkedIn client code or routes |
| Email/OTP gateway | ⚠️ Interface implemented, no provider — `EmailSender` interface + `WithEmailSender` injection exist in `internal/service/auth_service.go`; `otp_gateway` platform setting selects email delivery; with no injected sender, OTP codes are logged server-side only (admin 2FA lockout risk documented in Pillar 06/08) |
| SMS provider beyond OTP plumbing | OTP dispatch depends on the configured provider integration; no third-party SMS SDK appears in `go.mod` |

## Webhook Inbound Surface

Payment/identity callback paths are exempt from geo-block and CSRF (they cannot present browser credentials):

```
/api/telebirr/webhook      /api/payments/webhook/:provider
/api/chapa/webhook         /api/identity/callback
/api/cbe/webhook           /api/webhooks
```

Each handler validates provider-specific payloads/signatures before state transitions; demo simulation is confined to `POST /api/payments/demo/simulate` under demo operating mode.

## Failure Isolation

- Gemini/Python failure degrades AI chat to instant-reply fallback; the rest of the API is unaffected.
- NIDP being unavailable disables national-ID verification flows without blocking registration.
- Telebirr demo mode keeps payment flows functional for testing; live mode requires production credentials in environment only (never in code).
