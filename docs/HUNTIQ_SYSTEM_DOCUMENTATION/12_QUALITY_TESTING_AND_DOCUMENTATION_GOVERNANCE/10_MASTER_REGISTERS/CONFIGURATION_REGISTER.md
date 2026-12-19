# Configuration Register

**Source:** `backend/internal/config/config.go`, `backend/ai/policy.json`, `backend/cmd/api/routes.go`, `frontend/package.json`

## A. Required Environment Variables (fatal at startup when missing/invalid)

| Variable | Validation | Effect |
|----------|-----------|--------|
| `JWT_SECRET` | ≥ 32 chars | Signs all access tokens |
| `OTP_ENCRYPT_KEY` | ≥ 32 decoded bytes, valid base64 | Legacy OTP AES-GCM plus OTP/identity HMAC operations; current normal SMS OTPs are hash-backed |
| `ALLOW_ORIGIN` | non-empty | CORS/CSRF origin authority |
| `FRONTEND_URL` | non-empty | Payment return URLs, referral links |
| `APP_BASE_URL` | non-empty | Webhook/notify URL base |
| `DB_USER`/`DB_NAME` or `DATABASE_URL` | one path present | PostgreSQL connection |

## B. Optional Environment Variables (defaults)

| Variable | Default | Effect |
|----------|---------|--------|
| `DB_HOST`/`DB_PORT`/`DB_PASSWORD`/`DB_SSLMODE` | localhost/5432/—/disable | DB connection (SSL must be raised in production) |
| `DB_MAX_CONNS`/`DB_MIN_CONNS` | 25/5 | pgxpool sizing |
| `APP_PORT` | 8080 | API listen port |
| `APP_ENV` | unset | `development` enables development behavior and relaxed auth/OTP limits; does not alone register the OTP console |
| `DEV_OTP_CONSOLE_ENABLED` | false | Enables development OTP console route registration only with `APP_ENV=development`; allowlist and isolated DB checks also apply |
| `PAYMENT_SIMULATOR_ENABLED` | false | Enables development payment simulator routes only with `APP_ENV=development`; isolated test accounts/database are required |
| `ENABLE_ETHIOPIA_GEOBLOCK` | false | Ethiopia-only IP gate |
| `UPLOAD_DIR`/`MAX_UPLOAD_MB` | `./uploads`/20 | Upload directory; `MAX_UPLOAD_MB` is read by config but not wired to the upload handler, which is constructed with 20 MB |
| `REDIS_ADDR`/`REDIS_PASSWORD`/`REDIS_DB` | empty/empty/0 | Optional cache; empty disables |
| `TELEBIRR_APP_ID`/`APP_KEY`/`SHORT_CODE`/`API_ENDPOINT` | empty | Telebirr credentials; empty fails closed |
| `TELEBIRR_NOTIFY_URL`/`RETURN_URL` | derived from base/frontend URLs | Webhook/return endpoints |
| `NIDP_ENABLED`/`ENDPOINT`/`CLIENT_ID`/`CLIENT_SECRET`/`WEBHOOK_SECRET` | false/empty… | Fayda eKYC (currently unavailable) |
| `NIDP_TIMEOUT_SEC` | 15 | Identity call timeout |
| `ULTRA_BASE_CNAME` | `domains.huntiq.et` | ULTRA domain verification target |
| `GEMINI_API_KEY` | empty | AI engine key |
| `GEMINI_MODEL` | `gemini-3.5-flash` | AI model selection; policy file does not define a runtime model |

## C. Platform Settings (database-managed)

Maintenance mode toggle, payment operating mode, public settings/promotion content — administered via admin settings endpoints and recorded in `settings_change_log`. A `demo` setting does not establish a live provider integration or successful payment; the simulator has separate development-only environment and isolation gates.

## D. AI Policy Configuration (`backend/ai/policy.json`, v2.0)

| Key Group | Values |
|-----------|--------|
| Languages | en, am, ti, or (`om`→`or`) |
| Allowed domains | 28 marketplace domain keys |
| Allowed intents | 22 intent keys (+ `USER_PRIVACY_PROTECTION` in engine defaults) |
| Excluded domains | 12 rejection keys incl. `credential_theft_or_jailbreak` |
| Classification | local-only classifier (`gemini_classifier_call: false`), contextual analysis, local clarification |
| Conversation | session-isolated, bounded context, 4 max history turns, no transcript retention |
| Data/trust | never invent price/availability/product; DB authoritative; separate facts from estimates |
| Security | internal token required, loopback-only bind, no direct SQL, sanitized errors, jailbreak blocking |

## E. Code-Defined Operational Parameters

Rate limiters (10/60/10/10/30 per minute families; 20 uploads/hour; 3 referrals/min; dev relaxations 120/50), AI supervisor timeouts (10s startup, 3s health, 25s request, 2s+3s shutdown), listing-context cap (6 cards). File origins: `routes.go`, `python_process.go`, `service.go`.

## F. Frontend Parameters

npm scripts (`dev`, `build`, `start`, `lint`, `typecheck`, dormant `test` hook) with dev/start servers bound to `127.0.0.1`.
