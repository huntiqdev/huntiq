# Parameter Change History

**Pillar:** 12 — Quality, Testing and Documentation Governance  
**Status:** PARTIALLY_DOCUMENTED — source-audit corrections are recorded below; this is not a commit-complete history.  
**Review date:** 2026-12-19

## Current Audit Corrections

| Finding | Source evidence | Documentation consequence |
|---|---|---|
| `MAX_UPLOAD_MB` is parsed but the API constructs the upload handler with a 20 MB argument. | `backend/internal/config/config.go`, `backend/cmd/api/main.go` | Describe the runtime argument and record the environment value as currently unwired. |
| Redis is used for cache when reachable and falls back to in-memory cache; route limiters are constructed separately. | `backend/internal/cache/cache.go`, `backend/cmd/api/routes.go` | Do not describe rate limits as Redis-distributed. |
| Gemini model selection is passed from Go configuration to the Python process; `policy.json` has no model field. | `backend/internal/config/config.go`, `backend/internal/ai/python_process.go`, `backend/ai/policy.json` | Remove the earlier claimed config/policy model drift. |
| The Python child inherits the Go process environment. | `backend/internal/ai/python_process.go` | Do not claim child-process environment isolation. |
| Checked-in migrations extend through 078. | `backend/internal/database/migrations/` | Replace historical 065/79→65 references with the current file-chain evidence; production state remains unverified. |
| OTP/audit cleanup starts after 10 minutes and repeats daily; unverified-user cleanup starts after 5 minutes and repeats every 6 hours. | `backend/internal/worker/otp_cleanup_job.go`, `cleanup_job.go` | Correct scheduler descriptions and distinguish their cleanup targets. |

No introducing commit is asserted in this audit table. For future code changes, record a commit hash only after verifying it in repository history, and state both the previous and new value plus the consuming code path.
