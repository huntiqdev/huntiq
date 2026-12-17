# DOC-06-05 | Web and Social Links
**Pillar:** 06 | **Status:** IMPLEMENTED | **Reviewed:** 2026-12-10

## Product Social Links
`products.social_links` JSONB field stores external links for listings:
- `linkedin` — LinkedIn profile or job post URL
- `portfolio` — Portfolio website URL
- `website` — Business website URL
- `application_url` — Job application URL

Frontend: `ProductForm.tsx` renders input fields for each.
Validation: `sanitizeExternalURL()` and `ValidateImageURL()` check for SSRF risk.

## User Social Links
`users.social_links` JSONB field — currently populated by user, no OAuth integration.

## Allowed External URLs
Validated via `ValidateMediaOrDocURL()` in `pkg/validations/image_url.go`:
- HTTPS required (except localhost in dev)
- No private/loopback IPs (SSRF prevention)
- No data: or file:// URLs
- No path traversal sequences

## Custom URL (Ultra)
`products.custom_url` — custom URL slug for Ultra workspace listings.
`users.custom_url` — user's custom profile URL (unused in current frontend).
