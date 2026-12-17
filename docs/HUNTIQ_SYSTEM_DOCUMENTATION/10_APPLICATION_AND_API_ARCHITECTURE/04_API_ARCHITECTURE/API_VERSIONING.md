# API Versioning

**Source:** `backend/cmd/api/routes.go`

## Current Strategy: Unversioned Single Surface

The API is served exclusively under `/api` with no version segment. There is no `/api/v1`, no version header, and no consumer-provided version negotiation. Breaking changes are avoided by keeping the single surface backward compatible.

## Version-Carrying Signals

| Signal | Location | Notes |
|---------|----------|-------|
| Route path | unversioned `/api/...` | Single current version |
| AI engine policy version | `backend/ai/policy.json → policy_version: "2.0"` | Logged by the Python engine at startup |
| Database schema version | `schema_migrations` table (001–065) | Internal, not API-visible |
| Frontend/backend coupling | Same repo, deployed together | Monorepo lockstep releases |

## Compatibility Practices in Lieu of Versioning

- **Dual-path aliases** preserve older URL shapes alongside newer ones rather than removing routes. Examples from `routes.go`: `/api/admin/passkeys/login/begin` remains registered next to `/api/admin/auth/passkey/login/begin`; the same aliasing exists for passkey register/finish, list, revoke, and admin logout/session endpoints.
- **Response shapes are additive**: new fields are added to responses (e.g., AI `browse_url`, `browse_label`, `suggested_queries`) without renaming or removing existing fields, so older frontend builds continue to function.
- **Legacy portal routes** (`/api/seller/login`, `/api/buyer/login`) are retained alongside the unified `/api/auth/login` flow.

## Migration Path If Versioning Becomes Necessary

1. Introduce `/api/v1` mirroring the current unversioned surface.
2. Keep `/api/*` as an alias during a transition window (same dual-path pattern already used for admin passkey routes).
3. Gate new behavior behind the versioned prefix while freezing the alias surface.

No such migration is currently required because the frontend is the only first-party consumer and ships with the backend from the same repository.
