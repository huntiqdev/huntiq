# Bot and Automated Abuse

**Pillar:** 08 — Security and Compliance  
**Status:** PARTIALLY_IMPLEMENTED — route-level rate limits exist; automated bot scoring and traffic challenge are not established.  
**Sources:** `backend/cmd/api/routes.go`, `backend/internal/middleware/`

The API applies several in-process IP-keyed rate limiters. Uploads use a per-user key when authenticated and otherwise an IP key. Limits and covered paths vary; see the route setup and API rate-limit register for current values. These limiters do not provide distributed coordination across API instances unless the limiter implementation is separately configured to do so.

No CAPTCHA, client fingerprint scoring, behavioral graph detection, or bot-management integration was found in the reviewed application source. Cloudflare or other edge bot controls are not established by the presence of geolocation headers. IP rotation, shared NAT, and multi-instance limits remain considerations; no abuse prevention guarantee is claimed.
