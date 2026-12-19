# Frameworks and Libraries

**Pillar:** 10 — Application and API Architecture  
**Status:** IMPLEMENTED in checked-in manifests; resolved runtime versions and deployment packaging are separate concerns.  
**Sources:** `backend/go.mod`, `frontend/package.json`, `frontend/package-lock.json`, `backend/ai/script.py`

## Backend

The Go API uses Fiber v2, pgx v5 for PostgreSQL, `golang-jwt/jwt` for JWT handling, `go-webauthn/webauthn` for passkey flows, `golang.org/x/crypto`, and `go-redis` for the optional cache. The declared module versions are in `backend/go.mod`; `go.sum` records module checksums. SQL access is handwritten through pgx; no ORM dependency is declared.

## Frontend

The frontend manifest declares Next.js, React/React DOM, TypeScript, Tailwind CSS, PostCSS, Autoprefixer, ESLint, `eslint-config-next`, and lucide-react. Exact declared ranges are in `frontend/package.json`; resolved versions are in the lockfile. The application uses React contexts for shared auth/locale/theme state and does not declare Redux, Zustand, or React Query.

## AI and Runtime Boundary

`backend/ai/script.py` uses Python standard-library modules and makes model calls through HTTP. No third-party Python package manifest is present. The checked-in final backend container does not include Python or the AI script/policy assets, so the Python implementation is not available from that image without additional deployment packaging.

Manifests describe source dependencies only. They do not prove installed runtime versions, vulnerability status, deployment inclusion, or provider connectivity.
