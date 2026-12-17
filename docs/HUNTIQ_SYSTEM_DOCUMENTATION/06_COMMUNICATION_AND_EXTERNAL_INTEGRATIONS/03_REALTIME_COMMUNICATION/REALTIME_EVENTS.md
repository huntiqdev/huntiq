# DOC-06-03-02 | Real-Time Events
**Pillar:** 06 | **Status:** NOT_IMPLEMENTED | **Reviewed:** 2026-12-10

## Current State
No real-time event system. Frontend polls for notifications.

## Events That Would Benefit from Real-Time Delivery
| Event | Current | Proposed |
|-------|---------|---------|
| New order request | Polling | WebSocket push |
| Order status change | Polling | WebSocket push |
| New message | N/A | WebSocket push |
| Tier upgrade complete | N/A | WebSocket push |
| Admin session revoked | N/A | WebSocket disconnect |
| Maintenance mode activated | N/A | WebSocket broadcast |

## Future Design
Events emitted via internal event bus → WebSocket broker → connected clients.
Server-Sent Events (SSE) as lighter alternative to full WebSocket.
