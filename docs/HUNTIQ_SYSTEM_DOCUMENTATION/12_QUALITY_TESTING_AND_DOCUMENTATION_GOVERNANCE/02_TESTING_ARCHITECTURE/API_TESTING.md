# API Testing

**Source:** `backend/cmd/api/routes.go`, API master register, and current Go test inventory

**Review date:** 2026-12-19  
**Route authority:** [API master register](../10_MASTER_REGISTERS/API_MASTER_REGISTER.md)

## Current Evidence

Routes are registered in `backend/cmd/api/routes.go`; route middleware and handler behavior must be read from the source path for the route under review. Existing Go tests cover selected security and domain functions, but no API-wide assembled Fiber contract suite was found. The API register is a source-derived inventory, not proof that every endpoint was exercised.

## Contract Checks

| Contract | What to assert |
|---|---|
| Authentication | Protected routes reject missing, expired, revoked, or superseded credentials. |
| Authorization | Role, permission, and geographic-scope gates reject unauthorized callers and allow only the assigned scope. |
| Validation | Invalid enums, identifiers, amounts, and state transitions return the documented client error without side effects. |
| Error envelope | Responses match the API error contract and do not expose secrets, tokens, or internal SQL details. |
| Rate limits and CSRF | Middleware thresholds and exemptions match the registered route families. |
| Payments | A user-supplied transaction reference alone never proves payment or activates production entitlement. |
| Idempotency and transactions | Retries and concurrent requests do not duplicate payment decisions, entitlement, or audit effects. |

Use an in-process Fiber app with isolated configuration and a disposable PostgreSQL database for contract tests. Stub AI and provider boundaries. Record test execution separately; a route-table review or successful compile does not verify runtime API behavior.
