# DOC-06-04-02 | LinkedIn Login
**Pillar:** 06 | **Status:** NOT_IMPLEMENTED | **Reviewed:** 2026-12-10

## Current State
LinkedIn OAuth login is NOT implemented. Zero OAuth routes, handlers, or LinkedIn API client found.

## Evidence
- No `linkedin` or `oauth` in backend route registrations
- `social_links.linkedin` field on products is a free-text URL only
- Taxonomy includes "LinkedIn B2B Lead Generation" as a category leaf (SYS_GIG)
- Language files have `ui.linkedin_profile` key for the product form input label

## What Exists
Product social links field: `products.social_links.linkedin` — stores a LinkedIn profile URL as plain text.
No OAuth flow, no token exchange, no profile data import.

## Future Requirement (PLANNED, P2)
LinkedIn OAuth 2.0 login:
1. User clicks "Sign in with LinkedIn" → redirect to LinkedIn OAuth
2. LinkedIn returns authorization code
3. Backend exchanges for access token
4. Import: name, email, profile photo
5. Create or link HUNTIQ account
6. Store `users.social_links.linkedin` = profile URL
7. PKCE required for security

## Privacy Considerations
LinkedIn grants scopes explicitly. Only `r_liteprofile` and `r_emailaddress` should be requested initially.
