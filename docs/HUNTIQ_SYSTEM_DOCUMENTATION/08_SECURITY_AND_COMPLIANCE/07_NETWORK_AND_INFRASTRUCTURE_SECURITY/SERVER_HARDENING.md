# Server Hardening

**Source:** `backend/internal/config/config.go`, `backend/Dockerfile`

## Application Hardening

### Mandatory Environment Validation

The Go application performs strict environment validation at startup and fatally exits if requirements are not met. This prevents running with insecure defaults:

| Check | Failure action |
|-------|---------------|
| `JWT_SECRET` missing or < 32 chars | `log.Fatal` → exit |
| `OTP_ENCRYPT_KEY` missing, < 32 chars, or invalid base64 | `log.Fatal` → exit |
| `ALLOW_ORIGIN` missing | `log.Fatal` → exit |
| `FRONTEND_URL` missing | `log.Fatal` → exit |
| `APP_BASE_URL` missing | `log.Fatal` → exit |
| `DB_USER` and `DATABASE_URL` both missing | `log.Fatal` → exit |

### Development Mode Isolation

The former public `/api/dev/otp*` routes are removed. The replacement development OTP console is registered only when `APP_ENV=development` and `DEV_OTP_CONSOLE_ENABLED=true`, under authenticated admin routes and behind a dedicated permission. Its service requires allowlisted test accounts and an isolated development database. `APP_ENV=development` alone does not expose the console.

### Python Subprocess Hardening

The Python AI subprocess is hardened by:
- Binding only to `127.0.0.1` (loopback)
- Requiring a session-scoped random auth token on every request
- Not having access to database credentials
- Not having access to any environment secrets except `GEMINI_API_KEY` and `GEMINI_MODEL`

## Infrastructure Hardening Recommendations

The following server hardening measures are recommended but not implemented in the current codebase:

### OS-Level

| Measure | Purpose |
|---------|---------|
| Non-root user for Go process | Limit blast radius if exploited |
| `seccomp` profile for Docker container | Restrict system calls |
| Read-only filesystem for container | Prevent runtime file modification |
| Remove unused tools from container | Reduce attack surface |

### PostgreSQL

| Measure | Purpose |
|---------|---------|
| Enable SSL connections | Encrypt data in transit |
| Restrict `DB_USER` permissions | Least privilege (no `SUPERUSER`, no `CREATEDB`) |
| Enable pg_audit extension | Database activity logging |
| Restrict `pg_hba.conf` to app server IP | Network-level access control |

### Redis

| Measure | Purpose |
|---------|---------|
| Set strong `REDIS_PASSWORD` | Authentication |
| Bind to private network only | Prevent external access |
| Disable dangerous commands | `FLUSHALL`, `CONFIG`, `DEBUG` |
| Enable TLS | Encrypt Redis traffic |
