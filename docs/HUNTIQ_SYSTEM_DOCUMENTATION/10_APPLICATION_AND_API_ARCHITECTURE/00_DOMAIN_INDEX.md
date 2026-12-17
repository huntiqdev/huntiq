# Pillar 10 — Application and API Architecture: Domain Index

**Source:** `backend/cmd/api/routes.go`, `backend/cmd/api/main.go`, `frontend/package.json`, `frontend/src/app/`

## Overview

HUNTIQ is a monorepo containing two applications:

1. **Backend** — Go 1.26 + Fiber v2 REST API (`/backend`)
2. **Frontend** — Next.js 16.4.6 + React 19 + TypeScript 5.7.2 (`/frontend`)

The backend exposes ~394 HTTP endpoints. The frontend is a Next.js App Router application with ~30 route segments. They communicate via JSON REST API.

## Documents in This Pillar

| File | Description |
|------|-------------|
| `01_SYSTEM_ARCHITECTURE.md` | Overall system topology and communication patterns |
| `02_BACKEND_GO_FIBER/` | Go backend: structure, middleware, routing, services |
| `03_FRONTEND_NEXTJS/` | Next.js frontend: routing, components, state |
| `04_API_ARCHITECTURE/` | API contracts, endpoint register, auth, versioning |
| `05_INTERNAL_SERVICE_COMMUNICATION.md` | Go ↔ Python AI, service layer patterns |
| `06_EXTERNAL_DEPENDENCIES.md` | Third-party API integrations |
| `07_TECHNOLOGY_INVENTORY/` | Complete technology stack |
| `08_CONFIGURATION_AND_ENVIRONMENT.md` | All environment variables documented |

## Key Metrics

| Metric | Value |
|--------|-------|
| Backend routes | ~394 |
| Backend handlers | 29 handler types |
| Frontend app route segments | ~30 |
| Frontend component directories | 13 |
| Backend Go packages | `cmd/api`, `internal/{ai,cache,config,database,fpa,handler,middleware,models,repository,service}` |
