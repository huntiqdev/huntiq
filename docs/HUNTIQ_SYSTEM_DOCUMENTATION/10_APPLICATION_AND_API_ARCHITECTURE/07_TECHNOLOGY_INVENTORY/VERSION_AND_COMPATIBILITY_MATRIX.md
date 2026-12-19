# Version and Compatibility Matrix

**Pillar:** 10 — Application and API Architecture  
**Status:** PARTIALLY_DOCUMENTED — source-declared versions are listed; installed/deployed compatibility has not been tested here.  
**Sources:** `backend/go.mod`, `backend/go.sum`, `frontend/package.json`, `frontend/package-lock.json`, `backend/Dockerfile`, CI workflow, Compose configuration

## Source-Declared Versions

| Component | Checked-in version evidence | Compatibility evidence |
|---|---|---|
| Go | `go.mod` declares `go 1.26.0`; CI selects using the module file | Installed production toolchain was not inspected. |
| Fiber | `v2.52.16` | Declared dependency only. |
| pgx | `v5.12.0` | Uses PostgreSQL protocol; live server compatibility is unverified. |
| JWT/WebAuthn/crypto | `jwt/v5 v5.3.1`, WebAuthn `v0.18.2`, `x/crypto v0.58.0` | Manifest versions only; no compatibility/security scan result recorded. |
| Next.js/React | `^16.4.6`, `^19.3.1` | Manifest ranges; lockfile contains current resolution. CI uses Node 22; deployed Node version is unverified. |
| TypeScript/Tailwind | `^5.7.2`, `^3.4.19` | Manifest ranges; lockfile resolution is separate. |
| PostgreSQL | Compose baseline specifies `postgres:16-alpine` | Migration files request extensions and schema features; production server/version/extension state was not inspected. |
| Redis | Compose baseline specifies `7.2-alpine`; app cache uses go-redis v9 | Redis is optional for the cache. Rate limits are not Redis-backed. |
| Python AI | Python standard-library script | Python runtime and files are absent from the checked-in final backend image. |

## Runtime Configuration Boundaries

`GEMINI_MODEL` is configured by Go and passed to Python. The AI policy file has a policy version and behavioral declarations, not a runtime model field. The Python client tries its configured model and a bounded candidate list; actual provider support and successful requests are not established.

The upload handler is constructed with a 20 MB argument in `main.go`; `MAX_UPLOAD_MB` is parsed but is not passed to that constructor. Upload request-count limits are a separate per-user/per-IP limiter setting.

## Compatibility Status

No cross-version compatibility matrix, production image scan, database upgrade matrix, or provider sandbox result is recorded. Do not infer that frontend/backend contracts are additive-only or that Compose versions describe production. Verify exact release artifacts and target infrastructure before making support guarantees.
