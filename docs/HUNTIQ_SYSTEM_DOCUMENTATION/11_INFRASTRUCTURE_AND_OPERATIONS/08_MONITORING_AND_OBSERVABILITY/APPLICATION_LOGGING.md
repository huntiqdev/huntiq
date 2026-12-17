# Application Logging

**Source:** `backend/internal/config/config.go`, `backend/internal/ai/python_process.go`, `backend/ai/script.py`

## Log Sinks

| Producer | Sink | Format |
|----------|------|--------|
| Go application (`log` package) | stdout/stderr | Plain text lines |
| Python AI engine (`logging` module) | stderr, prefixed `[HUNTIQ-AI]` | Timestamped leveled lines |
| Container runtime | captures both streams | Platform retention policy |

## Recorded Event Catalog

### Go Process

| Event | Message (abridged) |
|-------|-------------------|
| Dev-mode enabled | `[WARN] APP_ENV=development — /api/dev/* endpoints are enabled…` |
| Fatal config failures | `[FATAL] …` variants for each missing/invalid secret or URL |
| AI engine started | `[HUNTIQ AI] Python AI process successfully initialized on http://127.0.0.1:<port> (PID: n)` |
| AI initial health warning | `[HUNTIQ AI] Initial health check warning: <err>` |
| Graceful stop | `[HUNTIQ AI] Stopping Python AI process gracefully...` / `stopped cleanly.` |
| Forced kill | `[HUNTIQ AI] Python process did not exit in time; killing process...` |

### Python Engine

| Event | Message |
|-------|---------|
| Policy load | `Loaded policy from <path> (v2.0)` |
| Policy load failure | `Failed to load policy file … Using defaults.` |
| Request handling | Leveled `[HUNTIQ-AI]` lines from the stdlib logger configuration |

### Rate Limit Rejections

Limiter responses return HTTP 429 JSON to clients, but no log line is emitted per rejection — limit events are not currently observable in logs.

## Structured Logging Assessment

| Capability | Status |
|-----------|--------|
| Structured JSON logs | ❌ Plain text |
| Request IDs / trace correlation | ❌ Not assigned |
| Log levels configurable at runtime | ⚠️ Python side fixed at INFO via script config; Go uses standard logger |
| Security event logging (auth failures, CSRF rejects) | ❌ Not emitted |
| Log aggregation/retention tooling | ❌ Platform-dependent |

## Improvement Path

Introduce a middleware assigning a request UUID, log start/end lines with route + status + duration in JSON, and route auth/CSRF/rate-limit rejections through the same logger — enabling ingestion by Loki/ELK later without code restructuring.
