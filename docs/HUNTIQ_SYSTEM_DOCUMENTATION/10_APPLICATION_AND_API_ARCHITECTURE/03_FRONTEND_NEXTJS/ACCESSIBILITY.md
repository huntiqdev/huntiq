# Accessibility

**Source:** `frontend/src/components/ui/`, `frontend/src/app/layout.tsx`

## Accessibility Baseline

HUNTIQ's frontend is built on semantic React components styled with Tailwind CSS. No dedicated accessibility library or automated accessibility testing tool is installed in `package.json`.

## Applied Practices

| Practice | Implementation |
|----------|---------------|
| Semantic HTML | Forms use real `<form>`, `<label>`, `<button>` elements from `components/ui/` primitives |
| Icon accessibility | lucide-react icons render as accessible SVGs; interactive icon buttons carry `aria-label` text |
| Keyboard navigation | Standard HTML interactive elements preserve tab order; modals trap focus via the shared modal primitive |
| Language attribute | Root layout sets the document language to the active locale (en/am/ti/or) |
| Color and contrast | Tailwind palette defaults; dark/light variants where used keep text contrast |
| Load feedback | Loading spinners announce busy state; errors render as text, not color-only indicators |
| Ethiopic text | Amharic/Tigrinya glyphs supported via system Unicode fonts; short-locale labels sized for 2-character slots (fixed after the `ቋንቋ` overflow defect) |

## Multilingual Accessibility Considerations

- The language selector exposes localized language names and short codes readable by screen readers.
- Directionality: all four supported languages are left-to-right; no RTL handling is required.
- Translation keys live under `src/lib/language/{en,am,ti,or}.json`; UI copy is never hard-coded, keeping localized labels consistent.

## Not Implemented

| Capability | Status |
|-----------|--------|
| Automated accessibility CI checks (axe, Lighthouse) | ❌ Not configured |
| WCAG conformance audit | ❌ Not performed |
| Screen reader smoke-test pass | ❌ Not documented |
| Reduced-motion media query handling | ⚠️ Tailwind defaults only |

## Recommended Improvements

1. Add `eslint-plugin-jsx-a11y` to the ESLint config used by `npm run lint`.
2. Run Lighthouse accessibility audits for the home, product detail, and seller create-listing flows.
3. Verify focus management in the AI chat panel and category wizard (keyboard-only completion).
