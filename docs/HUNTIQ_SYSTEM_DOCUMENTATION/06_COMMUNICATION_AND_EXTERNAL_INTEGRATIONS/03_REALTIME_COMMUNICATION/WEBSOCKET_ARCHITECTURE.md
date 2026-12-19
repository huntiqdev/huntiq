# WebSocket Architecture

**Pillar:** 06 — Communication and External Integrations  
**Status:** NOT_IMPLEMENTED in the reviewed backend/frontend source.  
**Sources:** `backend/cmd/api/routes.go`; repository search for WebSocket upgrade handlers and clients

No WebSocket upgrade route, connection manager, or frontend WebSocket client was found in the reviewed source. Notification records are fetched through HTTP APIs. No connection-level session revocation or multi-instance message routing should be assumed.

If a WebSocket feature is approved, its design must specify authentication during upgrade, authorization per event, resource limits, heartbeat/timeout behavior, session-revocation handling, and cross-instance delivery. These are prospective requirements, not implemented acceptance evidence.
