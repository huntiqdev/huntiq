# HUNTIQ System Documentation — Reader Guide

**Document ID:** 00_DOCUMENTATION_README  
**Pillar:** Root  
**Status:** ACTIVE

## Purpose

This directory contains the complete technical and product documentation for the HUNTIQ platform — an Ethiopian multi-purpose marketplace built on Go/Fiber (backend) and Next.js (frontend) with PostgreSQL as the primary data store.

The documentation is organized into 12 pillars, each covering a distinct architectural or business domain. Every pillar contains a `00_DOMAIN_INDEX.md` that lists its constituent documents.

## How to Read This Documentation

Documentation is split by concern. If you are:

- **A new engineer** — start with `10_APPLICATION_AND_API_ARCHITECTURE/01_SYSTEM_ARCHITECTURE.md`, then read the backend project structure and API master index.
- **A product manager** — start with `01_BUSINESS_AND_PRODUCT_ARCHITECTURE/01_PLATFORM_IDENTITY_AND_VISION.md` and the membership/revenue docs.
- **A security reviewer** — go directly to Pillar 08 and the threat model.
- **A database engineer** — start with `09_DATA_AND_DATABASE_ARCHITECTURE/01_DATABASE_OVERVIEW.md` and the table catalog.
- **An integration engineer** — see Pillar 06 for external integrations and Pillar 05 for payment details.

## Implementation Status Convention

Each document declares its implementation status using one of:

| Status | Meaning |
|---|---|
| `IMPLEMENTED` | Feature is live in the codebase |
| `PARTIAL` | Core logic exists; edge cases or admin UI may be incomplete |
| `NOT_IMPLEMENTED` | Designed but not yet built |
| `DEMO_MODE` | Built with mock/simulation logic only (e.g., Telebirr) |
| `UNAVAILABLE` | External dependency unavailable (e.g., Fayda/NIDP) |

## Key System Facts

- **Backend:** Go 1.21+, Fiber v2 framework, ~394 API routes
- **Frontend:** Next.js 14, App Router, TypeScript
- **Database:** PostgreSQL, 61 tables, 65 migrations
- **Taxonomy:** 20,528 canonical categories, 7 classification systems
- **Locations:** 417 Ethiopia nodes with GPS bounding boxes
- **Languages:** English, Amharic, Oromo, Tigrinya
- **Membership tiers:** normal, gold, premium, ultra
- **Admin sub-roles:** 32 roles across 6 portals
- **Payment:** Telebirr (demo mode); CBE/Chapa NOT implemented
- **KYC:** Fayda/NIDP integration unavailable; phone OTP channel active
- **AI:** Gemini via Python subprocess (`backend/ai/script.py`)
- **Real-time:** No WebSocket; polling or server-sent events only
- **Auth:** Stateless JWT (15 min access) + refresh token rotation (7 days)

## Pillar Directory

| Pillar | Domain |
|---|---|
| 01 | Business and Product Architecture |
| 02 | User Identity and Access Management |
| 03 | Core Platform and Discovery |
| 04 | Central Broker and Opportunity System |
| 05 | Financial and Payment System |
| 06 | Communication and External Integrations |
| 07 | AI and Intelligence |
| 08 | Security and Compliance |
| 09 | Data and Database Architecture |
| 10 | Application and API Architecture |
| 11 | Infrastructure and Operations |
| 12 | Quality, Testing, and Documentation Governance |

## Document Maintenance

Documents should be updated whenever:
- A route, table, or service changes behaviour
- An external integration status changes
- A business rule is revised by product or legal
- A migration adds or modifies schema objects

See `12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/15_DOCUMENT_OWNERSHIP_AND_REVIEW.md` for ownership assignments.
