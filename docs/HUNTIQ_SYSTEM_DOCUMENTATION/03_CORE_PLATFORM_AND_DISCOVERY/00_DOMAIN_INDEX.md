# Pillar 03 — Core Platform and Discovery: Domain Index

**Document ID:** 03/00_DOMAIN_INDEX  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** ACTIVE

## Purpose

This pillar covers how content is created, categorized, found, and presented on HUNTIQ. It includes listing management, the taxonomy, search, location, media handling, and the discovery experience.

## Documents in This Pillar

### 01_LISTING_MANAGEMENT
| File | Subject | Status |
|---|---|---|
| LISTING_CREATION.md | Current sale, rent, and announcement create path | PARTIALLY_IMPLEMENTED |
| LISTING_EDITING.md | Editing published and draft listings | IMPLEMENTED |
| LISTING_EXPIRATION.md | Expiry policies by tier and system | IMPLEMENTED |
| LISTING_PUBLICATION.md | Moderation and publication workflow | IMPLEMENTED |
| LISTING_STATUS.md | Status state machine for listings | IMPLEMENTED |
| LISTING_VALIDATION.md | Field and business rule validation | IMPLEMENTED |

### 02_SELL_RENT_AND_ANNOUNCEMENTS
| File | Subject | Status |
|---|---|---|
| SELL_WORKFLOWS.md | Buy/sell product listing flow | IMPLEMENTED |
| RENT_WORKFLOWS.md | Rental listing and lead flow | IMPLEMENTED |
| BUYER_AND_SELLER.md | Buyer/seller roles in SYS_PROD | IMPLEMENTED |
| LANDLORD_AND_RENTER.md | Landlord/renter roles in rental flow | IMPLEMENTED |
| ANNOUNCEMENT_MANAGEMENT.md | SYS_PRM announcements | IMPLEMENTED |

### 03_CATEGORY_AND_TAXONOMY
| File | Subject | Status |
|---|---|---|
| TAXONOMY_ARCHITECTURE.md | Canonical hierarchy and classification engine | IMPLEMENTED; deployed count UNVERIFIED |
| CATEGORY_HIERARCHY.md | Integer-keyed tree, eligibility, and cache behavior | IMPLEMENTED |
| CATEGORY_REGISTRATION.md | Adding new categories | IMPLEMENTED |
| TAXONOMY_ADMINISTRATION.md | Admin management of taxonomy | IMPLEMENTED |
| MULTILINGUAL_CLASSIFICATION.md | Category labels in en/am/or/ti | IMPLEMENTED |
| SEMANTIC_RELATIONSHIPS.md | Category cross-references and mappings | PARTIAL |
| SYNONYMS_AND_ALIASES.md | Category search aliases | PARTIAL |
| CATEGORY_REDIRECTS.md | Handling category merges and moves | PARTIAL |
| TYPO_CORRECTION.md | Fuzzy matching for category search | IMPLEMENTED |

### 04_SEARCH_AND_DISCOVERY
| File | Subject | Status |
|---|---|---|
| SEARCH_ARCHITECTURE.md | Full-text search using PostgreSQL + Go | IMPLEMENTED |
| FILTERING_AND_SORTING.md | Filter options and sort orders | IMPLEMENTED |
| SEARCH_AUTOCOMPLETION.md | Category suggestions and product-search boundary | PARTIALLY_IMPLEMENTED |
| SEARCH_INDEXING.md | How listing content is indexed | IMPLEMENTED |
| SEARCH_RELEVANCE.md | Relevance ranking algorithm | IMPLEMENTED |
| SEARCH_PERFORMANCE.md | Source-defined indexes/caches and unverified performance | UNVERIFIED |
| SEMANTIC_SEARCH.md | AI-assisted semantic query expansion | PARTIAL |

### 05_LOCATION_MANAGEMENT
| File | Subject | Status |
|---|---|---|
| GEOGRAPHIC_HIERARCHY.md | Existing canonical Ethiopia hierarchy | PARTIAL — deployment data requires verification |
| REGION_ZONE_WOREDA_KEBELE.md | Legacy administrative geographic hierarchy | PARTIAL — not the primary user workflow |
| LOCATION_CLASSIFICATION.md | City-first selection and listing location model | PARTIAL — multi-city/remote coverage pending |
| LOCATION_SEARCH.md | Searching by canonical hierarchy location | PARTIAL — legacy location paths remain |
| LOCATION_VALIDATION.md | Validating canonical and legacy location inputs | PARTIAL — migration/integration tests pending |
| CITY_FIRST_LOCATION_AUDIT_AND_IMPLEMENTATION.md | Evidence-based city-first audit, changes, gaps and next stages | SOURCE IMPLEMENTED; runtime verification pending |

### 06_MEDIA_AND_CONTENT
| File | Subject | Status |
|---|---|---|
| IMAGE_MANAGEMENT.md | Upload, storage, and display of images | IMPLEMENTED |
| MEDIA_STORAGE.md | Storage backend architecture | IMPLEMENTED |
| MEDIA_VALIDATION.md | Image file format and size validation | PARTIALLY_IMPLEMENTED |
| CONTENT_MODERATION.md | Prohibited-content checks and admin listing review | PARTIALLY_IMPLEMENTED |
| VIDEO_AND_DOCUMENT_MANAGEMENT.md | Non-image media handling | NOT_IMPLEMENTED |

### 07_DISCOVERY_EXPERIENCE
| File | Subject | Status |
|---|---|---|
| BROWSE_EXPERIENCE.md | Category browse and listing grid | IMPLEMENTED |
| RECOMMENDATION_RULES.md | Listing ranking and recommendation boundary | UNVERIFIED |
| RELATED_LISTINGS.md | Related listing suggestions | PARTIAL |
| PERSONALIZATION.md | Personalized feed for logged-in users | NOT_IMPLEMENTED |
