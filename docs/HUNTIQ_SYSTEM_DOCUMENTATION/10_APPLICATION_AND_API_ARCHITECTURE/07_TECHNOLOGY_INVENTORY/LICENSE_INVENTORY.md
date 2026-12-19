# License Inventory

**Pillar:** 10 — Application and API Architecture  
**Status:** UNVERIFIED — dependency manifests were reviewed, but no generated SBOM or license-compliance scan is checked in.  
**Sources:** `backend/go.mod`, `backend/go.sum`, `frontend/package.json`, `frontend/package-lock.json`, CI workflow

## Evidence and Limits

The manifests identify declared dependencies, and the lockfiles identify resolved dependency trees. They do not by themselves provide a complete license inventory for direct and transitive dependencies, bundled runtime assets, system packages, or deployed container layers. No license-reporting tool or output was found in the checked-in CI workflow.

The repository contains a Go API, Next.js frontend, PostgreSQL migration sources, and a standard-library Python script. The final backend container and any production frontend/container images must be inventoried separately because they may include packages not represented by the application manifests.

## Compliance Evidence Needed

Before making a distribution or copyleft posture claim, generate an SBOM/license report for the exact release artifacts, review notices and attribution requirements, include container operating-system packages, and record exceptions and legal review. No conclusion that all dependencies are permissively licensed is asserted by this source-only page.
