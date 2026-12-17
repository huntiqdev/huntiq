# Backend Overview

**Source:** `backend/cmd/api/main.go`, `backend/go.mod`

## Technology Stack

| Component | Technology | Version |
|-----------|-----------|---------|
| Language | Go | 1.26 |
| Web framework | Fiber | v2.52.16 |
| Database driver | pgx | v5.12.0 |
| Auth | golang-jwt/jwt | v5.3.1 |
| WebAuthn | go-webauthn/webauthn | v0.18.2 |
| Cryptography | golang.org/x/crypto | v0.58.0 |
| Cache client | go-redis | v9.23.0 |

## Application Entry Point

**File:** `backend/cmd/api/main.go`

The main function:
1. Loads `.env` file (development) via `godotenv`
2. Loads configuration via `config.Load()`
3. Initializes the PostgreSQL connection pool (`pgxpool.New`)
4. Runs database migrations (`database.RunMigrations`)
5. Initializes all repositories
6. Initializes all services (including AI supervisor startup)
7. Initializes all handlers
8. Creates the Fiber app with configuration
9. Registers all routes via `registerRoutes(app, deps)`
10. Starts the HTTP server on `APP_PORT` (default: 8080)

## Package Structure

```
backend/
├── cmd/
│   ├── api/
│   │   ├── main.go               Entry point
│   │   ├── routes.go             All route registrations (394 routes)
│   │   └── master_e2e_test.go    (deleted)
│   ├── admin-recovery/
│   │   └── main.go               Admin account recovery CLI
│   └── seed/
│       └── main.go               Database seeding CLI
│
├── internal/
│   ├── ai/                       AI subsystem (service, tools, types, python supervisor)
│   ├── cache/                    Redis cache layer
│   ├── config/                   Environment configuration
│   ├── database/                 DB connection, migrations, seed
│   ├── fpa/                      Financial Planning and Analysis module
│   ├── handler/                  HTTP request handlers (29 handler types)
│   ├── middleware/               Auth, CSRF, rate limiting, geo-block
│   ├── models/                   Data model structs
│   ├── repository/               Database query layer
│   └── service/                  Business logic layer
│
└── ai/
    ├── script.py                 Python AI engine
    └── policy.json               AI domain policy
```

## Layer Architecture

```mermaid
flowchart LR
  REQ["HTTP Request"]
  MW["Middleware Chain<br/>(OptionalAuth → maintenance → geo-block → CSRF → limiters)"]
  H["Handler<br/>parse + validate"]
  SVC["Service<br/>business logic"]
  REPO["Repository<br/>handwritten SQL (pgx)"]
  DB[("PostgreSQL")]
  AISVC["AIService"]
  PY["Python AI Engine"]
  GEM["Gemini API"]
  REQ --> MW --> H --> SVC --> REPO --> DB
  SVC -.-> AISVC --> PY --> GEM
```

| Layer | Responsibility |
|-------|---------------|
| Middleware | Auth, CSRF, rate limiting, geo-block, maintenance mode |
| Handler | Request parsing, validation, response serialization |
| Service | Business logic, orchestration |
| Repository | SQL queries, database interaction |
| AI Service | AI orchestration (classify → search → chat) |

## Admin Recovery CLI

`backend/cmd/admin-recovery/main.go` is a standalone CLI for recovering admin accounts when the web portal is inaccessible. Used for emergency operations.

## Seed CLI

`backend/cmd/seed/main.go` seeds the database with initial data: category hierarchy, location hierarchy, platform settings, and initial admin accounts.
