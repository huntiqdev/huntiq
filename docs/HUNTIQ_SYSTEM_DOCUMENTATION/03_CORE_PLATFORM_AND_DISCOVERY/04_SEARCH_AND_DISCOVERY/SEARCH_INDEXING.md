# Search Indexing

**Document ID:** 03/04/SEARCH_INDEXING  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** IMPLEMENTED

## Indexing Strategy

HUNTIQ uses PostgreSQL's native full-text indexing combined with trigram indexes. There is no separate search index server — the main PostgreSQL database handles both data storage and search.

## tsvector Column

Each listing has a `search_vector` column of type `tsvector`. This precomputed vector represents the indexed content:

```sql
search_vector = setweight(to_tsvector('simple', title), 'A')
              || setweight(to_tsvector('simple', description), 'B')
              || setweight(to_tsvector('simple', category_name), 'C')
              || setweight(to_tsvector('simple', string_agg(attribute_values)), 'D')
```

**Weights:**
- `A` (highest) — title words are most important
- `B` — description words
- `C` — category name
- `D` (lowest) — attribute values

The `simple` dictionary is used instead of `english` for language flexibility (the simple dictionary does not apply English stemming, which would break Amharic tokenization).

## Update Trigger

The `search_vector` is maintained automatically by a PostgreSQL trigger that fires on INSERT and UPDATE of the listings table. The trigger recalculates the `tsvector` using the current field values.

This ensures the index is always current without requiring a separate index rebuild job.

## GIN Index

A GIN (Generalized Inverted Index) is maintained on the `search_vector` column:

```sql
CREATE INDEX listings_search_idx ON listings USING GIN (search_vector);
```

GIN indexes are optimized for `tsvector` and `tsquery` operations, providing fast full-text search performance.

## Trigram Index

A GIN trigram index is maintained on the `title` column for fuzzy matching:

```sql
CREATE INDEX listings_title_trgm_idx ON listings USING GIN (title gin_trgm_ops);
```

This enables `LIKE` queries and `similarity()` function calls to run efficiently.

## Index Scope

The search index covers only **active** listings. Listings in draft, paused, expired, suspended, or deleted status are excluded from search results through a `WHERE status = 'active'` filter, not by excluding them from the index.

An alternative approach (partial index) could be:
```sql
CREATE INDEX listings_active_search_idx ON listings USING GIN (search_vector)
WHERE status = 'active';
```
This would reduce index size. This optimization is recommended if the listings table grows large and index size becomes a concern.

## Multilingual Indexing

Since all languages (en/am/or/ti) are stored in the same listing record (using language-specific columns or JSON), the search vector can be built from all language versions simultaneously. A query in any language can match the corresponding language fields.

The `simple` dictionary handles Ethiopic script reasonably because it does not apply Latin-specific transformations.

## Index Maintenance

The trigger-based approach means no manual index maintenance job is needed. However, after a large bulk import (e.g., initial seed), running `ANALYZE listings` helps PostgreSQL update query plan statistics.
