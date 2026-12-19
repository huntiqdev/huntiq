# API Versioning

**Pillar:** 10 — Application and API Architecture  
**Status:** UNVERSIONED — the checked-in route surface has no public version prefix or negotiated API version.  
**Sources:** `backend/cmd/api/routes.go`, `backend/internal/database/migrations/`, `backend/ai/policy.json`

## Current Route Surface

Application routes are registered under `/api` without `/v1` or another version segment. Some routes have compatibility aliases, but aliases do not constitute a general backward-compatibility policy. No version header negotiation was found in route registration.

The same repository contains frontend and backend source, but that does not establish that deployments always release them together or that external consumers do not exist. No OpenAPI versioned specification or supported-client policy was found in the reviewed source.

## Independent Version Signals

Database migrations use their own numbered sequence, with checked-in migration files through 078 at this audit point. AI policy metadata, where present, versions AI policy independently from HTTP routes. Neither number is the API version, and the applied production migration state was not queried.

## Compatibility Work

Before changing a response or route, identify known clients and the owning handler. If incompatible consumers need overlapping support, introduce and document an explicit versioned contract, sunset window, and verification plan. No such general transition policy is currently established by source.
