# Real-Time Events

**Pillar:** 06 — Communication and External Integrations  
**Status:** NOT_IMPLEMENTED for server-pushed real-time events in the reviewed source.  
**Sources:** notification routes in `backend/cmd/api/routes.go`; backend/frontend source search for WebSocket, SSE, and EventSource implementations

Notification APIs allow clients to fetch and mark in-app records as read. This is request/response delivery; it does not establish continuous polling or event push. No implemented event bus, WebSocket broker, or server-sent event endpoint was found.

| Event | Current evidence |
|---|---|
| Order-request updates | Persisted workflow and in-app notification records; fetched through HTTP APIs |
| Admin notifications | Persisted records and permission-gated HTTP APIs |
| Direct messages | No live chat workflow established |
| Push to disconnected devices | No delivery mechanism found |

A future real-time design should be documented separately after an implementation is approved.
