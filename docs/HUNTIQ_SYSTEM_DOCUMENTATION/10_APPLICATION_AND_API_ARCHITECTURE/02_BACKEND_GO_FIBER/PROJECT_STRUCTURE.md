# Backend Project Structure

**Source:** `backend/` directory

## Directory Tree

```
backend/
├── .air.toml                 Air live-reload configuration (development)
├── .env                      Environment variables (git-ignored)
├── .gitignore                Backend-specific git ignore rules
├── Dockerfile                Container build specification
├── Makefile                  Build and development targets
├── go.mod                    Go module definition (module: github.com/your-org/used-tools-marketplace)
├── go.sum                    Dependency checksums
│
├── ai/
│   ├── script.py             Python AI engine (single file, stdlib only)
│   ├── policy.json           AI domain policy configuration
│   └── __pycache__/          Python bytecode cache (git-ignored)
│
├── build/                    Compiled binary output directory
│
├── cmd/
│   ├── api/
│   │   ├── main.go           Application entry point
│   │   └── routes.go         Route registration entry point (grouped routes and handler registration methods)
│   ├── admin-recovery/
│   │   └── main.go           Admin recovery CLI tool
│   └── seed/
│       └── main.go           Database seeding CLI
│
└── internal/
    ├── ai/
    │   ├── python_process.go  Python supervisor (subprocess management)
    │   ├── service.go         AI orchestration service
    │   ├── tools.go           Product search and trend tools
    │   └── types.go           Request/response type definitions
    │
    ├── cache/
    │   └── cache.go           Redis cache wrapper
    │
    ├── config/
    │   └── config.go          Config struct and Load() function
    │
    ├── database/
    │   ├── db.go              pgxpool initialization
    │   ├── migrate.go         Migration runner
    │   ├── seed.go            Data seeding functions
    │   ├── seed_admins.go     Admin account seeding
    │   ├── migrate_test.go    Migration-runner test source
    │   └── migrations/        Numbered SQL migration chain; highest checked-in file is 078
    │       └── loccatdata/    Location and category seed data
    │
    ├── fpa/                   Financial Planning and Analysis
    │   └── [handler and service files]
    │
    ├── handler/               HTTP request handlers
    │   ├── admin_handler.go
    │   ├── admin_auth_handler.go
    │   ├── ai_handler.go
    │   ├── attribute_handler.go
    │   ├── auth_handler.go
    │   ├── banner_handler.go
    │   ├── buyer_handler.go
    │   ├── category_handler.go
    │   ├── classification_handler.go
    │   ├── entity_handler.go
    │   ├── identity_handler.go
    │   ├── location_handler.go
    │   ├── master_data_handler.go
    │   ├── membership_handler.go
    │   ├── organization_handler.go
    │   ├── payment_handler.go
    │   ├── product_handler.go
    │   ├── referral_handler.go
    │   ├── search_handler.go
    │   ├── seller_handler.go
    │   ├── telebirr_handler.go
    │   ├── transaction_handler.go
    │   ├── ultra_handler.go
    │   ├── upload_handler.go
    │   └── wallet_handler.go
    │
    ├── middleware/
    │   ├── auth.go            JWT validation, RequireAuth, RequireRole
    │   ├── csrf.go            CSRF protection middleware
    │   ├── geo.go             Ethiopia geo-block middleware
    │   └── [other middleware files]
    │
    ├── models/                Data model structs
    ├── repository/            Database query implementations
    └── service/               Business logic implementations
```
