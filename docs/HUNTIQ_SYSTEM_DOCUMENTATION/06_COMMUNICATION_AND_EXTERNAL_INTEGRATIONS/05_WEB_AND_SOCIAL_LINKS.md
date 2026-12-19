# Listing Web and Social Links

**Document ID:** DOC-06-05  
**Pillar:** 06 — Communication and External Integrations  
**Status:** PARTIALLY_IMPLEMENTED  
**Reviewed:** 2026-12-19

## Listing links

Listings store external links in `products.social_links` JSONB and a separate `products.custom_url` value. The seller form and product page use these fields for website, LinkedIn, portfolio, application, Telegram, YouTube, and TikTok links or handles. `custom_url` is rendered as an external website link; it is not a HUNTIQ route slug.

The backend permits external links on announcements for all account tiers. For other listing types, it checks the seller tier. The product update path applies the same category of check. Sellers submit the values themselves; HUNTIQ does not verify that they control the linked account or website.

## URL checks and limits

`sanitizeExternalURL` trims input, rejects certain dangerous schemes and control/HTML characters, adds `https://` when no HTTP scheme is supplied, requires a host, and limits the URL to 500 characters. It permits both `http` and `https` and does not restrict hosts or resolve addresses. It is a URL-format check, not an SSRF defense; these links are stored and shown to users rather than fetched by the backend.

The product page applies a separate browser-side check before rendering external anchors and permits only HTTP(S) URLs. This does not establish trustworthiness of the destination.

## Account-level fields

Migrations add `users.social_links` and `users.custom_url`, but the inspected application code does not implement a user-facing profile-link management workflow for these fields. LinkedIn OAuth and profile import are also absent; see [LinkedIn Login](04_EXTERNAL_SERVICE_INTEGRATIONS/LINKEDIN_LOGIN.md).

## Implementation references

- Schema: `backend/internal/database/migrations/027_products.sql`, `036_users.sql`, and `041_schema_integrity_and_sequences.sql`
- Backend validation and tier rules: `backend/internal/service/product_service.go`
- Listing form: `frontend/src/components/seller/ProductForm.tsx`
- Product link rendering: `frontend/src/app/products/[id]/page.tsx`
