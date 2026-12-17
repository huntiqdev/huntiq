# Refresh Token Rotation

**Document ID:** 02/06/REFRESH_TOKEN_ROTATION  
**Pillar:** 02 — User Identity and Access Management  
**Status:** IMPLEMENTED

## Purpose

Refresh token rotation is a security technique that limits the damage from a stolen refresh token. Each time a refresh token is used, it is immediately replaced with a new one. The old token is invalidated. This means a stolen token can only be used once — after which the legitimate user's next refresh will fail, signaling a potential theft.

## Rotation Process

```
Client                     Backend                    Database
  |                           |                           |
  |-- POST /auth/refresh ----> |                           |
  |   (refresh_token cookie)  |-- hash token              |
  |                           |-- lookup token hash ------>|
  |                           |<-- found, valid -----------|
  |                           |-- DELETE old token ------->|
  |                           |-- generate new tokens      |
  |                           |-- INSERT new refresh ----->|
  |                           |   (new hash, new expiry)   |
  |<-- 200 {new_access_token} |                           |
  |   (new refresh cookie)    |                           |
```

## Token Generation

New refresh tokens are generated using Go's `crypto/rand` package to produce a 32-byte random value, then base64-URL encoded. This provides sufficient entropy to make brute-force attacks infeasible.

The token value is hashed (using SHA-256 or bcrypt) before storage. The hash is what is stored in the database — the plaintext token is only sent to the client.

## Rotation on Every Use

The rotation happens on every refresh call, not periodically. This creates a continuous chain:
- Token T1 → issued at login
- Token T2 → issued when T1 is used for refresh (T1 deleted)
- Token T3 → issued when T2 is used for refresh (T2 deleted)
- ...

The chain continues until: 7-day TTL expires, or logout, or password change, or admin revocation.

## Detecting Token Reuse (Recommended Enhancement)

If a refresh token that has already been used (and therefore deleted) is presented again, it may indicate:
- The token was stolen and used by an attacker before the legitimate user
- A client bug causing the same token to be resent

**Current behavior:** The system returns `401 Unauthorized` if the token hash is not found.  
**Recommended future behavior:** Detect reuse by logging and looking up "tombstoned" (used) tokens. On reuse detection, revoke all tokens for the account and alert the user, forcing full re-authentication.

## Logout and Rotation

At explicit logout, the current refresh token is deleted without issuing a new one. No rotation occurs. The session chain ends.

## Security Properties

- A stolen refresh token can only be used once before it is rotated out
- An attacker cannot silently extend a session by using a stolen token — the legitimate user's next activity will fail and prompt re-login
- The token hash stored in the database cannot be reversed to the original token value
