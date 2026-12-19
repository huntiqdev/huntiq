# DOC-06-01-03 | Message Access and Privacy
**Pillar:** 06 | **Status:** PARTIALLY IMPLEMENTED | **Reviewed:** 2026-12-17

## Order Request Privacy
- Buyer phone revealed to seller when order is accepted
- Seller phone is private by default on listing detail. Owners may opt into public phone visibility or approve a request; approved retrieval is authenticated and audited.
- Order request messages visible to both parties and platform admins

## Notification Privacy
Notifications scoped to individual users. Admins can send platform-wide notifications.
`notifications.user_id` scopes delivery.

## Contact Form
Contact form submissions stored as abuse reports for audit. Admin-visible.
Not visible to other users.

## Future Considerations
Real-time messages would require: end-to-end encryption assessment, message retention policy, GDPR-compliant deletion, moderator access policy.
The phone privacy workflow does not provide in-app messaging, email privacy settings or contact-request notifications.
