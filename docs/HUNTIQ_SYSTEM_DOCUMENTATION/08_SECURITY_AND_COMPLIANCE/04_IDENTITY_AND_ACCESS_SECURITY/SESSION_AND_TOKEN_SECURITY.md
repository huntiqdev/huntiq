# DOC-08-04-06 | Session and Token Security

**Document ID:** DOC-08-04-06  
**Pillar:** 08 — Security and Compliance  
**Domain:** Identity and Access Security  
**Implementation Status:** IMPLEMENTED  
**Version:** 1.0  
**Last Reviewed:** 2026-12-10  
**Source:** `backend/internal/service/session_service.go`, `backend/internal/middleware/middleware.go`

---

## 1. Marketplace Session Model

**Design:** Stateless JWT with rotating refresh tokens. No server-side session for marketplace users.

### Tokens
| Token | Lifetime | Storage |
|-------|---------|---------|
| Access JWT | 15 minutes | Cookie `huntiq_session` (HttpOnly) + `hm_token` (backward compat) |
| Refresh token | 7 days | Cookie `huntiq_refresh` (HttpOnly) + SHA-256 hash in `user_refresh_tokens` |
| CSRF token | 7 days | Cookie `huntiq_csrf` (JS-readable) |

### Cookie Security Flags
All cookies: `Path=/`, `SameSite=Lax`  
In production: `Secure=true` (HTTPS only)  
In development: `Secure=false`

---

## 2. Refresh Token Family Architecture

Each login creates a new **family** (UUID). Every rotation creates a child in the same family.

```
Login → FamilyID=X → Token T1
Rotate T1 → revoke T1 (reason="rotated"), create T2 in family X
Rotate T2 → revoke T2 (reason="rotated"), create T3 in family X
Stolen T1 reused → T1 is revoked, reason!="rotated" or >10s → revoke all of family X
```

### Reuse Detection
```go
if token.IsRevoked {
    if reason == "rotated" && time.Since(revokedAt) < 10s {
        // CONCURRENT TAB: issue new access token, return same refresh token
    } else {
        // SECURITY VIOLATION: stolen token
        RevokeFamily(familyID, "reuse_detected")
        return ErrRefreshTokenReused
    }
}
```

**10-second grace window** handles legitimate concurrent requests from two browser tabs refreshing at exactly the same moment.

---

## 3. Admin Session Model

**Design:** Stateful server-side session in `admin_sessions` table. Every request validated against DB.

### Session Record
```go
type AdminSession struct {
    SessionTokenHash   string   // SHA-256 of raw token
    UserID             int
    Portal             string   // executive/security/platform/operations/moderation/support
    Role               string   // admin role at login time
    DeviceID           string
    IPAddress          string
    UserAgent          string
    LastActiveAt       time.Time
    IdleTimeoutSeconds int      // 900 (executive) / 1800 (others)
    AbsoluteExpiresAt  time.Time // 4h (executive) / 12h (others)
    RevokedAt          *time.Time
    RevocationReason   string
}
```

### Validation on Every Request
```go
// In RequireAuth middleware:
if claims.SessionID > 0 && m.adminSessionValidator != nil {
    session, user, sErr = m.adminSessionValidator(c.Context(), claims.SessionID, claims.UserID)
    // If session is revoked/expired: 401 immediately
}
// Admin role from LIVE DATABASE overrides stale JWT claim
c.Locals("adminRole", user.AdminRole)
```

This means: **Role changes take effect on the next request, not the next login.**

---

## 4. Session Revocation

| Event | Action |
|-------|-------|
| Logout | `RevokeSession(rawToken, "logout")` |
| Global logout | `RevokeAllUserSessions(userID, "logout_all")` |
| Password change | `RevokeAllUserSessions(userID, "password_changed")` |
| Account suspension | `RevokeAllUserSessions(userID, "account_suspended")` |
| Admin security event | `RevokeAllSessions(userID, reason)` |
| Token reuse detected | `RevokeFamily(familyID, "reuse_detected")` |

---

## 5. Single-Session Policy

**Marketplace users:** No single-session policy — multiple active sessions permitted by design.  
**Admin users:** De-facto single-session per portal login (new login does not revoke previous). Explicit revocation via admin security console.

**Future recommendation (P2):** Enforce maximum active sessions per admin user (e.g. 1 per portal).

---

## 6. No WebSocket Session Security

There is no WebSocket implementation in HUNTIQ. This section is therefore NOT_APPLICABLE.
