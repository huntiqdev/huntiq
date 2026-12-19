# Server and Resource Management

**Pillar:** 11 — Infrastructure and Operations  
**Status:** PARTIALLY_IMPLEMENTED — process and pool controls exist; production resource limits are deployment-dependent.  
**Sources:** `backend/internal/database/db.go`, `backend/internal/ai/python_process.go`, `backend/internal/worker/`, `backend/cmd/api/main.go`

## Process and connection limits

| Resource | Source setting |
|---|---|
| Database pool | Default max 25/min 5; connection lifetime 30 minutes, idle time 5 minutes |
| Go-to-Python HTTP | 25-second client timeout |
| Python startup | 10-second port discovery; 3-second startup health request |
| Upload handler | Route constructed with a fixed 20 MB file limit |
| Upload request rate | 20 per hour using authenticated user ID when available |

The checked-in backend Docker image does not include Python or AI files. API startup continues if the Python supervisor fails, leaving AI unavailable while other routes can run.

## Background work and limits

The worker package includes listing/tier expiry, OTP cleanup, unverified-user cleanup, and commission confirmation jobs. Their schedules and data effects are documented in the worker and data-lifecycle references. No general durable queue or worker deployment is established.

No production CPU/memory limit, measured saturation point, or autoscaling configuration was verified. Route rate limiters are in-process; Redis cache configuration does not make limiter state distributed. Search analytics aggregation and session cleanup should not be assumed as scheduled jobs without a named implementation.
