# Accessibility Testing

**Pillar:** 12 — Quality, Testing and Documentation Governance  
**Status:** UNVERIFIED — no accessibility audit result is recorded; CI runs lint, type checking, build, and Go tests.  
**Sources:** `frontend/package.json`, `frontend/eslint.config.mjs`, `.github/workflows/webpack.yml`, frontend routes/components

## Current Evidence

The frontend uses `eslint-config-next`, whose linting can catch selected accessibility-related code patterns. The repository does not wire a dedicated axe/Lighthouse audit or browser accessibility test into its scripts or CI workflow. No dated WCAG conformance review, keyboard-only assessment, or screen-reader test result was found.

Presence of semantic elements, labels, or locale attributes in selected components is not proof that all pages meet an accessibility standard. Accessibility remains unverified across the application.

## Verification Work

For representative public, seller, buyer, and admin journeys, record keyboard reachability, focus order and visibility, form labels/errors, dialog behavior, contrast, zoom/reflow, language attributes, and screen-reader output. Add automated page audits where useful, but keep manual assistive-technology review in the acceptance record. State the WCAG version/level and tested routes for any conformance claim.
