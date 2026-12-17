# Environment Configuration

**Source:** `backend/internal/config/config.go`, `backend/.env`, `backend/cmd/api/routes.go`

## Configuration Sources by Precedence

1. **Environment variables / `.env`** — application config (the authoritative runtime source, validated fatally at startup).
2. **`platform_settings` table** — admin-managed runtime settings (maintenance mode, payment operating mode, public settings, promotion content) changeable through `/api/admin/settings` with change-log accountability.
3. **`policy.json`** — AI domain policy (allowed domains/intents, language list, conversation and response rules) loaded by the Python engine at subprocess start.
4. **Seed/master data files** — `internal/database/loccatdata/` supply categories, locations, and search configuration.
5. **Code constants** — rate limit ceilings, AI history bounds mirrored in policy, limiter windows.

## Which Knobs Live Where

| Knob | Source |
|------|--------|
| JWT secret, OTP key, DB credentials, Gemini key, Telebirr/NIDP credentials | Environment only |
| Maintenance mode toggle | `platform_settings` |
| Payment operating mode (`demo` vs live posture) | `platform_settings` key |
| AI allowed domains/intents/languages | `backend/ai/policy.json` |
| Rate limits | Code (`routes.go`), with dev-mode relaxation for auth/OTP via `APP_ENV` |
| Geo-block enablement | Environment (`ENABLE_ETHIOPIA_GEOBLOCK`) |
| Upload size cap | Environment (`MAX_UPLOAD_MB`) |
| Upload directory | Environment (`UPLOAD_DIR`) |
| DB pool sizing | Environment (`DB_MAX_CONNS`, `DB_MIN_CONNS`) |

## Startup Validation Contract

`config.Load()` fatally terminates the process when: `JWT_SECRET` missing or < 32 chars; `OTP_ENCRYPT_KEY` missing, < 32 chars, or invalid base64; `ALLOW_ORIGIN`, `FRONTEND_URL`, or `APP_BASE_URL` missing; DB user/name absent without `DATABASE_URL`. This makes misconfiguration loud at boot rather than latent at request time.

## Change Safety Rules

- Environment changes require a process restart; they are never hot-reloaded.
- `platform_settings` changes take effect without restart and are recorded in `settings_change_log`, with reason strings required when using `/api/admin/settings/with-reason`.
- `policy.json` changes require a Python subprocess restart (i.e., a Go restart, since no restart loop exists).
