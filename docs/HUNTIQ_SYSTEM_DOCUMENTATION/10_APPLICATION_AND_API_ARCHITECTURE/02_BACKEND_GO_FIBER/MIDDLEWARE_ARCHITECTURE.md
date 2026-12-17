# Middleware Architecture

**Source:** `backend/cmd/api/routes.go`, `backend/internal/middleware/`

## Middleware Stack

The global middleware stack applied to all `/api` routes in registration order:

```mermaid
flowchart TD
  IN["Incoming /api request"]
  A1["1 OptionalAuth — decode JWT if present"]
  A2["2 RequireNoMaintenance — 503 when maintenance on<br/>(webhook/callback paths exempt)"]
  A3["3 EthiopiaGeoAccess — 403 non-ET IPs when enabled<br/>(webhook/callback paths exempt)"]
  A4["4 CSRFProtect — double-submit cookie/header<br/>(webhooks + AI endpoints exempt)"]
  RL["Route-level limiters (auth 10 · OTP 10 · search 60 · AI 30 /min; upload 20/h; referral 3/min)"]
  RG["Route gates (RequireRole · RequirePermission · RequireSellerTier · platform-owner/admin)"]
  H["Handler"]
  IN --> A1 --> A2 --> A3 --> A4 --> RL --> RG --> H
```

```go
api := app.Group("/api")
api.Use(d.MW.OptionalAuth)              // 1. JWT decode (non-blocking)
api.Use(d.MW.RequireNoMaintenance)      // 2. Maintenance mode gate
api.Use(middleware.EthiopiaGeoAccess)   // 3. Geographic access control
api.Use(middleware.CSRFProtect)         // 4. CSRF token validation
```

Each request traverses these four middleware before reaching the route handler.

## Middleware Details

### 1. OptionalAuth

Attempts to decode the `Authorization: Bearer <token>` JWT. If valid, sets `userID`, `role`, and `permissions` in Fiber context locals. If absent or invalid, the request continues without authentication context.

Applied to: all `/api` routes as global middleware.

### 2. RequireNoMaintenance

Checks if the platform is in maintenance mode (via `platform_settings` table). If in maintenance, returns HTTP 503 with a maintenance message.

Exempt paths: payment webhook and identity callback paths that must remain available during maintenance.

### 3. EthiopiaGeoAccess

When `ENABLE_ETHIOPIA_GEOBLOCK=true`, validates that the client IP is an Ethiopian IP address. Non-Ethiopian IPs receive HTTP 403.

```go
ExemptPaths: []string{
    "/api/telebirr/webhook",
    "/api/chapa/webhook",
    "/api/cbe/webhook",
    "/api/payments/webhook",
    "/api/identity/callback",
}
```

Disabled by default (`ENABLE_ETHIOPIA_GEOBLOCK=false`).

### 4. CSRFProtect

Double-submit cookie CSRF protection:
- Cookie: `huntiq_csrf` (SameSite=Strict, Secure when not DevMode)
- Header: `X-CSRF-Token`

Exempt paths include webhooks (can't add CSRF headers) and AI endpoints (anonymous browser requests).

## Route-Level Middleware

Additional middleware applied at route registration:

| Middleware | Usage |
|-----------|-------|
| `publicLimiter` (10/min/IP) | Contact form, public mutations |
| `searchLimiter` (60/min/IP) | Product search endpoints |
| `authLimiter` (10/min/IP) | Login, register, password reset |
| `otpLimiter` (10/min/IP) | OTP send/verify |
| `aiLimiter` (30/min/IP) | AI chat and translate |
| `uploadLimiter` (20/hr/user) | Image upload |
| `referralLimiter` (3/min/user) | Referral acceptance |
| `d.MW.RequireAuth` | Protected routes |
| `middleware.RequireRole(r)` | Role-specific routes |
| `d.MW.RequirePermission(p)` | Admin permission gates |
| `d.MW.RequireSellerTier(t)` | Tier-gated seller routes |
| `middleware.RequirePlatformOwner` | Platform owner actions |
| `middleware.RequirePlatformAdmin` | Platform admin actions |

## Middleware Order Matters

The global middleware runs in registration order. OptionalAuth runs first so that subsequent middleware can access the authenticated user context. RequireAuth (at route level) runs after OptionalAuth — it uses the context already set by OptionalAuth.

CSRF runs after geo-block because geo-blocked requests should never reach CSRF validation.
