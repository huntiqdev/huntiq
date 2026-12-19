# LinkedIn Login

**Document ID:** DOC-06-04-02  
**Pillar:** 06 — Communication and External Integrations  
**Status:** NOT_IMPLEMENTED  
**Reviewed:** 2026-12-19

## Current state

The inspected backend and frontend contain no LinkedIn OAuth login flow, callback route, token exchange, account-linking flow, or LinkedIn API client. Users cannot sign in to HUNTIQ with LinkedIn or import profile data through LinkedIn.

The implemented LinkedIn-related product behavior is listing-level: sellers can add a LinkedIn URL to `products.social_links`, subject to the listing's external-link rules. `users.social_links` exists in the schema, but the inspected code contains no LinkedIn login or profile-import workflow using it.

## Future proposal

If LinkedIn login or account linking is approved, document its consent, scope, callback, token storage, unlinking, account collision, deletion, and provider-failure behavior before implementation. Do not infer supported OAuth scopes or profile data access from this page; LinkedIn platform requirements must be confirmed at implementation time.

## Evidence inspected

- Route registrations: `backend/cmd/api/routes.go`
- Product social-link field and persistence: `backend/internal/models/product.go`, `backend/internal/repository/product_repo.go`
- Listing form: `frontend/src/components/seller/ProductForm.tsx`
- Product page link rendering: `frontend/src/app/products/[id]/page.tsx`
