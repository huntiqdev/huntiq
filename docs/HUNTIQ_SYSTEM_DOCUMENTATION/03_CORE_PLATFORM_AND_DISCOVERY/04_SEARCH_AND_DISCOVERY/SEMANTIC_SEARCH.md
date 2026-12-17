# Semantic Search

**Document ID:** 03/04/SEMANTIC_SEARCH  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** PARTIAL

## Overview

Semantic search goes beyond exact keyword matching to understand the intent and meaning behind a user's query. HUNTIQ uses the Gemini AI model (via Python subprocess) to provide semantic query expansion — a bridge between the user's natural language query and the indexed listing content.

## Current State (Partial)

HUNTIQ's AI integration (`backend/internal/ai/`) includes classification assistance and content generation. Full semantic search (embedding-based similarity) is not implemented. What exists is:

1. **Query expansion via AI:** A user query can be sent to Gemini with a prompt asking for related terms, synonyms, and alternative phrasings. The expanded terms are added to the search query.
2. **Category suggestion from query:** When no category is specified, the AI can suggest the most relevant category for the user's natural language query.

## Semantic Query Expansion

**Flow:**
1. User submits query: "construction materials in Addis"
2. Backend sends the query to the AI with a prompt: "What are related terms and synonyms for this search query in an Ethiopian marketplace context?"
3. AI returns: ["building materials", "cement", "steel rods", "sand", "gravel", "construction supplies"]
4. Backend adds these terms to the search query as OR conditions
5. Results include listings that match any of the expanded terms

This improves recall (finding more relevant listings) at a small cost to precision (some less-relevant listings may appear).

## AI Classification for Search

When a user enters a natural language query without selecting a category, the AI can suggest the top-3 most relevant categories. The user can:
- Accept a suggestion and filter to that category
- Ignore suggestions and see cross-category results

Handler: `backend/internal/handler/classification_engine_handler.go`

## Limitations

- AI query expansion adds latency (the Python subprocess call takes 1–3 seconds)
- AI is not invoked for short queries (< 3 words) or when a category filter is already applied
- AI suggestions are non-binding; the backend falls back to standard FTS if the AI is unavailable

## Future: Vector Embedding Search

A more powerful semantic search would use vector embeddings:
- Each listing is converted to a numerical vector representing its semantic meaning
- User queries are also converted to vectors
- Results are found by vector similarity (cosine distance)
- This would surface listings relevant to the concept of a query even with no keyword overlap

This requires a vector database (pgvector extension for PostgreSQL, or a dedicated vector store) and would significantly improve search quality. Status: **NOT_IMPLEMENTED** — planned for a future phase.
