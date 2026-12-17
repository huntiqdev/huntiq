# Localization and Language Testing

**Source:** `frontend/src/lib/language/{en,am,ti,or}.json`, language detection and localized reply banks in `backend/ai/script.py`, locale handling components (`Header.tsx`, `LanguageSelector.tsx`)

## Supported Language Set

| Code | Language | Script | Notes |
|------|----------|--------|-------|
| `en` | English | Latin | Default/fallback |
| `am` | Amharic | Ge'ez | Default when Ge'ez markers tie |
| `ti` | Tigrinya | Ge'ez | Distinguished from am via marker scoring |
| `or` | Afaan Oromo | Latin | `om` alias normalized to `or` |

## Localization Surface Inventory

| Surface | Localization Mechanism |
|---------|----------------------|
| Frontend UI copy | JSON key files per locale, read by components; never hard-coded copy |
| Language selector labels | Localized names plus 2-character short labels sized for fixed UI slots |
| AI fast-path replies | Pre-written localized banks: greeting, compliment, appreciation, acknowledgement, capability, goodbye, privacy, rejection (per reason), clarification, suggestions |
| AI browse labels | `formatBrowseLabel()` producing locale-correct browse buttons including rent-vs-sale variants |
| AI Gemini replies | Language preservation policy (`preserve_user_language: true`) with detected language passed in the chat request |
| Category names | Four-language name columns in `category_hierarchy` with alias/i18n enrichment migrations |

## Testing Performed (Recorded)

| Check | Result Recorded |
|-------|-----------------|
| Locale JSON parity | Key placement defects found (keys added to `nav` section while components read `ui`) and fixed across all four files (`d1dd0e5`) |
| Short-label correctness | Wrong labels (`en='LN'`, oversized `am='ቋንቋ'`) replaced with proper keys across files (`dc3e51b`) |
| Hard-coded locale ternaries in components | Eliminated in favor of key files during the same fixes |
| AI language detection | Marker-based detection for Ge'ez (ti vs am), Latin Amharic/Tigrinya transliteration, and Oromo implemented in the engine with per-language reply banks |

## Ongoing Localization Test Protocol

1. Key-set parity across all four locale files (scriptable diff) on every locale-file change.
2. Short-label slot-fit visual check after any selector/banner change.
3. Per-locale smoke of hero banner, discovery flow, and AI chat fast paths (greeting + out-of-domain rejection in each language).
4. Any new UI string must be added to all four files in the same change; untranslated keys are release blockers per `07_RELEASE_ACCEPTANCE_CRITERIA.md`.
