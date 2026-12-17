# Accessibility Testing

**Source:** frontend stack (`frontend/package.json`), accessibility practices in `10_APPLICATION_AND_API_ARCHITECTURE/03_FRONTEND_NEXTJS/ACCESSIBILITY.md`

## Current Posture

No accessibility testing tooling is installed: the frontend dev dependencies contain ESLint/TypeScript/Tailwind only — no axe, jest-axe, Lighthouse CI, or `eslint-plugin-jsx-a11y`. No WCAG conformance audit or screen-reader pass has been recorded.

## Existing Accessibility Strengths to Preserve Under Test

When accessibility testing is added, the baseline behaviors already present (documented in the frontend accessibility doc) are the assertions to lock in:

| Baseline | Why It Matters for Testing |
|-----------|----------------------------|
| Semantic HTML primitives in `components/ui/` (form/label/button) | Keyboard and assistive-technology traversal should pass without ARIA repair |
| Root layout sets document language to the active locale | Screen readers must switch pronunciation per locale switch |
| lucide-react SVG icons with labeled interactive icon buttons | Name-resolution checks for icon-only controls |
| Text-rendered errors (not color-only states) | Error-state announcements are testable via content queries |
| Ethiopic glyph support with fixed-width short locale slots | Visual regression must catch slot overflow regressions like the historical `ቋንቋ` defect |

## Recommended Test Layer

1. **Static**: add `eslint-plugin-jsx-a11y` to the existing ESLint config and include it in `npm run lint`.
2. **Automated audit**: run axe-core (or Lighthouse accessibility) in CI against built pages for the home, product detail, create-listing wizard, and admin login flows.
3. **Manual protocol**: quarterly keyboard-only completion of the listing wizard and AI chat panel, plus one screen-reader pass per locale change control.

Each layer should file findings into the documentation gap register (`11_DOCUMENTATION_VALIDATION/DOCUMENTATION_GAP_REGISTER.md`) until closed.
