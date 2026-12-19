# Typo Tolerance and Classification Suggestions

**Document ID:** 03/03/TYPO_CORRECTION  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** PARTIALLY_IMPLEMENTED

## Current behavior

Typo handling is implemented in specific classification paths rather than as a universal search rewrite. The universal entity resolver uses staged canonical-name, alias, phonetic, trigram, and edit-distance matching. The classification engine also has a known-brand typo recovery rule, using Levenshtein distance with a threshold based on token length.

Category-intent resolution returns ranked candidates and may include a suggested correction. High-confidence exact matches can be selected as primary; fuzzy or ambiguous results remain suggestions for confirmation. Product text search uses PostgreSQL full-text, synonym, alias, and substring predicates; the inspected product search query does not apply a general Levenshtein correction to every query.

## Not established

The source does not establish a single multilingual typo-correction pipeline with a fixed two-edit limit, automatic stemming, or automatic Amharic-to-Latin transliteration. It also does not establish that every category picker uses fuzzy matching against every localized label and synonym.

## Implementation references

- Canonical entity resolver: `backend/internal/repository/entity_repo.go` and SQL function in migration `043_universal_entity_intelligence_engine.sql`
- Brand typo recovery: `backend/internal/service/classification_engine.go`
- Category intent and correction suggestions: `backend/internal/repository/category_hierarchy_repo.go`
- Product search predicates: `backend/internal/repository/product_repo.go`
