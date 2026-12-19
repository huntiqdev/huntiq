# Localization and Language Testing

**Pillar:** 12 — Quality, Testing and Documentation Governance  
**Status:** PARTIALLY_IMPLEMENTED — locale resources and language-aware AI code exist; parity and translation quality are not established by automated tests.  
**Sources:** `frontend/src/lib/language/`, `frontend/src/context/LocaleContext.tsx`, `backend/ai/script.py`, `frontend/package.json`, `.github/workflows/webpack.yml`

## Source-Level Locale Support

The frontend includes English (`en`), Amharic (`am`), Tigrinya (`ti`), and Afaan Oromo (`or`) JSON resources and a locale context. The Python AI script contains language detection/reply logic for supported inputs. This does not prove every key is translated, language detection is reliable, or external Gemini responses preserve language in all cases.

## Test Evidence

No dedicated localization test files or locale-key parity check are wired into the frontend scripts or CI workflow. No translation review, runtime language-quality evaluation, or cross-locale browser run is recorded here. The existence of four JSON files is not proof of completeness or correctness.

## Verification Guidance

Check key parity and missing/empty values across all four resource files; inspect pluralization, number/date formatting, text expansion, Ethiopic rendering, and right-to-left assumptions where applicable. Smoke-test representative authentication, listing, search, membership, and error states per locale. Test AI language detection and translation separately from UI localization, recording fallbacks and provider availability.
