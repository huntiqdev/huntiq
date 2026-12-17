# Dependency Security

**Source:** `backend/go.mod`, `frontend/package.json`

## Backend Go Dependencies

**Direct dependencies** (`go.mod`):

| Package | Version | Security Relevance |
|---------|---------|-------------------|
| `github.com/go-webauthn/webauthn` | v0.18.2 | WebAuthn authentication — high criticality |
| `github.com/gofiber/fiber/v2` | v2.52.16 | Web framework — high criticality |
| `github.com/golang-jwt/jwt/v5` | v5.3.1 | JWT handling — high criticality |
| `github.com/jackc/pgx/v5` | v5.12.0 | Database driver — high criticality |
| `golang.org/x/crypto` | v0.58.0 | Cryptographic operations — high criticality |
| `github.com/redis/go-redis/v9` | v9.23.0 | Cache client — medium criticality |
| `github.com/joho/godotenv` | v1.5.1 | Dev env loading — low criticality |
| `golang.org/x/sync` | v0.24.0 | Concurrency utilities — low criticality |

**Notable indirect dependencies:**

| Package | Purpose |
|---------|---------|
| `fxamacker/cbor/v2` v2.9.4 | CBOR for WebAuthn credential data |
| `google/go-tpm` v0.9.8 | TPM attestation for WebAuthn |
| `valyala/fasthttp` v1.51.0 | HTTP transport for Fiber |

## Python AI Dependencies

The Python AI engine (`script.py`) uses **only the Python standard library**. No third-party Python packages are installed or required. This eliminates an entire category of Python dependency vulnerabilities (e.g., supply chain attacks via PyPI).

```python
# script.py imports — all standard library:
import argparse, http.server, json, logging, os, re, socketserver, sys,
       threading, time, urllib.error, urllib.request, typing
```

## Frontend Dependencies

Key security-relevant frontend packages (from `package.json`):

| Package | Version | Purpose |
|---------|---------|---------|
| `next` | 16.4.6 | Framework — CSP, CORS, server actions |
| `react` | 19.3.1 | UI rendering |
| `typescript` | 5.7.2 | Type safety |

## Dependency Update Policy

**Current state:** No automated dependency scanning or update policy is documented or implemented in CI/CD (`.github/workflows/webpack.yml` runs frontend build only).

**Risks:**
- Known CVEs in dependencies may not be detected
- No Dependabot or similar automated update tooling
- `go.sum` file is committed (good — provides integrity verification)

**Recommended controls (not yet implemented):**
1. Enable GitHub Dependabot alerts for `go.mod` and `package.json`
2. Run `govulncheck ./...` in CI pipeline for Go CVE detection
3. Run `npm audit` in CI for frontend vulnerabilities
4. Pin Docker base image SHA instead of tag for reproducibility
