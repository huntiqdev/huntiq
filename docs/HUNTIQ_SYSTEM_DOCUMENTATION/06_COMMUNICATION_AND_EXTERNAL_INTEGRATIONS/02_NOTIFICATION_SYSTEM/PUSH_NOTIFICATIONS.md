# Push Notifications

**Pillar:** 06 — Communication and External Integrations  
**Status:** NOT_IMPLEMENTED in the reviewed source.  
**Sources:** `backend/cmd/api/routes.go`, `frontend/src/hooks/useNotificationSound.ts`, repository search for push delivery

The application has in-app notification records and APIs. The frontend `useNotificationSound` hook concerns local sound behavior; it is not evidence of browser or mobile push delivery. No push-token registration route, FCM/APNs/Web Push sender, or push subscription workflow was found in the reviewed backend/frontend source.

No device-background delivery or push reliability behavior is documented as implemented. Future push support would need device subscription management, provider credentials, user controls, and delivery/revocation handling.
