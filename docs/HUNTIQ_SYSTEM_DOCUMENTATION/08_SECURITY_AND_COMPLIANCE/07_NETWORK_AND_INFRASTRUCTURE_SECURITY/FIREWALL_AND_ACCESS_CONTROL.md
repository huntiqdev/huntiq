# Firewall and Access Control

**Pillar:** 08 — Security and Compliance  
**Status:** PARTIALLY_IMPLEMENTED — application route authorization exists; infrastructure firewall state is unverified.  
**Sources:** `backend/cmd/api/routes.go`, `backend/internal/middleware/`, `backend/Dockerfile`

Access requirements are route-specific. Admin routes commonly combine authenticated admin sessions, passkey-session enforcement, an active geographic assignment, and a route permission. Buyer/seller route groups apply their own authentication and capability checks. A generic role-to-route table would hide these differences; see the API register and administration report for current route evidence.

The checked-in Dockerfile exposes port 8080, but repository configuration does not establish which networks can reach a deployed backend, PostgreSQL, or Redis. There is no verified production firewall or reverse-proxy allowlist in the repository. Operators should restrict database and backend ports to required application/proxy networks and verify those rules in the deployed environment.

Redis is an optional cache backend with in-memory fallback. Its network exposure and authentication are deployment responsibilities; no Redis rate-limiter role is claimed here.
