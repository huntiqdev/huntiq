# Dependency and Relationship Map

**Source:** `backend/go.mod`, `frontend/package.json`, layer dependency direction documented in Pillars 09/10

## Internal Layer Dependencies (Backend)

```
cmd/api (main, routes)
   ├──► internal/middleware      (auth, CSRF, geo, maintenance, limits)
   ├──► internal/handler          (29 handler families)
   │       └──► internal/service  (business logic, incl. ai/fpa)
   │               └──► internal/repository ──► PostgreSQL (pgxpool)
   ├──► internal/ai               (AIService → PythonSupervisor → python subprocess)
   ├──► internal/config           (single Config injected everywhere)
   ├──► internal/database         (pool, migrations, seed)
   ├──► internal/cache            (optional Redis)
   └──► internal/models           (structs shared across layers)
```

Rules: dependencies point strictly downward (handler→service→repository); repositories never import services; middleware never imports handlers; models are leaf-shared.

## Cross-Application Dependencies

| Dependency | Direction | Contract |
|-----------|-----------|----------|
| Frontend → Go API | browser/rewrite proxy `/api/*` | JSON envelopes, JWT bearer, CSRF header |
| Go API → Python engine | loopback HTTP with internal token | classify/chat/translate/health/shutdown |
| Python engine → Gemini | outbound HTTPS | model + key from env |
| Go API → PostgreSQL/Redis | pooled TCP | DSN/env credentials |

## External Service Dependencies

Gemini API (AI); Telebirr and CBE payment adapter boundaries (both fail closed pending official provider integration); NIDP/Fayda (unavailable provider); reverse proxy/CDN (TLS); PostgreSQL (required); Redis (optional). A webhook path or demo setting does not establish a working external payment integration.

## Library Dependency Anchors

Go direct modules anchor Fiber/pgx/JWT/WebAuthn/crypto/redis/godotenv/uuid/sync (9 modules; notable transitive: fasthttp, cbor/v2, go-tpm, puddle). Frontend direct packages: next, react, react-dom, lucide-react; dev toolchain typescript/eslint/tailwind/postcss/autoprefixer. Python engine: stdlib only.

## Failure Propagation Map

| Upstream Failure | Downstream Effect |
|------------------|-------------------|
| PostgreSQL unavailable | All API requests degrade; config still boots (failures at query time) |
| Redis unavailable (when configured) | Cache falls back to in-memory; route limiters remain process-local and are not backed by this cache |
| Python engine crash | AI chat/translate fail (health remains probeable); no auto-restart until Go restart |
| Gemini failure | AI falls back to instant replies when available; otherwise endpoint error |
| Telebirr credentials absent | Payment flows fail closed |
| NIDP unavailable | Identity verification disabled; registration unaffected |
| Frontend rewrite misroute | API 404s (historically occurred and was fixed — regression-guarded) |
