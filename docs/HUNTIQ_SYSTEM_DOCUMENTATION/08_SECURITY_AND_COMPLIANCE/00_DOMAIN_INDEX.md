# DOC-08-000 | Security and Compliance — Domain Index

**Document ID:** DOC-08-000  
**Pillar:** 08 — Security and Compliance  
**Version:** 1.0  
**Status:** ACTIVE  
**Last Reviewed:** 2026-12-10

---

## Pillar Purpose

Documents every security control, compliance measure, and threat-mitigation mechanism in HUNTIQ. This pillar owns the authoritative security specification — other pillars cross-reference here rather than duplicating security controls.

---

## Domain Structure

### 01 Governance and Policies
`01_SECURITY_GOVERNANCE_AND_POLICIES.md` — Security governance, policy framework, ownership

### 02 Technology Inventory
`02_SECURITY_TECHNOLOGY_INVENTORY.md` — All security-relevant libraries, algorithms, and tools

### 03 Threat Model
`03_THREAT_MODEL_AND_RISK_REGISTER.md` — STRIDE threat analysis, risk register

### 04 Identity and Access Security (sub-directory)
| File | Subject |
|------|---------|
| `AUTHENTICATION_SECURITY.md` | JWT, OTP, passkey security analysis |
| `PASSWORD_AND_CREDENTIAL_SECURITY.md` | bcrypt, PIN policy, admin credentials |
| `OTP_AND_VERIFICATION_SECURITY.md` | OTP channel separation, rate limiting, blocking |
| `WEBAUTHN_AND_PASSKEY_SECURITY.md` | FIDO2 implementation details |
| `AUTHORIZATION_AND_RBAC.md` | Role matrix, portal access, permission system |
| `SESSION_AND_TOKEN_SECURITY.md` | Refresh token rotation, family reuse detection |
| `ACCOUNT_TAKEOVER_PREVENTION.md` | Phone bogus detection, rate limiting, lockouts |

### 05 Application and API Security (sub-directory)
| File | Subject |
|------|---------|
| `INPUT_VALIDATION_SECURITY.md` | Validation functions, sanitization |
| `INJECTION_PREVENTION.md` | SQL injection, pgx parameterized queries |
| `XSS_AND_CSRF_PROTECTION.md` | CSRF cookie + header mechanism |
| `API_ACCESS_SECURITY.md` | Rate limiting, authentication middleware |
| `CORS_AND_SECURITY_HEADERS.md` | CORS policy, security headers |
| `FILE_UPLOAD_SECURITY.md` | SSRF protection, mime detection |
| `DEPENDENCY_SECURITY.md` | Dependency versions and known risks |

### 06 Data and Cryptographic Security (sub-directory)
| File | Subject |
|------|---------|
| `DATA_CLASSIFICATION.md` | PII, financial, credential data handling |
| `ENCRYPTION_ARCHITECTURE.md` | Mixed OTP storage paths, bcrypt, JWT signing |
| `PASSWORD_HASHING.md` | bcrypt cost 12 implementation |
| `KEY_AND_SECRET_MANAGEMENT.md` | JWT_SECRET, OTP_ENCRYPT_KEY, Gemini API key |
| `DATABASE_ACCESS_SECURITY.md` | Parameterized queries, connection security |
| `BACKUP_SECURITY.md` | Backup not implemented — documented as gap |

### 07 Network and Infrastructure Security (sub-directory)
| File | Subject |
|------|---------|
| `NETWORK_SECURITY.md` | Loopback binding in dev mode |
| `FIREWALL_AND_ACCESS_CONTROL.md` | No production firewall documented |
| `TLS_AND_CERTIFICATES.md` | Dev HTTP, production TLS requirements |
| `CLOUDFLARE_AND_REVERSE_PROXY.md` | GeoIP header support (CF-IPCountry) |
| `SERVER_HARDENING.md` | Fiber security headers |
| `DEPLOYMENT_SECURITY.md` | Secret management, env vars |

### 08 Fraud and Abuse Prevention (sub-directory)
| File | Subject |
|------|---------|
| `FRAUD_CLASSIFICATION.md` | Fraud taxonomy |
| `ACCOUNT_AND_IDENTITY_FRAUD.md` | Bogus phone detection, duplicate prevention |
| `LISTING_AND_CONTENT_FRAUD.md` | Prohibited content, SSRF, wash trading |
| `PAYMENT_AND_TRANSACTION_FRAUD.md` | Payment reference review, provider fail-closed posture, development simulator controls |
| `BROKER_AND_COMMISSION_FRAUD.md` | Referral holding period, self-order prevention |
| `MULTI_ACCOUNT_AND_COLLUSION.md` | Single phone account policy |
| `BOT_AND_AUTOMATED_ABUSE.md` | Rate limiting, OTP limiting |
| `FRAUD_DETECTION_TECHNOLOGIES.md` | Current controls vs future proposals |
| `RISK_SCORING_AND_ANOMALY_DETECTION.md` | NOT_IMPLEMENTED — documented as future |
| `FRAUD_RESPONSE_AND_INVESTIGATION.md` | Trust & safety admin workflow |

### 09 Security Monitoring and Response (sub-directory)
| File | Subject |
|------|---------|
| `SECURITY_LOGGING.md` | 13 audit log systems |
| `THREAT_DETECTION_AND_ALERTING.md` | Current controls and gaps |
| `INCIDENT_RESPONSE.md` | Emergency recovery, session revocation |
| `SESSION_REVOCATION.md` | Admin session revocation endpoint |
| `DIGITAL_FORENSICS.md` | Audit trail completeness |

### 10 Compliance and Assurance (sub-directory)
| File | Subject |
|------|---------|
| `PRIVACY_AND_CONSENT.md` | Privacy policy, missing GDPR controls |
| `DATA_RETENTION_AND_DELETION.md` | No deletion endpoint — documented as gap |
| `AUDIT_AND_ACCOUNTABILITY.md` | Immutable audit logs |
| `VULNERABILITY_MANAGEMENT.md` | No formal vuln management — gap |
| `SECURITY_TESTING.md` | Selected current Go test coverage and remaining security-verification gaps |

---

## Cross-Pillar References

| Subject | Authoritative Owner | Reference |
|---------|---------------------|-----------|
| Fayda KYC contract | Pillar 02 / Pillar 06 | `02_USER_IDENTITY.../04_IDENTITY_VERIFICATION/FAYDA_INTEGRATION.md` |
| Payment fraud | Pillar 05 | `05_FINANCIAL.../PAYMENT_ARCHITECTURE.md` |
| Database access security | Pillar 09 | `09_DATA.../DATABASE_OVERVIEW.md` |
| API authentication | Pillar 10 | `10_APPLICATION.../04_API_ARCHITECTURE/API_AUTHENTICATION.md` |

---

## Key Findings from Reconnaissance

**Current implementation and verification status:** See [Security Audit and Remediation Status](SECURITY_AUDIT_AND_REMEDIATION_STATUS.md) for the evidence-based control matrix, session-policy rollout, outstanding risks, and test/production-verification gaps. The session-policy documents below were updated to reflect the 2026-12-17 code changes; do not treat them as production validation.

| Finding | Status | Impact |
|---------|--------|--------|
| bcrypt cost 12 for password hashing | ✅ | Strong |
| Path-specific OTP storage and verification | ⚠️ | Current normal SMS OTPs use hashes; legacy paths use AES-GCM; recovery and National ID have separate session storage |
| Family-based refresh token reuse detection | ✅ | Strong |
| Admin sessions server-validated on every request | ✅ | Strong |
| CSRF: cookie+header dual pattern | ✅ | Adequate |
| Ethiopia geoblock (optional, header-based) | ✅ | Present |
| 5 admin pages lack page-level auth guard | ❌ | Critical gap |
| No automated fraud/anomaly detection | ⚠️ | Gap |
| No WebSocket security concerns | N/A | No WS implemented |
| SSL/TLS: not enforced in dev | ⚠️ | Production requirement |
