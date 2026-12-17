# License Inventory

**Source:** `backend/go.mod`, `frontend/package.json` (published license terms of the listed dependencies)

## Backend Go Dependencies

| Module | License | Notes |
|--------|---------|-------|
| `github.com/gofiber/fiber/v2` | MIT | Permissive |
| `github.com/jackc/pgx/v5` | MIT | Permissive |
| `github.com/golang-jwt/jwt/v5` | MIT | Permissive |
| `github.com/go-webauthn/webauthn` | BSD-3-Clause | Includes MIT-licensed dependencies |
| `github.com/redis/go-redis/v9` | BSD-3-Clause (with internal MIT portions) | Permissive |
| `github.com/joho/godotenv` | MIT | Permissive |
| `github.com/google/uuid` | BSD-3-Clause | Permissive |
| `golang.org/x/*` (crypto, sync, text, sys) | BSD-3-Clause | Go standard extension libraries |
| Indirect: `valyala/fasthttp`, `andybalholm/brotli`, `klauspost/compress`, `philhofer/fwd`, `tinylib/msgp`, `mattn/*`, `rivo/uniseg`, `cespare/xxhash/v2` | MIT / BSD-3 | Permissive |
| Indirect: `fxamacker/cbor/v2` | BSD-3-Clause (with FDK-AVL embedded portion under BSD-2 for the AVL codegen runtime) | Permissive |
| Indirect: `google/go-tpm` | BSD-3-Clause | Permissive |

## Frontend Dependencies

| Package | License |
|---------|---------|
| `next` | MIT |
| `react`, `react-dom` | MIT |
| `lucide-react` | ISC (lucide icons) |
| `typescript` | Apache-2.0 |
| `tailwindcss` | MIT |
| `postcss` | MIT |
| `autoprefixer` | MIT |
| `eslint` | MIT |

## Python AI Engine

Standard library only — governed by the Python Software Foundation License (PSF) of the installed interpreter. No third-party licensed code is embedded.

## Platform and Datastore

| Component | License |
|-----------|---------|
| Go toolchain | BSD-3-Clause |
| Node.js | MIT (with bundled dependency notices) |
| PostgreSQL | PostgreSQL License (BSD-like permissive) |
| Redis (optional) | RSALv2/SSPL dual-licensed server versions; BSD-3 client not affected |

## License Posture

No copyleft (GPL/AGPL) dependency appears anywhere in the backend or frontend dependency manifests. All runtime dependencies are permissive (MIT/BSD/ISC/Apache-2.0), which permits proprietary distribution of the HUNTIQ platform. The two cloud-service dependencies (Gemini API, Telebirr) are contractual rather than code licenses and are governed by their respective service terms.
