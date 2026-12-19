# Repository Layer

**Pillar:** 10 — Application and API Architecture  
**Status:** IMPLEMENTED as a major persistence pattern; not every database call is asserted to live in a repository.  
**Sources:** `backend/internal/repository/`, `backend/internal/service/`, `backend/internal/database/db.go`

Most domain persistence is implemented in repository packages using injected `pgxpool.Pool` connections and handwritten SQL. Services coordinate business rules and call repository methods; handlers parse requests and map results to HTTP responses. Some startup, worker, or specialized code may execute SQL directly, so “all SQL lives in repositories” is not a verified invariant.

There is no ORM in `backend/go.mod`. Repository interfaces and boundaries vary across domains; the prior exhaustive repository/table matrix was incomplete and should not be treated as authoritative. Use the package and migration source for the domain under review.
