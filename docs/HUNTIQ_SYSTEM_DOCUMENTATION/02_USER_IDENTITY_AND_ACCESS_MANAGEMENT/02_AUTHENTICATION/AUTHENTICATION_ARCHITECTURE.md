# DOC-02-02-01 | Authentication Architecture
**Document ID:** DOC-02-02-01 | **Pillar:** 02 | **Status:** IMPLEMENTED | **Reviewed:** 2026-12-10

## Two Authentication Systems

### Marketplace Users (Stateless JWT)
Access: 15-min JWT + 7-day refresh rotation  
Session: No server-side session — stateless by design  
MFA: Phone OTP acts as 2FA (OTP verification = phone ownership proof)

### Admin Users (Stateful Server Session)
Access: 12-min JWT bound to `admin_sessions` row  
Session: Server-validated on every request  
MFA: Email OTP (production) or WebAuthn passkey (after enrollment)  
Dev bypass: Direct access without OTP for local development

## Middleware Validation Order
```
1. Extract Bearer header OR cookie (huntiq_session, hm_token, hm_admin_session)
2. 64-hex-char token → server session validator
3. JWT token → ParseJWT() → claims
4. Admin JWT → adminSessionValidator(sessionID, userID) → live DB check
5. Admin role from DB (not JWT) → c.Locals("adminRole")
6. isActiveChecker(userID) → 10s in-memory cache
```

## Security Properties
- Admin role changes take effect on next request (not next login)
- Revoked admin sessions rejected immediately
- Marketplace tokens expire naturally (15 min)
- Refresh tokens: family-based reuse detection (stolen token detection)
