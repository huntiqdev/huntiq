# Notification Preferences

**Pillar:** 06 — Communication and External Integrations  
**Status:** NOT_IMPLEMENTED for notification-channel preferences in the reviewed source.  
**Sources:** `backend/internal/models/contact.go`, `backend/internal/handler/contact_privacy_handler.go`, `backend/cmd/api/routes.go`

No user setting for notification categories, email frequency, push delivery, or transactional SMS opt-out was found. OTP transport is selected through `otp_gateway`; that is a platform setting, not a per-user preference.

The separate contact preference API controls phone visibility and phone-access requests. It does not control notification delivery. No `users.notification_preferences` implementation was found.

Any future notification preferences need a separate approved design for security-critical OTP messages, transactional notices, and optional marketing messages.
