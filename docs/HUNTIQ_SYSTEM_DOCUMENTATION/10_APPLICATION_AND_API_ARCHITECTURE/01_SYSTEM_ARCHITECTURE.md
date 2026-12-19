# System Architecture

**Source:** `backend/cmd/api/main.go`, `backend/cmd/api/routes.go`, `frontend/next.config.js`

## High-Level Architecture

```mermaid
flowchart TB
  U["👤 Users / Browser"]
  subgraph EDGE["Reverse Proxy / CDN — TLS termination (grey: infrastructure)"]
    PX["Cloudflare / Nginx"]
  end
  subgraph CORE["HUNTIQ Application Core (blue: implemented)"]
    FE["Next.js 16.4.6 Frontend<br/>App Router · port 3000 · loopback"]
    API["Go 1.26 + Fiber v2 API<br/>Fiber route registration · port 8080"]
    AI["Python AI Engine<br/>stdlib-only · loopback + internal token"]
  end
  subgraph DATA["Data & External Services"]
    PG[("PostgreSQL<br/>schema migrations 001–077 in repository")]
    RD[("Redis — optional<br/>empty REDIS_ADDR disables cache")]
    GM["Google Gemini API<br/>HTTPS · optional external provider"]
  TB["Telebirr / CBE<br/>production integration pending"]
  end
  U -->|HTTPS| PX
  PX -->|"/* pages"| FE
  PX -->|"/api/* JSON"| API
  FE -.->|"/api rewrite proxy"| API
  API --> PG
  API --> RD
  API -->|loopback HTTP + X-Internal-Token| AI
  AI --> GM
  API -. provider integration blocked .-> TB
```

## Request Routing

**Browser → Frontend** (`/*`):
- Next.js serves React pages via App Router
- Server-side rendering for public pages
- Client-side navigation after initial load

**Browser → API** (`/api/*`):
- Next.js `next.config.js` rewrites `/api/*` to the Go backend
- Or: Cloudflare/Nginx proxies `/api/*` to Go directly
- Go Fiber handles the request

## Monorepo Structure

```
sellbuy/
├── backend/           Go API server
│   ├── cmd/api/       Entry point, routes, main.go
│   ├── internal/      Business logic (ai, cache, config, database, fpa, handler, middleware, models, repository, service)
│   ├── ai/            Python AI engine (script.py, policy.json)
│   ├── build/         Compiled binary output
│   └── Dockerfile     Container build
│
├── frontend/          Next.js application
│   ├── src/app/       App Router pages (~30 segments)
│   ├── src/components/ React components (13 directories)
│   └── src/           Utilities, hooks, i18n
│
├── docs/              Documentation (this system)
└── .github/workflows/ CI pipeline (webpack.yml)
```

## Communication Protocols

| Connection | Protocol | Auth |
|-----------|---------|------|
| Browser ↔ Frontend | HTTPS | None (public pages) / JWT (authenticated pages) |
| Browser ↔ Backend API | HTTPS/JSON | JWT Bearer / CSRF |
| Backend ↔ PostgreSQL | TCP (pgx binary protocol) | DSN credentials |
| Backend ↔ Redis | TCP (RESP protocol) | Optional password |
| Backend ↔ Python AI | HTTP/JSON (loopback) | X-Internal-Token |
| Python AI ↔ Gemini | HTTPS/JSON | GEMINI_API_KEY |
| Backend ↔ payment provider | Adapter boundary exists; current adapters fail closed | No verified merchant integration |
| Backend ↔ NIDP/Fayda | Provider integration requires official access and end-to-end verification |

## Deployment Model

Repository Dockerfiles and compose configuration support container-based development/deployment. Actual production topology, TLS termination, scaling, backup, and monitoring were not inspected; do not treat hosting options as deployed architecture.
