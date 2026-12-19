# Enquiries and Order Requests

**Document ID:** 04/04_LEAD_GENERATION  
**Pillar:** 04 — Central Broker and Opportunity System  
**Status:** IMPLEMENTED for listing enquiries

## Current workflow

POST /api/orders creates an order_requests record for an approved, available, unexpired listing. The route permits anonymous submissions and optional authentication. For authenticated buyers, the backend uses the account's profile contact information and buyer tier instead of caller-supplied identity fields. Requests include the listing, buyer details, optional message and offer price, and start in pending.

The listing owner receives an in-app notification and can review requests through seller order routes. The seller can move a request through contacted, accepted, declined, cancelled, or closed; buyers can cancel their own request while it is pending, contacted, or accepted. The legacy completed value is normalized to closed. Status changes are recorded in order_request_status_history.

## Limits and duplicate handling

The source does not define daily enquiry quotas by membership tier. Authenticated accounts have an hourly limit from platform_settings.enquiry_account_limit_per_hour, defaulting to 30 when unset. A per-listing duplicate cooldown is configurable through enquiry_duplicate_cooldown_minutes; when it is zero or absent, the code does not enforce that cooldown. Anonymous requests do not have the authenticated-account hourly count.

The service also checks listing availability, required buyer tier, valid Ethiopian phone format, and self-ordering conflicts. No seller SMS reminder or automatic lead expiry was found.

## Enquiry versus transaction

An enquiry is not a completed sale, lease, employment, settlement, or broker-fee event. Seller-reported agreement records are stored separately under transactions.tx_scope = reported_agreement and begin unverified with zero broker fee and seller proceeds. See [Transaction Status](../05_FINANCIAL_AND_PAYMENT_SYSTEM/06_TRANSACTION_MANAGEMENT/TRANSACTION_STATUS.md).

## Implementation references

- Route and handler: backend/cmd/api/routes.go, backend/internal/handler/seller_handler.go
- Validation and identity behavior: backend/internal/service/seller_service.go
- Request lifecycle, rate limit, history and notification: backend/internal/repository/seller_repo.go
- Schema consolidation: migration 060_solid_polymorphic_schema_consolidation.sql
