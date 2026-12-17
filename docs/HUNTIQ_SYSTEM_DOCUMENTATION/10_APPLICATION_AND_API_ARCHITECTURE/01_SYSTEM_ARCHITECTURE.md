# System Architecture

**Source:** `backend/cmd/api/main.go`, `backend/cmd/api/routes.go`, `frontend/next.config.js`

## High-Level Architecture

```
┌────────────────────────────────────────────────────────┐
│                   User / Browser                       │
└───────────────────────┬────────────────────────────────┘
                        │ HTTPS
                        ▼
┌────────────────────────────────────────────────────────┐
│          Cloudflare CDN / Reverse Proxy                │
│                (TLS Termination)                       │
└──────┬──────────────────────────────┬──────────────────┘
       │ /api/*                       │ /*
       ▼                              ▼
┌──────────────┐              ┌───────────────────┐
│  Go Backend  │              │  Next.js Frontend │
│  Fiber v2    │              │  Next.js 16.4.6   │
│  Port 8080   │              │  Port 3000        │
└──────┬───────┘              └──────┬────────────┘
       │                             │ API calls via /api rewrite
       │◄────────────────────────────┘
       │
       ├── PostgreSQL (pgx v5)
       ├── Redis (optional, go-redis v9)
       └── Python AI Engine (loopback HTTP)
               │
               └── Google Gemini API (HTTPS)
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
| Backend ↔ Telebirr | HTTPS/JSON | AppID + AppKey |
| Backend ↔ NIDP/Fayda | HTTPS/JSON | ClientID + ClientSecret |

## Deployment Model

The backend has a Dockerfile for containerized deployment. The frontend can be deployed as:
- Static export (CDN hosting)
- Next.js server (Node.js runtime)
- Vercel/Netlify serverless

Both applications can run on the same host or on separate infrastructure.
