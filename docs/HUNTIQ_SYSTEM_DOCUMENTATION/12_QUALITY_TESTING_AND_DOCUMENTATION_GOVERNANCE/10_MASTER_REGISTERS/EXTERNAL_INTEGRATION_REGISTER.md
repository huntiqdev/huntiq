# External Integration Register

**Source:** `backend/internal/config/config.go`, `backend/cmd/api/routes.go`, `backend/ai/script.py`

## Integration Register

| # | Integration | Direction(s) | Credential Source | Implementation Status |
|---|-------------|--------------|-------------------|-----------------------|
| 1 | Google Gemini API | Outbound (Python engine → Gemini REST) | `GEMINI_API_KEY`, `GEMINI_MODEL` | ✅ Implemented (stdlib HTTP, no SDK) |
| 2 | Telebirr payment gateway | Outbound order creation + inbound webhook (`/api/telebirr/webhook`, `/api/payments/webhook/:provider`) | `TELEBIRR_APP_ID/APP_KEY/SHORT_CODE/API_ENDPOINT` | ✅ Implemented; operating mode `demo`; fails closed without credentials |
| 3 | Chapa payments | Inbound webhook path `/api/chapa/webhook` | Provider signatures | ⚠️ Stub only — no live client |
| 4 | CBE (Commercial Bank of Ethiopia) | Inbound webhook path `/api/cbe/webhook` | Provider signatures | ⚠️ Stub only — no live client |
| 5 | NIDP / Fayda eKYC | Outbound verification + callback `/api/identity/callback` | `NIDP_CLIENT_ID/CLIENT_SECRET/WEBHOOK_SECRET`, timeout 15s | ⚠️ Adapter implemented; `NIDP_ENABLED=false`, provider mode `unavailable` |
| 6 | ULTRA customer domains | Outbound DNS/CNAME verification toward `ULTRA_BASE_CNAME` | DNS | ✅ Implemented as part of ULTRA domain verify flow |
| 7 | PostgreSQL | Outbound pooled TCP | `DB_*` or `DATABASE_URL` | ✅ Required core |
| 8 | Redis | Outbound optional | `REDIS_ADDR` et al. | ✅ Optional |
| 9 | Reverse proxy / CDN (TLS) | Inbound | Infrastructure | ✅ Deployment-level dependency |

## Confirmed Absent Integrations

| Capability | Evidence |
|-----------|----------|
| WebSocket server | No websocket routes/libraries anywhere in the manifests or route file |
| LinkedIn OAuth | No LinkedIn client code or routes exist |
| Email/SMTP delivery provider | Interface-only: `EmailSender` interface and `otp_gateway` setting exist (`internal/service/auth_service.go`); no SendGrid/SES/SMTP implementation injected — OTP codes fall back to server logs | ⚠️ adapter present, provider absent — delivery gap, not interface gap |

## Webhook Exemption Surface

All provider callback paths are exempt from geo-block and CSRF (they cannot present browser credentials): telebirr/chapa/cbe/payments webhooks, `/api/webhooks`, `/api/identity/callback`.

## Register Maintenance Rule

Any new provider integration must record direction, credential source, implementation status (implemented/stub/absent), and webhook exemptions here and in the Pillar 06 integration documents within the same change.
