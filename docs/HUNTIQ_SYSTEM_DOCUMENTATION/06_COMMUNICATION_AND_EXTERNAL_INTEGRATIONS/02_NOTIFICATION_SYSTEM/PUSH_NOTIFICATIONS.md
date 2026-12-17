# DOC-06-02-02 | Push Notifications
**Pillar:** 06 | **Status:** UNVERIFIED | **Reviewed:** 2026-12-10

## Current State
The `notifications` table exists and stores in-app notification records.
A push_token column may exist (not fully traced). No push delivery mechanism confirmed in backend source.

Frontend: `useNotificationSound` hook exists — suggests frontend notification handling.
No Firebase/APNs/WebPush integration found in codebase.

## Implementation Gap
Current notifications are polling-based: frontend fetches via `GET /api/seller/notifications`.
No push notification to device when app is backgrounded.

## Future Requirement (P2)
Real push notifications:
1. User registers device push token (`POST /api/seller/push-token`)
2. Backend sends push on key events (new order, tier upgrade, etc.)
3. FCM for Android, APNs for iOS
4. PWA Web Push for browser
Requires: FCM/APNs credentials, service worker, push subscription management.
