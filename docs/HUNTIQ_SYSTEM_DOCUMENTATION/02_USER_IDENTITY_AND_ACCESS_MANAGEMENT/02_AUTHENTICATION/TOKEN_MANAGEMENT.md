# DOC-02-02-05 | Token Management
**Document ID:** DOC-02-02-05 | **Pillar:** 02 | **Status:** IMPLEMENTED | **Reviewed:** 2026-12-10  
**Source:** `backend/internal/service/session_service.go`

## Token Types

| Token | TTL | Storage | Purpose |
|-------|-----|---------|---------|
| Access JWT (marketplace) | 15 min | Cookie huntiq_session (HttpOnly) | API authorization |
| Access JWT (admin) | 12 hours | Cookie hm_admin_session (HttpOnly) | Admin API authorization |
| Refresh token | 7 days | Cookie huntiq_refresh (HttpOnly) + DB SHA-256 | Access token renewal |
| CSRF token | 7 days | Cookie huntiq_csrf (JS-readable) | CSRF protection |
| Admin session token | 4-12 hours | admin_sessions table (SHA-256) | Admin server-side session |
| Reauth token | 15 min | admin_reauth_tokens (SHA-256) | High-risk operation auth |

## Refresh Token Rotation
- Family UUID assigned at login
- Each rotation: old token marked revoked=`"rotated"`, new token created in same family
- Reuse of revoked token: entire family revoked (`"reuse_detected"`)
- 10-second grace window: concurrent browser tabs can both rotate

## Token Storage Security
- Raw tokens never stored — only SHA-256 hashes in DB
- Access tokens in HttpOnly cookies — no JavaScript access
- CSRF token in JS-readable cookie (required for X-CSRF-Token header pattern)
