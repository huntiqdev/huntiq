# Multilingual Classification

**Document ID:** 03/03/MULTILINGUAL_CLASSIFICATION  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** IMPLEMENTED

## Overview

HUNTIQ's taxonomy is fully multilingual. Every category has names and labels in English (en), Amharic (am), Oromo (or), and Tigrinya (ti). The user's selected language determines which label is displayed in the category browser, breadcrumbs, and listing category display.

## Language Coverage

| Language | Code | Script | Required for Categories |
|---|---|---|---|
| English | en | Latin | Yes (primary) |
| Amharic | am | Ethiopic (Ge'ez) | Yes |
| Oromo | or | Latin | Recommended |
| Tigrinya | ti | Ethiopic (Ge'ez) | Recommended |

English and Amharic are the primary languages and all categories must have names in both. Oromo and Tigrinya names fall back to English if not provided.

## Fallback Behavior

When a category name is requested in a language and that language label is empty:
1. Fall back to Amharic (if the requested language is not Amharic)
2. Fall back to English if Amharic is also empty
3. Use the slug if all language labels are empty (should not happen for seeded data)

## Multilingual Search

When a user searches in Amharic, the search engine must match Amharic category names and listing content. When searching in Oromo, it uses Oromo labels.

The search query is not automatically translated between languages — a user searching in Amharic gets Amharic-label matches. Cross-language synonym linking is handled through the synonyms/aliases system.

## Translation Quality

The initial category seed data translations were prepared by domain experts in Ethiopian commerce and language. The quality of Oromo and Tigrinya translations should be validated by native speakers during a taxonomy review pass.

Admins with the hierarchy sub-role can edit any language label. Changes are immediately reflected in the UI (after cache invalidation).

## Rendering Ethiopic Script

Ethiopic (Ge'ez) script is used for both Amharic and Tigrinya. The Next.js frontend must render these correctly:
- Use a font that supports Ethiopic Unicode block (U+1200–U+137F)
- Use `lang="am"` or `lang="ti"` HTML attributes to assist screen readers
- Do not right-align Ethiopic text (Ethiopic is left-to-right, same as English)
- Ensure text does not overflow UI containers in Ethiopic script (longer character sequences)

Multilingual strings for the UI are stored in `frontend/src/lib/language/am.json` (Amharic) and equivalent files.

## Category Export for Translation

The admin can export the full category list as a spreadsheet for external translation review. The import-back mechanism is not currently implemented in the admin UI; updates must be made through the category edit interface or directly via seed scripts.
