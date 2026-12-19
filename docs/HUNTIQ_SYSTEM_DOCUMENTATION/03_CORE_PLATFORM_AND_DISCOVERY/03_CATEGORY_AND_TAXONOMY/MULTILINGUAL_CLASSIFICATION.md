# Multilingual Category Labels

**Document ID:** 03/03/MULTILINGUAL_CLASSIFICATION  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** PARTIALLY_IMPLEMENTED; category labels and language-selectable tree/search APIs exist. Translation completeness and quality are not established by source code alone.

## Stored Labels and Read APIs

The canonical category model stores localized labels, including English, Amharic, Oromo variants, and Tigrinya fields. `GET /api/categories/tree` and `GET /api/categories/search` accept a `lang` query parameter; category tree requests also accept a classification system and configurable depth. Actual fallback behavior is defined by the category service/repository and can vary by endpoint.

This describes category-label localization, not a claim that every product field, interface string, search query, or classification concept has complete translations in every language. Cross-language semantic search or automatic query translation is not established here.

## Administration and Caching

Category creation and updates are exposed through admin category routes protected by the `categories` permission. The category handler invalidates known category-tree cache keys after changes. This is ordinary category permission enforcement; the source does not require a special `hierarchy` sub-role.

The seeded data is repository content, but source presence does not certify translation quality. Native-speaker review and production label completeness remain unverified.

## Source Anchors

- Category read routes: `backend/cmd/api/routes.go`
- Tree, search, admin update, and cache invalidation: `backend/internal/handler/category_handler.go`
- Category model and label fallback: `backend/internal/service/category_hierarchy_service.go` and repository implementation
- Canonical localized taxonomy: migrations `042_category_taxonomy_and_classification_engine.sql` and `059_canonical_taxonomy_restructure_and_i18n.sql`
