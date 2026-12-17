# DOC-06-03-01 | WebSocket Architecture
**Pillar:** 06 | **Status:** NOT_IMPLEMENTED | **Reviewed:** 2026-12-10

## Current State
WebSocket is NOT implemented in HUNTIQ. Zero occurrences of WebSocket, ws.Upgrade, or gorilla/websocket found in the backend source.

## Evidence
Searched: `grep -rn "websocket|WebSocket|ws.Upgrade"` → zero matches in `backend/`.

## Communication Model
HUNTIQ currently uses pure HTTP REST (polling for notifications).

## Future Requirement (P2)
If real-time communication is needed:
1. Fiber supports WebSocket via `github.com/gofiber/websocket/v2`
2. Authentication: validate JWT/session token on upgrade
3. Use cases: live notifications, order status updates, messaging
4. Scaling: requires sticky sessions or Redis pub/sub for multi-instance

## Acceptance Criteria
1. WebSocket connection authenticated via valid JWT or session cookie
2. Session revocation propagated to WebSocket connection within 30 seconds
3. Connection survives network interruption with exponential backoff reconnect
4. Admin can see active WebSocket connections in security console
