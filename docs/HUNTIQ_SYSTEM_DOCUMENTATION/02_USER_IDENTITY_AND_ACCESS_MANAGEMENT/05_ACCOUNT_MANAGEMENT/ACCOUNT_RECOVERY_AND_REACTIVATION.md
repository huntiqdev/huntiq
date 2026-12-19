# Account Recovery and Reactivation

**Document ID:** 02/05/ACCOUNT_RECOVERY_AND_REACTIVATION  
**Pillar:** 02 — User Identity and Access Management  
**Status:** PARTIALLY_IMPLEMENTED; credential recovery and an administrator-reviewed appeal path exist. Phone unblocking and dormant-account reactivation are not established as user-facing workflows.

## Credential Recovery

Password recovery by phone OTP is documented in 02_AUTHENTICATION/ACCOUNT_RECOVERY.md. It is distinct from appealing a suspension or account restriction.

## Account Appeals

POST /api/appeals accepts user_id, appeal_type, reason, and optional product/document/evidence references. An authenticated caller's account ID overrides a supplied user ID; an unauthenticated submission must identify an existing user. Duplicate pending appeals can be rejected.

Admin appeal routes require the appeals permission. Review records an approval decision, notes, and action_taken. When an approved appeal concerns a ban or deactivation, the repository can reactivate the user, clear deactivation state, and restore suspended/revoked capabilities. For a listing-rejection appeal, it can approve the referenced rejected listing. The appeal outcome depends on the appeal type and approved action; it is not a universal account-reinstatement guarantee.

## Administrative Reactivation

Seller activation/deactivation is available through the sellers-permission route and requires national admin scope. Deactivation requires a reason and revokes active seller sessions. A separate membership account-status route also exists for administrators with sellers, trust_safety, or operations permission.

The current route tree does not expose a phone-unblock endpoint. The existence of a repository unblock method does not prove an administrator can invoke it over HTTP. No configurable one-hour automatic reactivation period or dormant-account reactivation policy was found.

Source anchors: backend/cmd/api/routes.go, backend/internal/handler/buyer_handler.go, backend/internal/handler/admin_operations_handler.go, backend/internal/handler/admin_handler.go, backend/internal/handler/membership_handler.go, backend/internal/repository/admin_operations_repo.go, and backend/internal/repository/admin_sub_security_repo.go.
