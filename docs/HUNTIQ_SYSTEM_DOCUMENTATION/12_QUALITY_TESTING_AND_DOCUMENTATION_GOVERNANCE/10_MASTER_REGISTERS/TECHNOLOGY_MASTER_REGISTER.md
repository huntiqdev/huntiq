# Technology Master Register

**Source:** `backend/go.mod`, `frontend/package.json`, `backend/ai/script.py`, `backend/internal/database/migrations/001_schema.sql`

## Technology Register

| # | Technology | Version | Domain | Registration Notes |
|---|-----------|---------|--------|--------------------|
| 1 | Go language/toolchain | 1.26 | Backend | Module `github.com/your-org/used-tools-marketplace` |
| 2 | Fiber web framework | v2.52.16 | Backend HTTP | Routing, middleware, JSON |
| 3 | pgx PostgreSQL driver (+pool) | v5.12.0 | Data access | Parameterized queries only |
| 4 | golang-jwt | v5.3.1 | Auth | HS256 access tokens |
| 5 | go-webauthn (+cbor v2.9.4, go-tpm v0.9.8) | v0.18.2 | Admin auth | W3C WebAuthn L2 |
| 6 | golang.org/x/crypto | v0.58.0 | Crypto | bcrypt + primitives |
| 7 | go-redis | v9.23.0 | Cache (optional) | RESP client |
| 8 | godotenv | v1.5.1 | Dev config | `.env` loading |
| 9 | google/uuid; x/sync | v1.6.0; v0.24.0 | Utilities | IDs; concurrency helpers |
| 10 | fasthttp (indirect via Fiber) | v1.51.0 | HTTP transport | Transitive surface |
| 11 | PostgreSQL server | 12+ feature set | Database | Extensions: pg_trgm, btree_gist, unaccent, uuid-ossp, ltree |
| 12 | PL/pgSQL | server-bundled | DB logic | Triggers, recursive functions, query understanding |
| 13 | Python stdlib engine | Python 3 | AI engine | No third-party packages |
| 14 | Google Gemini API | model per `GEMINI_MODEL` | AI provider | REST via urllib |
| 15 | Telebirr adapter | Provider integration pending | Payments | Fails closed pending official credentials and end-to-end verification |
| 16 | NIDP/Fayda adapter | provider unavailable | KYC | Disabled via config |
| 17 | Next.js | ^16.4.6 | Frontend framework | App Router; rewrites proxy |
| 18 | React / react-dom | ^19.3.1 | UI runtime | Client components |
| 19 | TypeScript | ^5.7.2 | Frontend language | tsc gate |
| 20 | Tailwind CSS (+postcss ^8.4.49, autoprefixer ^10.4.21) | ^3.4.19 | Styling | v3 config format |
| 21 | lucide-react | ^1.61.0 | Icons | Accessible SVG set |
| 22 | ESLint (+eslint-config-next) | ^9.39.5 / ^16.4.6 | Frontend lint | `npm run lint` |
| 23 | Node.js + npm | Node ≥18-class | Frontend runtime | Loopback-bound servers |
| 24 | Docker | `backend/Dockerfile` | Packaging | Ships Go binary + AI engine files |
| 25 | Air | `.air.toml` | Dev live-reload | Backend only |
| 26 | GitHub Actions | `.github/workflows/webpack.yml` | CI | Frontend compile gate |
| 27 | Git | branch `feat/ai-final-master-architecture` | VCS | `go.sum` committed |

## Registration Rules

New technologies enter this register only with version, owning domain, and the artifact that pins the version (`go.mod`, `package.json`, Dockerfile, or platform config). Confirmed-absent technologies (WebSocket layer, LinkedIn OAuth client, email/SMTP delivery provider — noting the `EmailSender` interface exists without an injected implementation — ORMs, validation/state libraries) are recorded as absences in the Pillar 10 inventory documents, not as rows here.
