# Parameter Count Report

**Source:** registers in `10_MASTER_REGISTERS/`; parameter documentation rules in `09_PARAMETER_DOCUMENTATION_RULES.md`

## Count Summary

| Parameter Class | Count Recorded |
|-----------------|-----------------|
| Required environment variables (fatal when missing/invalid) | 6 register entries (JWT secret, OTP key, allow origin, frontend URL, app base URL, DB credentials) |
| Optional environment variables with defaults | 21 entries (DB host/port/password/sslmode/max/min conns, app port/env, geo-block, upload dir/size, Redis addr/password/db, Telebirr set (6), NIDP set (6), ULTRA CNAME, Gemini key/model) |
| Platform settings (database-managed runtime keys) | maintenance mode, payment operating mode, public settings/promotion surfaces |
| AI policy parameter groups | languages, allowed domains (28), allowed intents (22), excluded domains (12), classification policy keys, conversation policy keys, product-data/trend/recommendation/response/security policy keys, policy version |
| Rate-limit parameters | 7 limiter families (public, search, auth, OTP, AI, upload, referral) incl. two dev-mode relaxations |
| AI supervisor/runtime parameters | startup budget, health budget, request timeout, shutdown windows, listing-context cap, history-turn bound |
| Schema value domains (documented as parameters) | 10 core ENUM types plus tier/membership types; CHECK bounds on prices/tax rates |
| Storage parameters | upload directory and per-file cap |
| Frontend parameters | npm script set incl. dormant test hook; loopback host binding |

## Count Integrity Notes

- Totals count register entries (documented parameters), not every policy JSON leaf key; policy groups are documented as groups with their member values enumerated in the configuration register.
- Dev-mode variants are counted within their limiter entries, not as separate parameters, per rule 9's prohibition on hidden variants.
- The Gemini model entry intentionally appears once per register with the drift note attached (contradiction C-01), avoiding double counting.

## Completeness Check

Cross-checking the configuration register against the master parameter register found a one-to-one correspondence: every environment variable defined in `config.go` appears in both registers; every code-defined operational constant cited in Pillar 07/10/11 documents appears in the master parameter register with its source anchor.
