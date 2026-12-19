# WebAuthn and Passkey Security

**Pillar:** 08 — Security and Compliance  
**Status:** IMPLEMENTED in source for administrator authentication; live deployment and browser verification are unverified.  
**Sources:** `backend/internal/security/webauthn.go`, `backend/internal/service/admin_auth_service.go`, `backend/internal/handler/admin_auth_handler.go`, `backend/cmd/api/routes.go`, migration `008_admin_passkeys.sql`

## Scope and verification

The WebAuthn manager is used for admin passkeys. It configures an RP ID and allowed origins from application configuration, requires user verification, and prefers no attestation. The application verifies registration and assertion challenges through the WebAuthn library. A non-increasing positive authenticator sign counter is flagged as a potential clone/replay and the login is rejected.

Admin passkey login creates a server-side admin session, returns a session-bound JWT, and sets an `HttpOnly`, `SameSite=Lax` session cookie. Session max age is selected by the handler according to admin role/portal. This documentation does not establish the browser authenticator type, hardware binding, synchronized-passkey behavior, or deployed RP configuration.

## Routes and bootstrap

Legacy and newer route aliases are registered for begin/finish login, registration, listing, and revocation. Login routes are public entry points protected by challenge/assertion verification and throttling. Registration and management routes require authenticated admin access. A restricted bootstrap session is permitted to enroll the first passkey; subsequent privileged requests require a passkey-authenticated admin session.

`/api/admin/devices` is a separate authorized workstation registry. It is not the WebAuthn credential list. Revoking a registered workstation also terminates its associated admin sessions.

## Storage

Migration `008_admin_passkeys.sql` extends `admin_passkeys` with credential ID, public key, sign count, clone warning, authenticator metadata, timestamps, and revocation fields. The exact deployed schema and behavior have not been checked against a live database.
