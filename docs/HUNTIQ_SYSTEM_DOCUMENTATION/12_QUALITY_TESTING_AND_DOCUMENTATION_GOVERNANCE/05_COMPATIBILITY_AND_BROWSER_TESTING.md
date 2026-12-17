# Compatibility and Browser Testing

**Source:** frontend dependency matrix (`frontend/package.json`), rendering strategy (`SERVER_SIDE_RENDERING.md`), translation-file conventions

## Compatibility Determinants

The browser support envelope is dictated by the shipped stack:

| Determinant | Constraint |
|-------------|-----------|
| React 19 + Next.js 16 | Requires evergreen browsers; no IE/legacy-Polyfill path exists |
| Tailwind 3.4 utility output | Modern CSS features (custom properties, grid/flex) — evergreen baseline |
| Ethiopic text rendering (am/ti) | Depends on OS-level Ge'ez script font availability; UI must tolerate wide glyph metrics (historical short-label overflow defect proves the risk) |
| WebAuthn admin passkeys | Requires platform authenticator support in the browser; older/some desktop browsers lack it, which degrades admin login rather than the public site |
| No WebSocket/streaming features | No long-lived connection requirements, so proxy/CDN compatibility is broad |

## Testing Performed

Browser validation during sprints was manual and targeted at Chromium-class browsers used by the development team (home page flows, GPS location search, language switching, admin console navigation). No cross-browser matrix, device-lab pass, or automated visual-regression suite has been recorded, and no compatibility bug list exists beyond the fixed defects already documented elsewhere.

## Recommended Compatibility Baseline

1. Support target: latest two majors of Chrome, Edge, Firefox, Safari (desktop + Android/iOS Safari for mobile web).
2. Verify per release: home discovery flow, listing wizard (including GPS permission prompts), passkey admin login on at least one non-Chromium browser, and Ethiopic glyph layout for am/ti locales.
3. Record any intentional drop (e.g., passkey-requiring pages) in the gap register with the user-facing fallback documented.
