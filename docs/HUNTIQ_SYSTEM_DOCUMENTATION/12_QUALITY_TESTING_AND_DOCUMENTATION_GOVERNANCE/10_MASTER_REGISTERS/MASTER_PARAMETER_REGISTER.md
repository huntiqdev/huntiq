# Master Parameter Register

**Source:** configuration register sources plus code-defined limits; maintained under the rules in `09_PARAMETER_DOCUMENTATION_RULES.md`

## Register

### Authentication and Security Parameters

| Parameter | Default/Value | Source | Effect |
|-----------|--------------|--------|--------|
| `JWT_SECRET` | required, ≥32 chars | `config.go` | Token signing; fatal boot check |
| `OTP_ENCRYPT_KEY` | required, base64 decoding to ≥32 bytes | `config.go`, `otp_crypto.go` | Legacy OTP AES-GCM and OTP/identity HMAC operations; current normal SMS challenges are hash-backed |
| Normal SMS OTP expiry | 10 minutes in the main authentication service; bounded by repository policy | `auth_service.go`, `otp_dual_repo.go` | Purpose-bound, single-use verification |
| Normal SMS OTP attempts | 5 attempts; 30-minute lock after limit | `otp_dual_repo.go` | Per-challenge verification control |
| Access token lifetime | fixed in auth service | auth service | Session duration until refresh |
| History bounds (AI) | 4 turns | policy.json | Prompt context cap |

### Network and Runtime Parameters

| Parameter | Default | Source | Effect |
|-----------|---------|--------|--------|
| `APP_PORT` | 8080 | config.go | API listen port |
| `APP_ENV` | unset | `config.go` | Development posture and limiter relaxation; does not alone register the OTP console |
| `DEV_OTP_CONSOLE_ENABLED` | false | `config.go`, `routes.go` | Requires development mode; service also requires test-account allowlist and isolated DB |
| `PAYMENT_SIMULATOR_ENABLED` | false | `config.go`, `routes.go` | Development simulator route gate; service also enforces test isolation |
| `ENABLE_ETHIOPIA_GEOBLOCK` | false | config.go | Ethiopia-only access gate |
| `ALLOW_ORIGIN` | required | config.go | CORS/CSRF authority (+dev loopback allowance) |
| Frontend host binding | `127.0.0.1` | package.json scripts | Dev/prod server exposure |
| NIDP timeout | 15s | config.go | Identity call budget |

### Database Parameters

| Parameter | Default | Source | Effect |
|-----------|---------|--------|--------|
| `DB_MAX_CONNS`/`DB_MIN_CONNS` | 25/5 | config.go | Pool sizing |
| `DB_SSLMODE` | disable | config.go | TLS posture (raise in production) |
| Migration head | Highest checked-in file is 078 | migrations dir | Repository source only; verify deployment ledger separately |

### AI Engine Parameters

| Parameter | Default | Source | Effect |
|-----------|---------|--------|--------|
| `GEMINI_API_KEY` | empty | config.go/env | Engine capability; empty degrades to fallbacks |
| `GEMINI_MODEL` | `gemini-3.5-flash` | config.go, passed to Python; policy file does not specify a model | Model selection; candidate attempts are bounded in Python code |
| Supervisor startup budget | 10s | python_process.go | Engine boot timeout |
| Health probe budget | 3s | python_process.go | Initial/health checks |
| Engine request timeout | 25s | python_process.go | classify/chat/translate HTTP client |
| Shutdown windows | 2s graceful + 3s wait | python_process.go | Stop sequence |
| Listing context cap | 6 cards | service.go/tools.go | Prompt size/per-result bound |
| Policy version | 2.0 | policy.json | Governance artifact version |
| Supported AI languages | en, am, ti, or | policy.json | Reply/banks scope |

### Rate Limits (per key/IP unless noted)

| Parameter | Value | Source |
|-----------|-------|--------|
| Public limiter | 10/min | routes.go |
| Search limiter | 60/min | routes.go |
| Auth limiter | 10/min (120 dev) | routes.go |
| OTP limiter | 10/min (50 dev) | routes.go |
| AI limiter | 30/min | routes.go |
| Contact privacy limiter | 10/min per authenticated user or IP | routes.go |
| Upload limiter | 20/hour/user | routes.go |
| Referral limiter | 3/min/user | routes.go |

### Storage Parameters

| Parameter | Default | Source | Effect |
|-----------|---------|--------|--------|
| `UPLOAD_DIR` | `./uploads` | config.go | Upload filesystem root |
| `MAX_UPLOAD_MB` | 20 | config.go | Parsed but not wired to `UploadHandler`; route handler uses a hard-coded 20 MB argument |

### Payments and Enterprise Parameters

Telebirr credential set (empty defaults; fail-closed), derived notify/return URLs, payment operating mode (`demo`, platform settings), `ULTRA_BASE_CNAME` (`domains.huntiq.et`).

## Maintenance Rule

Every addition, removal, or default change appends a dated entry to `14_PARAMETER_CHANGE_HISTORY.md`.
