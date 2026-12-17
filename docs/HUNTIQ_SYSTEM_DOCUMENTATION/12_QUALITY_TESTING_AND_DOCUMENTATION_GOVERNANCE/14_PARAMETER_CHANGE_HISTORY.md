# Parameter Change History

**Source:** master parameter and configuration registers; parameter rules in `09_PARAMETER_DOCUMENTATION_RULES.md`

## History Ledger

Because parameter values are documented as they exist on the audited branch, this ledger records the parameter-relevant changes from the recorded development history plus the documentation-time baseline. New entries must reference the introducing change.

### Documentation-Time Baseline (Snapshot)

| Parameter Surface | Baseline Recorded |
|-------------------|-------------------|
| Required env set | `JWT_SECRET`, `OTP_ENCRYPT_KEY`, `ALLOW_ORIGIN`, `FRONTEND_URL`, `APP_BASE_URL`, DB credentials (or `DATABASE_URL`) |
| Optional env defaults | DB pool 25/5; app port 8080; upload `./uploads`/20 MB; Redis unset; Telebirr unset (fail-closed); NIDP disabled/15s; ULTRA CNAME `domains.huntiq.et`; Gemini key unset/model default recorded with drift |
| AI policy | version 2.0; languages en/am/ti/or; 28 allowed domains; 22 allowed intents; 4-turn history; 6-card listing context |
| Rate limits | public 10/min; search 60/min; auth 10/min (120 dev); OTP 10/min (50 dev); AI 30/min; upload 20/hour; referral 3/min |
| Supervisor budgets | 10s startup; 3s health; 25s request; 2s+3s shutdown |
| Payment mode | platform settings key records `demo` operating posture |
| Schema value domains | 10 core ENUMs; price/tax CHECK bounds; 65-migration manifest head |

### Historical Parameter-Relevant Changes (From Recorded Sprint History)

| # | Change | Parameter Effect |
|---|--------|------------------|
| P-01 | Master cleanup sprint (commit `2d42926`) | Migration manifest reduced from 79 to 65 versions; all versions recorded applied; test-script hooks became dormant (frontend `test` npm script retained but its files deleted) |
| P-02 | Rate/limiter posture after cleanup | Limiter families unchanged in code; dev relaxations retained for auth/OTP only — documented as parameters for the first time in this set |
| P-003 (doc drift) | Gemini model documentation | Register recorded dual defaults (`config.go` `gemini-3.5-flash` vs policy `gemini-1.5-flash`) as contradiction C-01 rather than altering code — per the documentation-only scope |
| P-04 | Localization fixes (`dc3e51b`, `d1dd0e5`) | Locale JSON key sets across en/am/ti/or gained parity (nav→ui corrections, short-label keys); treated as content parameters of the localization surface |
| P-05 | Upload limiter introduced posture documented | 20 images/hour/user recorded as a code-defined parameter with its route origin |

### Entry Rules Going Forward

1. Any env var addition/removal/default change appends an entry naming the variable, old value, new value, and introducing commit.
2. Any policy.json key change appends an entry with the policy version bump.
3. Any limiter/timeout/cap constant change appends an entry citing the defining file.
4. Any schema ENUM/CHECK change appends an entry citing the migration file.

| P-06 | Documentation-time capture of the OTP gateway parameter surface | The `otp_gateway` platform setting (email/log gateway selection) and the `EmailSender`/`WithEmailSender` injection point in `internal/service/auth_service.go` were recorded as parameters during post-completion audit; no code or default value changed — this entry closes the prior omission where email delivery posture was mis-stated as fully absent |
