# Environment Configuration

**Pillar:** 11 — Infrastructure and Operations  
**Status:** PARTIALLY_IMPLEMENTED — configuration is read from environment and database settings; deployment values are unverified.  
**Sources:** `backend/internal/config/config.go`, `backend/cmd/api/routes.go`, `backend/internal/ai/script.py`, `backend/cmd/api/main.go`

## Configuration sources

- Environment values configure JWT/OTP secrets, database, URLs, SMS/NIDP/Gemini providers, upload directory, proxy trust, and development feature flags.
- `platform_settings` holds selected runtime settings such as maintenance/payment mode.
- `backend/ai/policy.json` is loaded at Python startup, but its many policy declarations are not a general runtime allow/deny engine; see Pillar 07.
- Code constants define route rate limits and upload-handler size.

## Relevant runtime caveats

`APP_ENV=development` enables development behavior. The OTP console and payment simulator additionally require their specific enable flags and test-account restrictions. Do not treat `APP_ENV` alone as authorization to expose those routes.

`UPLOAD_DIR` defaults to `./uploads`. `MAX_UPLOAD_MB` is parsed with a default of 20 but is not passed into the route's `UploadHandler`; `main.go` currently supplies a hard-coded 20 MB limit.

The checked-in backend image does not package Python or the AI script/policy. AI deployment requires those files and a Python runtime even though `GEMINI_MODEL` and `GEMINI_API_KEY` are configurable.

Actual production secrets, `DATABASE_URL` SSL parameters, proxy CIDRs, storage persistence, and provider credentials were not inspected.
