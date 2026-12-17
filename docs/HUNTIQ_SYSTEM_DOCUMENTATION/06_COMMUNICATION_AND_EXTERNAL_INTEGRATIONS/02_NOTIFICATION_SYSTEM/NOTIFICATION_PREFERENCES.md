# DOC-06-02-05 | Notification Preferences
**Pillar:** 06 | **Status:** NOT_IMPLEMENTED | **Reviewed:** 2026-12-10

## Current State
No user notification preferences system exists. All notifications are delivered without opt-out.

## Current Behavior
- In-app notifications: always delivered to notifications table
- SMS OTPs: always sent (no opt-out for security-critical OTPs)
- Admin notifications: platform-wide or role-targeted, no per-admin preference

## Future Requirement (P3)
Allow users to configure:
- Email notification frequency (immediate/daily/weekly/never)
- SMS notification types (OTP only / also transactional)
- Push notification categories (new messages, order updates, tier changes)
Stored in `users.notification_preferences` JSONB column (proposed).
