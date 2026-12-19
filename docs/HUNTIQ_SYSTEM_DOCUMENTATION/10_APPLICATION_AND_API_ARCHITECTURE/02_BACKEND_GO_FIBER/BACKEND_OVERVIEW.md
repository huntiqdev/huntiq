# Backend Overview

**Source:** `backend/go.mod`, `backend/cmd/api/main.go`, `backend/cmd/api/routes.go`, and backend package tree

**Review date:** 2026-12-19  
**Sources:** `backend/go.mod`, `backend/cmd/api/main.go`, package tree, and route registration.

## Technology

| Component | Current source declaration |
|---|---|
| Language | Go 1.26.0 (`backend/go.mod`) |
| HTTP framework | Fiber v2.52.16 |
| Database | PostgreSQL through pgx v5 |
| Cache client | go-redis v9 |
| AI runtime | Go service with a supervised Python engine; external model use depends on configuration |

Dependency versions should be read from `go.mod`; this summary intentionally avoids duplicating patch versions.

## Startup and Request Flow

`backend/cmd/api/main.go` loads configuration, establishes PostgreSQL connectivity, runs the checked-in migration runner, initializes repositories/services/handlers, registers routes, and starts the Fiber server. Startup success does not prove that production migrations or external providers are available.

```mermaid
flowchart LR
  CLIENT[Browser or API client] --> MW[Global and route middleware]
  MW --> H[HTTP handler]
  H --> S[Service and domain rules]
  S --> R[Repository and SQL]
  R --> DB[(PostgreSQL)]
  S -. optional AI workflow .-> AI[AI service and Python runtime]
  AI -. configured provider only .-> EXT[External model provider]
  classDef client fill:#dbeafe,stroke:#2563eb,color:#111827
  classDef app fill:#dcfce7,stroke:#16a34a,color:#111827
  classDef data fill:#f3e8ff,stroke:#7e22ce,color:#111827
  classDef external fill:#ffedd5,stroke:#ea580c,color:#111827
  class CLIENT client
  class MW,H,S,R,AI app
  class DB data
  class EXT external
```

## Package Map

| Package or directory | Responsibility |
|---|---|
| `backend/cmd/api` | API startup and route registration |
| `backend/cmd/admin-recovery` | Admin account recovery CLI |
| `backend/cmd/seed` | Database seeding command |
| `backend/internal/handler` | HTTP request parsing and response mapping |
| `backend/internal/service` | Business rules and orchestration |
| `backend/internal/repository` | PostgreSQL queries and persistence |
| `backend/internal/middleware` | Authentication, authorization, CSRF, rate limiting, and request policy |
| `backend/internal/models` | Domain and transport data structures |
| `backend/internal/database` | Connection, migrations, and seed support |
| `backend/internal/ai` and `backend/ai` | AI orchestration and Python runtime/policy |

There is no `cmd/api/master_e2e_test.go`; current tests are located beside packages under `backend/internal`. Current route details are maintained in the [API master register](../../12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/10_MASTER_REGISTERS/API_MASTER_REGISTER.md). See the [testing inventory](../../12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/02_TESTING_ARCHITECTURE/UNIT_TESTING.md) for current test scope.
