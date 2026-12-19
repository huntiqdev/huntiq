# Contact Privacy and Enquiry Access

**Document ID:** DOC-04-07  
**Pillar:** 04 — Central Broker and Opportunity System  
**Review date:** 2026-12-19  
**Status:** `PARTIALLY_IMPLEMENTED`

## Listing contact visibility

The listing privacy flow supports owner-controlled phone visibility. A phone can be private, public, or available after owner approval of an authenticated request. Public listing responses redact private contact information and precise coordinates. The current implementation is documented in [Contact Privacy Implementation](../12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/12_FINAL_SYSTEM_AUDIT/TRUST_ENTITLEMENTS_ADVANCEMENT_AUDIT.md) and is implemented through product/contact handlers, services, repositories, and migration 067.

The contact-request API is registered in `backend/cmd/api/routes.go`:

- `GET|PUT /api/contact-preferences`
- `POST /api/contact-requests`
- `GET /api/contact-requests/incoming|mine`
- `PUT /api/contact-requests/:id/decision`
- `GET /api/contact-requests/:id/phone`

Changing privacy preferences can revoke prior requests. Approved retrieval is audited and returned with `Cache-Control: private, no-store`. Contact requests do not provide a general in-platform messaging or email-delivery system.

## Order requests are a separate path

`POST /api/orders` creates a shared order-request record and accepts optional authentication. Seller order review/update uses authenticated seller routes. Acceptance changes enquiry state; it does not by itself establish which phone or email fields are released in every client view. Use the contact/privacy handlers and their response DTOs as the authority for current disclosure behavior.

The current source does not establish the older claims of a universal 48-hour response deadline, automatic expiry for suspended users, tier-based daily lead quotas, lead-level commission locking, or contact exchange through a dedicated `/api/leads` endpoint.

## Safety and status

The contact-request workflow and order-request workflow are partially implemented. Runtime database rollout, browser behavior, and end-to-end privacy tests were not verified in this repository review. See [broker business rules](13_BROKER_BUSINESS_RULES.md), [security status](../08_SECURITY_AND_COMPLIANCE/SECURITY_AUDIT_AND_REMEDIATION_STATUS.md), and the [implementation status register](../12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/10_MASTER_REGISTERS/IMPLEMENTATION_STATUS_REGISTER.md).
