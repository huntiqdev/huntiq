# Compatibility and Browser Testing

**Pillar:** 12 — Quality, Testing and Documentation Governance  
**Status:** UNVERIFIED — the checked-in repository does not define a supported-browser matrix or automated browser suite.  
**Sources:** `frontend/package.json`, `frontend/src/app/`, `frontend/src/components/`, `.github/workflows/webpack.yml`

## Current Evidence

The frontend is built with Next.js, React, TypeScript, and Tailwind. The repository does not contain Playwright/Cypress browser tests or a CI browser-matrix job. No dated cross-browser/device validation record was found in the checked-in source. Therefore browser compatibility and responsive behavior are not certified by this document.

WebAuthn/passkey availability depends on the browser and authenticator; a user-facing fallback and supported platform matrix should be verified for the actual login flow. Ethiopic text rendering also depends on browser and operating-system fonts. These are test considerations, not a declared support guarantee.

## Verification Record

Product owners should define the supported browser/OS versions and mobile targets. For each release check the key registration, listing, search, membership, contact, and admin/passkey journeys on that matrix, then record browser version, device/viewport, locale, environment, commit, and outcome. No such current run is claimed here.
