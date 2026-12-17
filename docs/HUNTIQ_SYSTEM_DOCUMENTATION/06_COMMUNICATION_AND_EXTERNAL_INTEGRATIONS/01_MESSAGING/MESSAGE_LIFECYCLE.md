# DOC-06-01-02 | Message Lifecycle
**Pillar:** 06 | **Status:** PARTIALLY_IMPLEMENTED | **Reviewed:** 2026-12-10

## Current: Order Request Messaging
```
Buyer submits order request with message → stored in order_requests.message
Seller views in dashboard → responds via status update + seller_note
Buyer sees status change via notifications
```

## Notification Delivery
In-app notifications stored in `notifications` table.
`GET /api/seller/notifications`, `PUT /api/seller/notifications/:id/read`
`GET /api/buyer/notifications`, `PUT /api/buyer/notifications/:id/read`

## Admin Notifications
`adminSvc.CreateNotification()` — creates admin-visible notifications for events like withdrawal requests.

## Contact Form
`POST /api/contact` → creates admin notification + stores as low-priority abuse report for audit trail.
Name, email, message required.
