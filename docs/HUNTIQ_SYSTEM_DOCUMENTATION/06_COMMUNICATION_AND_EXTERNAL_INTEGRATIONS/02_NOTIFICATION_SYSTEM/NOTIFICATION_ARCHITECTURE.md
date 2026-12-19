# Notification Architecture

**Pillar:** 06 — Communication and External Integrations  
**Status:** PARTIALLY_IMPLEMENTED — in-app notification records and APIs exist.  
**Sources:** `backend/internal/repository/seller_repo.go`, `user_repo.go`, `admin_finance_repo.go`, `backend/cmd/api/routes.go`

## In-app records

The application stores notification records in the `notifications` table. Buyer and seller routes list a user's records and mark a record read. Admin routes list, mark read, and create notifications, with route permission checks. The current schema is migration-driven; this page does not freeze a column count or treat historical schema snapshots as current.

The frontend fetches notifications through API clients when relevant UI actions run. No WebSocket, server-sent events, mobile push delivery, or general email-notification pipeline was found. Do not assume continuous polling or immediate delivery.

## Creation paths

Backend services create notifications for selected events, including order-request updates, membership decisions, and admin support/referral workflows. `POST /api/contact` attempts both an admin notification and an `abuse_reports` record; its handler does not surface failures from those writes.

SMS is used as a configurable OTP delivery path, not as a general notification channel. See the SMS and email documents for provider boundaries.
