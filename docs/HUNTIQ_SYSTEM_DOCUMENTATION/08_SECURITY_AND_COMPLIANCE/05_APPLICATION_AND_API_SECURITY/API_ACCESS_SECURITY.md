# API Access Security

**Source:** `backend/cmd/api/routes.go`, `backend/internal/middleware/`

## Authentication Middleware

**`OptionalAuth`** — Decodes the JWT if present; sets `userID` and role in Fiber locals. Does not reject unauthenticated requests. Applied globally to the `/api` group.

**`RequireAuth`** — Calls `OptionalAuth` then rejects with HTTP 401 if no valid token is present. Applied to all seller, buyer, and admin routes.

**`RequireRole(role)`** — Requires the authenticated user to have a specific role. Used as:
```go
middleware.RequireRole("seller")
middleware.RequireRole("buyer")
middleware.RequireRole("admin")
```

**`RequirePermission(perm)`** — Admin-specific. Requires the admin to have a specific permission string in their permission set. Used for granular admin access control.

**`RequireAnyPermission(perms...)`** — Passes if the admin has any one of the listed permissions.

**`RequirePlatformOwner`** — Highest privilege check. Used for `PUT /api/admin/users/:id/ban`.

**`RequirePlatformAdmin`** — High privilege. Used for `POST /api/admin/system/health/repair`.

## Route Security Summary

| Route Group | Auth Requirement |
|-------------|----------------|
| `GET /api/products` | Public (OptionalAuth) |
| `POST /api/auth/login` | Public + rate limit |
| `GET /api/seller/*` | RequireAuth + RequireRole("seller") |
| `GET /api/buyer/*` | RequireAuth + RequireRole("buyer") |
| `GET /api/admin/*` | RequireAuth + RequireRole("admin") |
| `GET /api/admin/analytics/*` | + RequirePermission("analytics") |
| `PUT /api/admin/users/:id/ban` | + RequirePlatformOwner |
| `POST /api/ultra/*` | RequireAuth (no role gate) |
| `POST /api/ai/chat` | OptionalAuth (anonymous allowed) |

## Rate Limiting as Access Control

Rate limiting provides a secondary access control layer:

| Endpoint Class | Limit | Window |
|----------------|-------|--------|
| Auth endpoints | 10/min | Per IP |
| OTP endpoints | 10/min | Per IP |
| AI endpoints | 30/min | Per IP |
| Search endpoints | 60/min | Per IP |
| Upload endpoints | 20 | Per hour per user |
| Referral acceptance | 3/min | Per user/IP |

## Maintenance Mode

```go
api.Use(d.MW.RequireNoMaintenance)
```

Applied globally to the `/api` group. When maintenance mode is active (controlled by a platform setting), all API requests are rejected with an appropriate error response, except for paths exempt from maintenance blocking.

## Dev-Only Endpoints

Three endpoints are only registered when `Config.DevMode == true`:

```go
if d.Config != nil && d.Config.DevMode {
    api.Get("/dev/otp", d.AuthHandler.DevPeekOTP)
    api.Get("/dev/otp/unblock", d.AuthHandler.DevUnblockPhone)
    api.Get("/dev/otp/decrypt", d.AuthHandler.DevDecryptOTP)
}
```

These endpoints expose OTP inspection and decryption capabilities. They must never be enabled in production.
