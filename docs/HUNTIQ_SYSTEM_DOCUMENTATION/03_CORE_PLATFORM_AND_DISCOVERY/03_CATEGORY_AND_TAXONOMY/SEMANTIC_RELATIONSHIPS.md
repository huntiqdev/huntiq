# Semantic Relationships

**Document ID:** 03/03/SEMANTIC_RELATIONSHIPS  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** PARTIAL

## Overview

Semantic relationships capture meaningful connections between categories beyond the parent-child hierarchy. They allow the platform to understand that "iPhone" relates to "Smartphones" relates to "Mobile Accessories," enabling better search expansion and related-listing suggestions.

## Types of Semantic Relationships

### Parent-Child (Hierarchical)
The primary relationship, encoded in the `parent_id` tree structure.

### Cross-System Relationships
A category in SYS_SRV (mobile repair service) may relate to SYS_PROD (mobile phones). These cross-system relationships are useful for:
- Suggesting relevant services when a user is browsing products
- Search query expansion

**Status:** NOT_IMPLEMENTED — Cross-system relationship mapping has not been defined in the data model.

### Sibling Affinity
Categories that are siblings under the same parent and frequently appear together in buyer journeys (e.g., "Dining Tables" and "Dining Chairs" under Furniture).

**Status:** NOT_IMPLEMENTED

### Complementary Products/Services
Categories that represent complementary offerings (e.g., "Wedding Venues" and "Wedding Catering").

**Status:** NOT_IMPLEMENTED

## Current Implementation State

The taxonomy currently supports only hierarchical (parent-child) relationships and synonym/alias mappings. The richer semantic relationship graph is a future enhancement.

## AI-Assisted Semantic Mapping

The Gemini AI integration (`backend/internal/ai/`) can be used to suggest semantic relationships between categories based on listing content patterns. For example, if many listings in category A contain descriptions that also mention category B, that co-occurrence suggests a semantic relationship.

This AI-driven relationship discovery is a potential future feature for improving search relevance and discovery.

## Practical Impact of Missing Semantic Relationships

Without cross-system relationships:
- A search for "mobile repair" does not automatically surface relevant SYS_PROD (phone parts) listings alongside SYS_SRV (repair services) results
- Related listing suggestions are limited to the same category path

The workaround for now is the full-text search engine matching across all systems simultaneously, which partially compensates for the absence of explicit semantic relationships.
