# Administrative Access

**Document ID:** 02/03/ADMINISTRATIVE_ACCESS  
**Pillar:** 02 — User Identity and Access Management  
**Status:** IMPLEMENTED

## Overview

Admin access is entirely separate from marketplace user access. Admin accounts cannot be created by self-registration — they must be provisioned by a super admin. Admin sessions are server-validated, not purely stateless.

## Admin Account Structure

Each admin account contains:
- `admin_id` (UUID)
- `username` (not phone-based; dedicated admin username)
- `password_hash` (bcrypt)
- `sub_roles` (array of 32 possible sub-role codes)
- `portal_access` (which of the 6 portals they can access)
- `created_by` (admin ID of the creator)
- `is_super_admin` (boolean)
- `is_active` (boolean)
- `last_login`

## Admin Login

**Endpoint:** `POST /api/admin/auth/login`  
**Handler:** `backend/internal/handler/admin_auth_handler.go`

1. Admin submits username and password.
2. Backend looks up admin by username.
3. Backend verifies password against bcrypt hash.
4. Backend creates a server-side session record with: session_id, admin_id, IP address, expiry timestamp.
5. Backend issues an admin JWT with `role: "admin"`, `sub_roles: [...]`, `session_id: "..."`.
6. Admin JWT is returned in the response.

The session_id in the JWT allows the middleware to validate the server-side session on each request.

## Admin Middleware

The admin middleware (`backend/internal/middleware/`) performs these checks for every admin API call:

1. Validate admin JWT signature and expiry.
2. Extract `session_id` from JWT claims.
3. Look up the session record in the database.
4. If not found: session was revoked; return `401 Unauthorized`.
5. If found but `last_activity` is too old: session expired due to inactivity; return `401`.
6. Update `last_activity` timestamp.
7. Check sub-role against the endpoint's required sub-role.

## Admin Session Properties

| Property | Value |
|---|---|
| Session TTL | Configurable; default 8 hours from creation |
| Inactivity timeout | 2 hours without activity |
| Concurrent sessions | 1 per admin account |
| Session storage | Database table `admin_sessions` |
| Revocable | Yes — immediately via database delete |

## Admin Recovery

If a super admin account is locked or credentials are lost:

**Tool:** `backend/cmd/admin-recovery/main.go`

This CLI tool connects directly to the database and resets the super admin credentials. It must be run on the server and requires direct database access credentials. Its use is logged in the system.

## Admin Activity Logging

All admin actions that modify data are logged to an admin audit table with:
- `admin_id` (who performed the action)
- `action` (what was done)
- `resource_type` and `resource_id` (what it was done to)
- `reason` (required for destructive actions)
- `timestamp`
- `ip_address`

This log cannot be edited through the admin portal. It is queryable by governance sub-role admins.

## IP-Based Restrictions (Recommended Future)

Currently, the admin portal does not enforce IP allowlisting. It is recommended to restrict admin portal access to known office IP ranges or a VPN as a future security enhancement.
