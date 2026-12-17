# Frameworks and Libraries

**Source:** `backend/go.mod`, `frontend/package.json`

## Backend Frameworks (Go)

| Library | Version | Role |
|---------|---------|------|
| `github.com/gofiber/fiber/v2` | v2.52.16 | HTTP framework: routing, middleware, JSON responses |
| `github.com/jackc/pgx/v5` | v5.12.0 | PostgreSQL driver + connection pooling (`pgxpool`) |
| `github.com/golang-jwt/jwt/v5` | v5.3.1 | JWT issue/verify for access tokens |
| `github.com/go-webauthn/webauthn` | v0.18.2 | WebAuthn/FIDO2 passkey authentication (admin portal) |
| `golang.org/x/crypto` | v0.58.0 | bcrypt password hashing; crypto primitives |
| `github.com/redis/go-redis/v9` | v9.23.0 | Redis client for optional cache layer |
| `github.com/joho/godotenv` | v1.5.1 | `.env` loading in development |
| `github.com/google/uuid` | v1.6.0 | UUID generation |
| `golang.org/x/sync` | v0.24.0 | Concurrency helpers |

Notable indirect dependencies pulled by the above: `valyala/fasthttp` v1.51.0 (Fiber's HTTP engine), `fxamacker/cbor/v2` v2.9.4 and `google/go-tpm` v0.9.8 (WebAuthn credential encoding/attestation), `jackc/puddle/v2` v2.2.3 (pgx pool internals).

## Frontend Frameworks

| Library | Version | Role |
|---------|---------|------|
| `next` | ^16.4.6 | Application framework (App Router, SSR, rewrites proxy) |
| `react` / `react-dom` | ^19.3.1 | UI runtime |
| `lucide-react` | ^1.61.0 | Icon library |
| `typescript` | ^5.7.2 (dev) | Type system |
| `tailwindcss` | ^3.4.19 (dev) | Utility CSS framework, with `postcss` ^8.4.49 and `autoprefixer` ^10.4.21 |
| `eslint` + `eslint-config-next` | ^9.39.5 / ^16.4.6 (dev) | Linting (`npm run lint`) |

## Python AI Engine

| Dependency | Version | Role |
|------------|---------|------|
| Python standard library only | — | `http.server`, `socketserver`, `urllib.request`, `re`, `json`, `logging`, `argparse`, `threading`, `time` |

No third-party Python packages. The engine's docstring states it "Uses ONLY Python Standard Library (no third-party dependencies)."

## Deliberate Absences

| Commonly Expected Library | Status |
|--------------------------|--------|
| ORM (GORM, ent) | Not used — handwritten SQL with pgx |
| Validation library (go-playground/validator) | Not used — hand-written validation |
| Frontend state library (Redux/Zustand/React Query) | Not used — local component state |
| WebSocket library | Not used — no WebSocket feature |
| Python AI SDK (google-generativeai) | Not used — raw REST via urllib |
