# DOC-06-02-01 | Notification Architecture
**Pillar:** 06 | **Status:** IMPLEMENTED | **Reviewed:** 2026-12-10

## Notification Table
`notifications` (11 columns): user_id, title, message, type(info/warning/success/error), is_read, target_role, created_at, ...

## Current Notification Channels
1. **In-app** — stored in `notifications` table, polled by frontend
2. **SMS** — via `SMSManager` for OTP delivery (not general notifications)

## Notification Creation
Admin creates via `adminSvc.CreateNotification(ctx, title, message, type, targetRole)`
Triggered by: withdrawal requests, system events

## Endpoints
```
GET /api/seller/notifications              → List own notifications
PUT /api/seller/notifications/:id/read    → Mark as read
GET /api/buyer/notifications              → List own notifications  
GET /api/admin/notifications             → List admin notifications
```

## Gaps
- No push notification delivery found (table exists, `push_token` column may be planned)
- No email notification for marketplace users
- No WebSocket push (polling only)
