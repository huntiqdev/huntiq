# Account Status Restrictions

**Document ID:** 02/05/ACCOUNT_SUSPENSION  
**Pillar:** 02 — User Identity and Access Management  
**Status:** PARTIALLY_IMPLEMENTED; administrator account activation, abuse-report actions, and appeal review exist. A complete automated suspension policy is not established.

## Current Administrative Paths

- PUT /api/admin/sellers/:id/active requires the sellers permission. Deactivation requires a reason and national admin scope. It updates the seller account's is_active state; the service also revokes the seller's active sessions.
- PUT /api/admin/membership/accounts/:id/status accepts is_active and reason and is protected by sellers, trust_safety, or operations permission.
- Trust/safety administrators can review abuse reports. The review service can revoke sessions when an action is recorded as suspended or banned.

These paths have different role, scope, and audit behavior. They should not be described as one uniform suspension workflow.

## Effects and Limits

Public listing queries require the seller account to be active, so inactive sellers' listings are excluded from those results. The source reviewed here does not show that every deactivation pauses product rows, cancels enquiries, freezes membership time, or sends an SMS notice.

OTP phone blocking is a separate authentication abuse control and does not itself mean the user account was suspended. A generalized automated fraud score or automatic account-suspension policy was not found in the reviewed code.

## Appeals

POST /api/appeals creates an appeal record with user ID, appeal type, reason, and optional evidence references; authenticated callers cannot appeal as another account. Admin review requires the appeals permission. Approved appeals of ban/deactivation can reactivate the associated account and restore suspended/revoked capabilities. A listing-rejection appeal can restore a rejected listing. Other appeal types do not imply those actions.

Source anchors: backend/cmd/api/routes.go, backend/internal/handler/admin_handler.go, backend/internal/handler/admin_operations_handler.go, backend/internal/handler/buyer_handler.go, backend/internal/service/admin_service.go, backend/internal/repository/admin_repo.go, backend/internal/repository/admin_operations_repo.go, and backend/internal/repository/product_repo.go.
