# Accessibility

**Pillar:** 10 — Application and API Architecture  
**Status:** UNVERIFIED — source includes UI primitives and ARIA attributes, but no application-wide accessibility audit has been recorded.  
**Sources:** `frontend/src/app/layout.tsx`, `frontend/src/components/ui/`, `frontend/eslint.config.mjs`, `frontend/package.json`

The app uses native React/HTML controls and shared UI components, but this page does not certify their keyboard behavior, naming, focus management, contrast, or screen-reader output. The root document currently renders `lang="en"`; the locale context changes displayed text but does not update the document language attribute in the reviewed source. Do not claim that assistive technology receives the selected locale.

`eslint-config-next` is included in the frontend lint configuration, but no dedicated axe/Lighthouse page audit or accessibility browser suite is wired into `package.json` or CI. No WCAG review, keyboard-only walkthrough, screen-reader result, or reduced-motion verification was found.

For a conformance claim, state the WCAG version/level, pages and locales checked, browser/assistive-technology combinations, findings, and date. Verify form labels and errors, dialogs, focus visibility/order, zoom/reflow, contrast, and language changes on representative public and authenticated journeys.
