# Device and Session Records

**Document ID:** 02/06/DEVICE_MANAGEMENT  
**Pillar:** 02 — User Identity and Access Management  
**Status:** PARTIALLY_IMPLEMENTED

## Marketplace accounts

Marketplace refresh-token rows record the issuing request's IP address and user agent. The marketplace API has logout and logout-all operations, but this audit found no customer-facing device registry, active-device list, trusted-device enrollment, new-device notification, or selective device-revocation endpoint.

The active marketplace session is account-wide: a new login replaces the current `user_auth_sessions` authority. This is not a multi-device session list.

## Administrator devices

Administrators have a separate authorized-workstation registry. The `/api/admin/devices` routes list registered devices, register a workstation, and revoke a device. Revocation terminates its associated active admin sessions. These routes are inside the admin route group, which requires an authenticated administrator with a passkey-bound session, admin scope, and geographic authorization.

The registry is backed by `admin_device_registrations`; admin sessions can carry a device ID. This workflow is for administrator workstations and does not create a marketplace-user device registry.

## Data and implementation references

- Marketplace request metadata: `user_refresh_tokens.user_agent` and `ip_address`
- Marketplace active authority: `user_auth_sessions`
- Administrator device records: `admin_device_registrations` and `admin_sessions.device_id`
- Routes: `backend/cmd/api/routes.go`
- Admin handlers and service: `backend/internal/handler/admin_auth_handler.go`, `backend/internal/service/admin_auth_service.go`
- Device schema: migration `044_admin_enterprise_infrastructure_and_governance.sql`

No user-facing marketplace device-management screen or alert behavior is documented as implemented because none was found in the inspected routes and services.
