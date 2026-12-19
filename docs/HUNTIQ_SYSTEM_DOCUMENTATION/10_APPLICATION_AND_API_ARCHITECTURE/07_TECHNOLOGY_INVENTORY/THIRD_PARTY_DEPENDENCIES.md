# Third-Party Dependencies

**Source:** `backend/go.mod`, `backend/go.sum`, `frontend/package.json`, `backend/ai/script.py`

## Classification of Dependencies

### Runtime — Backend (9 direct Go modules)

`gofiber/fiber/v2`, `jackc/pgx/v5`, `golang-jwt/jwt/v5`, `go-webauthn/webauthn`, `golang.org/x/crypto`, `redis/go-redis/v9`, `joho/godotenv`, `google/uuid`, `golang.org/x/sync`.

### Runtime — Frontend (4 direct packages)

`next`, `react`, `react-dom`, `lucide-react`.

### Runtime — AI Engine (0 packages)

Python standard library only.

### Build/Dev-only — Frontend

`typescript`, `eslint`, `eslint-config-next`, `tailwindcss`, `postcss`, `autoprefixer`, `@types/node`, `@types/react`, `@types/react-dom`.

### External Services (runtime network dependencies)

Google Gemini API (runtime credentials and availability unverified), PostgreSQL, optional Redis, and deployment-specific reverse proxy/CDN. AfroMessage has a source adapter but delivery is unverified. Telebirr and CBE payment adapters fail closed; they are not active live payment dependencies. No Chapa integration is implemented.

## Dependency Risk Summary

| Dependency | Risk Basis | Notes |
|------------|-----------|-------|
| `gofiber/fiber/v2` | High criticality | HTTP surface; fasthttp underneath |
| `jackc/pgx/v5` | High criticality | All DB access |
| `golang-jwt/jwt/v5` | High criticality | Auth token integrity |
| `go-webauthn/webauthn` | High criticality | Admin portal authentication |
| `golang.org/x/crypto` | High criticality | bcrypt, crypto primitives |
| `valyala/fasthttp` (indirect) | Medium | Transport-level CVE surface |
| `next`, `react` | Medium-high | Frontend framework CVE surface |
| `lucide-react` | Low | Icons only |
| `joho/godotenv` | Low | Dev env loading |
| `google/uuid` | Low | UUID formatting |
| Python packages | None | Stdlib only — no PyPI exposure |

## Dependency Governance

- `go.sum` is committed, providing checksummed reproducible builds.
- No lockfile equivalent constraints are documented for frontend beyond `package.json` ranges; `npm install` resolves caret ranges.
- No Dependabot configuration, `govulncheck`, or `npm audit` step exists in CI today (see Pillar 08 security testing and vulnerability management documents for the recommended program).
