# Synonyms and Aliases

**Document ID:** 03/03/SYNONYMS_AND_ALIASES  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** PARTIAL

## Purpose

Synonyms and aliases allow users to find categories using alternative terms that are not the canonical category name. This is especially important for HUNTIQ because:
- Different Ethiopian regions use different words for the same thing
- Amharic, Oromo, and Tigrinya often have distinct terms for the same concept
- Local trade names differ from formal product names
- Colloquial abbreviations are common (e.g., "laptop" vs. "notebook computer")

## Synonym Storage

Synonyms are stored as an array or separate table linked to `category_id`. Each synonym has:
- `synonym_text` — the alternative term
- `language` — which language this synonym is in (en/am/or/ti/any)
- `is_active` — can be deactivated

**Current status:** Synonym support is designed and partially seeded for the most common cases. The admin UI for managing synonyms is accessible through the hierarchy sub-role admin.

## Synonym Usage in Search

When a user queries a term that matches a synonym, the search engine maps it to the canonical category before retrieving listings. For example:
- Search for "ፋይዳ" (a colloquial term) might be an alias for a specific SYS_OPP category
- Search for "ትምህርት" matches the Education category and all its children

Synonym matching is case-insensitive and normalized (removes diacritics where applicable for Latin-script Oromo).

## Admin Management of Synonyms

**Handler:** `backend/internal/handler/admin_hierarchy_handler.go`

Admins can:
- Add synonyms to any category
- Edit existing synonyms
- Deactivate synonyms that are causing noise or incorrect matches
- View usage analytics for synonyms (how often each synonym triggers a match)

## AI-Generated Synonym Suggestions

**Status:** NOT_IMPLEMENTED — The Gemini AI could be used to suggest additional synonyms for categories based on how users phrase listing titles and descriptions. This would surface natural language variations that the initial data preparation missed.

## Cross-Language Synonym Linking

A synonym in Amharic (e.g., `ስልክ`) pointing to the same category as the English synonym "phone" means that searching in either language finds the same category. This is how multilingual search convergence works without automatic translation.

The initial synonym dataset should cover the most common terms. Gaps will be discovered through search analytics (searches with zero results are strong candidates for missing synonyms).
