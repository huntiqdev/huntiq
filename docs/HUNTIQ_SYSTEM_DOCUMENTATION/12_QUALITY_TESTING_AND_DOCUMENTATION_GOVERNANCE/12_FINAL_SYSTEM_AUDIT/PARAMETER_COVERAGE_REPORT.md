# Parameter Coverage Report

**Source:** parameter registers under `10_MASTER_REGISTERS/`

## Coverage Assessment

Coverage is assessed by checking that every parameter-bearing surface of the platform has a register owner, using the class-by-class table below.

| Parameter Surface | Register Owner | Coverage Status |
|-------------------|-----------------|-----------------|
| Process environment (`config.go`) | Configuration register §A/§B; master parameter register | ✅ All required and optional variables present with defaults/effects |
| Database-managed settings | Configuration register §C | ✅ Maintenance/payment-mode/public surfaces recorded |
| AI policy (`policy.json`) | Configuration register §D | ✅ Languages, domains/intents lists, conversation/data/security policy groups, version |
| Rate limits and dev relaxations | Master parameter register (limits section) | ✅ All 7 families incl. upload/referral user-keyed variants |
| Supervisor/engine budgets | Master parameter register (AI section) | ✅ Startup/health/request/shutdown timeouts and context caps |
| Database schema value domains | Database object register | ✅ ENUM memberships, constraint bounds documented |
| Storage paths/limits | Master parameter register (storage section) | ✅ Upload dir and size cap |
| Payments/enterprise credentials and modes | Configuration register; master parameter register | ✅ Telebirr set, derived URLs, demo mode key, ULTRA CNAME |
| Frontend build/runtime parameters | Configuration register §F | ✅ Script set, loopback binding |
| Test-time configuration posture | Configuration register (NewTestConfig behavior documented) | ✅ Ephemeral secrets, reduced pool, dev posture |

## Uncovered Parameter Candidates (None Found, With Method Statement)

The audit enumerated parameter origins as: env reads in `config.go`, policy JSON keys, limiter constructor literals in `routes.go`, timeout/budget constants in `python_process.go`/`service.go`, schema ENUM/CHECK definitions in migrations, and npm script definitions in `package.json`. Each origin class maps to a register section above; no origin class was left without an owner.

## Known Drift Entry

Exactly one parameter carries a documented dual-value drift (`GEMINI_MODEL` default: `gemini-3.5-flash` in `config.go` vs `gemini-1.5-flash` in `policy.json`). It is covered in all relevant registers with the drift note rather than silently normalized — the approved handling for contradiction C-01.
