# Operational Runbooks

**Source:** `backend/cmd/admin-recovery/main.go`, `backend/cmd/seed/main.go`, `backend/internal/config/config.go`, `backend/cmd/api/routes.go`, admin settings endpoints

## Runbook Index

Each procedure below uses only capabilities that exist in the current codebase.

### RB-01: Backend Will Not Start

1. Read the startup output — `config.Load()` prints a specific `[FATAL]` message for each missing/invalid value (JWT secret length, OTP base64 key, required URLs, DB credentials).
2. Fix the named environment variable; restart.
3. If startup hangs before serving, check AI engine logs: the supervisor aborts after a 10-second port-discovery budget if Python or `backend/ai/script.py`/`policy.json` cannot be located.

### RB-02: AI Chat Failing

1. `GET /api/ai/health` — a non-200 or network error indicates the engine is down (crash or failed boot).
2. There is no automatic restart: restart the whole Go process to respawn the engine.
3. Confirm `GEMINI_API_KEY`/`GEMINI_MODEL` are set in the process environment; missing keys surface as fallback replies or 5xx depending on instant-reply availability.

### RB-03: Locked-Out Admin Account

Use `backend/cmd/admin-recovery` to reset/recover the admin outside the web portal. Admin login portals themselves live at the console routes (real passkey login: `/security-console/login`; note `/admin/security-login` does not exist — it renders notFound).

### RB-04: Enable Maintenance Mode

Set the maintenance platform setting via the admin settings endpoints (`PUT /api/admin/settings` or the reason-required variant). `RequireNoMaintenance` then returns 503 for API traffic; webhook/callback paths stay exempted so payment verification continues.

### RB-05: Emergency User Ban

`PUT /api/admin/users/:id/ban` gated by `RequirePlatformOwner`. Follow with session revocation (`/api/auth/logout-all` is user-initiated; targeted admin session revoke exists for admin sessions). Record context in admin logs automatically.

### RB-06: Repopulate Taxonomy/Master Data

Run `backend/cmd/seed` to restore category hierarchy, ET location tree, platform settings, and bootstrap admin accounts from `internal/database/loccatdata/` seed files.

### RB-07: Verify Schema State

Query `schema_migrations`; the expected head equals the release's migration set (65 versions, 001–065). Unapplied versions are applied automatically on next boot by `migrate.go`.

### RB-08: Payment Flow Verification (Demo Mode)

Confirm payment operating mode in platform settings; exercise `POST /api/payments/demo/simulate` and webhook verification endpoints; Telebirr flows fail closed when credentials are absent — do not treat that as a code defect.

### RB-09: Settings Change with Accountability

Use `PUT /api/admin/settings/with-reason` and review history via `GET /api/admin/settings/log` when investigating configuration incidents.

### RB-10: Restore After Data Loss

Follow the DR outline in `09_BACKUP_AND_DISASTER_RECOVERY.md` (platform DB restore → env re-provision → boot → uploads restore → smoke checks).

## Known Incident-Prone Defects (Documented Elsewhere)

- Five admin pages lack page-level guards (trust-safety, verification, appeals, refunds, operations) — deep-link access relies on layout guards.
- `/admin/dashboard` shows placeholder data for non-analytics roles.
- Role mismatches (hr_director/finance_director/vip_account_director) between backend entitlement and frontend blocking are catalogued in Pillar 08 and Pillar 12 registers.
