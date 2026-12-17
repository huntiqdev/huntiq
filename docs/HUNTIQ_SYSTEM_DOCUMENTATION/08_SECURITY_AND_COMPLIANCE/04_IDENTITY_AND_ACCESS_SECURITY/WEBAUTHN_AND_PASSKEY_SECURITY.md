# WebAuthn and Passkey Security

**Source:** `backend/go.mod` (go-webauthn/webauthn v0.18.2), `backend/cmd/api/routes.go`, `backend/internal/database/migrations/007_admin_passkeys.sql`

## Overview

WebAuthn (Web Authentication) is used exclusively for the **admin portal** authentication. It is not used for seller, buyer, or public user accounts. Passkeys are hardware-bound credentials stored on admin users' devices (security keys, biometric authenticators, platform authenticators).

## Library

```
github.com/go-webauthn/webauthn v0.18.2
```

The `go-webauthn` library implements the W3C WebAuthn Level 2 specification.

## Admin Authentication Flow

### Registration

1. `POST /api/admin/auth/passkey/register/begin` — requires `RequireAuth` + `RequireRole("admin")`
   - Server generates a registration challenge
   - Returns `CredentialCreationOptions` to the frontend
2. `POST /api/admin/auth/passkey/register/verify` — completes registration
   - Frontend sends the signed attestation
   - Server verifies and stores the passkey in `admin_passkeys` table

### Login

1. `POST /api/admin/passkeys/login/begin` — public endpoint
   - Server generates an authentication challenge
   - Returns `CredentialRequestOptions`
2. `POST /api/admin/passkeys/login/finish` — completes login
   - Frontend sends the signed assertion
   - Server verifies signature against stored credential public key
   - On success, issues admin session JWT

### Passkey Management

| Endpoint | Purpose |
|---------|---------|
| `GET /api/admin/passkeys` | List registered passkeys |
| `DELETE /api/admin/passkeys/:id` | Revoke a passkey |
| `POST /api/admin/reauth/begin` | Begin passkey re-authentication |
| `POST /api/admin/reauth/finish` | Complete passkey re-authentication |

### Dual-Path Routes

Each WebAuthn endpoint has two URL paths (legacy + new naming):

| Legacy | New |
|--------|-----|
| `/admin/passkeys/login/begin` | `/admin/auth/passkey/login/begin` |
| `/admin/passkeys/login/finish` | `/admin/auth/passkey/login/verify` |
| `/admin/passkeys/register/begin` | `/admin/auth/passkey/register/begin` |
| `/admin/passkeys/register/finish` | `/admin/auth/passkey/register/verify` |
| `/admin/passkeys` | `/admin/auth/passkey/list` |
| `/admin/passkeys/:id` | `/admin/auth/passkey/:id` |

Both paths are registered in `routes.go` for backward compatibility.

## Device Management

Admin users can register multiple passkeys (one per device). The device management endpoints allow listing and revoking registered devices:

| Endpoint | Purpose |
|---------|---------|
| `GET /api/admin/devices` | List registered admin devices |
| `POST /api/admin/devices/register` | Register a new device |
| `DELETE /api/admin/devices/:id` | Revoke a device |

## Database Schema

**Migration:** `007_admin_passkeys.sql`

The `admin_passkeys` table stores:
- Credential ID (unique identifier for the authenticator)
- Public key (CBOR-encoded COSE public key)
- Sign count (replay attack prevention)
- Admin user association
- Registration timestamp
- Device description

The `fxamacker/cbor/v2` library (v2.9.4) handles CBOR encoding/decoding for WebAuthn credential data.

## Security Properties

| Property | Description |
|---------|------------|
| Phishing resistance | Passkeys are bound to the RP ID (domain); cannot be used on phishing sites |
| Replay prevention | Sign counter increments; server rejects stale assertions |
| Hardware binding | Passkey private key never leaves the authenticator |
| Multi-factor | Passkey inherently provides possession + (biometric or PIN) |
