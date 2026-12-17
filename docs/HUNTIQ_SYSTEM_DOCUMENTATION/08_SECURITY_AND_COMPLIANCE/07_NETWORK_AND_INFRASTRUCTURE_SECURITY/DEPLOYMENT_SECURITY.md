# Deployment Security

**Source:** `backend/Dockerfile`, `backend/.gitignore`, `.github/workflows/webpack.yml`

## Dockerfile Security

**File:** `backend/Dockerfile`

The backend has a Dockerfile for containerized deployment. Key security considerations:

- The application binary is built from Go source and runs in the container.
- The Python AI engine (`backend/ai/script.py`) must be included in the container image.
- Environment variables are injected at runtime (not baked into the image).

## Secret Management

**Production rule:** Secrets must never be committed to the repository.

**`.gitignore` for backend:** The `backend/.gitignore` excludes the `.env` file. This prevents accidental secret commits.

**Secret injection methods:**
- **Docker:** `--env-file` or Docker secrets
- **Kubernetes:** Kubernetes Secrets mounted as environment variables
- **Cloud platforms (Render, Railway):** Platform-provided secret management UI
- **Development:** `.env` file (excluded from git)

## CI/CD Pipeline

**File:** `.github/workflows/webpack.yml`

The existing GitHub Actions workflow handles frontend build and bundling. It does not currently:
- Run security scans
- Build the backend Docker image
- Deploy to any environment
- Run `govulncheck` or `npm audit`

## Environment Separation

| Environment | `APP_ENV` | Dev Endpoints | CSRF Secure Cookie | NIDP Status |
|-------------|-----------|---------------|--------------------|------------|
| Development | `development` | Enabled | `false` | `unavailable` |
| Production | (not set) | Disabled | `true` | To be configured |

The `APP_ENV=development` flag must not be set in production. It enables three dangerous OTP inspection endpoints and disables the `Secure` flag on the CSRF cookie.

## Image Build Security

If building a Docker image for production:
1. Use a multi-stage build (Go builder → minimal runtime image)
2. Run the Go binary as a non-root user
3. Include only the necessary files (`backend/ai/script.py`, `backend/ai/policy.json`, the compiled binary)
4. Do not include `.env` files in the image
5. Use a minimal base image (Alpine or distroless) to reduce attack surface

## Known Deployment Risk

The `.env` file in `backend/.env` is tracked in `.gitignore` but may exist on developer machines. If a developer's machine is compromised, the `.env` file could expose all production secrets if the same file is used for both development and production.

**Recommendation:** Use different secrets for development and production environments.
