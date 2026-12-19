# Validation Architecture

**Pillar:** 10 — Application and API Architecture  
**Status:** PARTIALLY_DOCUMENTED — validation is distributed across handlers, services, middleware, and database constraints.  
**Sources:** `backend/internal/handler/`, `backend/internal/service/`, `backend/internal/middleware/`, migration chain

Fiber parses request bodies into endpoint-specific structs. Handlers and services apply field and business checks where implemented; there is no one global validation schema enforcing every route. Database constraints provide additional checks for selected fields, but not every business rule is represented as an enum or constraint.

The AI chat handler rejects an empty message and truncates input to 2,000 characters before calling the service. Product image upload checks size and JPEG/PNG/WebP signatures. OTP paths have separate purpose, expiry, and attempt rules.

The Fiber application sets a 22 MiB request body limit. For any other field or endpoint, consult its handler/service and corresponding migration; examples in older versions were illustrative, not universal contracts.
