# DOC-01-01 | Platform Identity and Vision

**Document ID:** DOC-01-01 | **Pillar:** 01 | **Status:** IMPLEMENTED | **Reviewed:** 2026-12-10

## Identity
**Name:** HUNTIQ  
**Type:** Ethiopian multi-purpose central broker marketplace  
**Currency:** Ethiopian Birr (ETB)  
**Languages:** English, Amharic, Afaan Oromoo, Tigrinya  
**Geographic scope:** Ethiopia (geoblock optionally enforced)

## Mission
Connect Ethiopian buyers, sellers, landlords, renters, employers, job seekers, service providers, and opportunity seekers in one unified platform.

## Core Principles
1. **Location-first:** Every discovery begins with location selection
2. **Connection, not transaction:** HUNTIQ facilitates contact — it does not process goods payments
3. **Single master account:** One phone number = one account with additive capabilities
4. **Multilingual:** All 4 Ethiopian national languages supported equally
5. **Tiered access:** More trust and lower fees for verified, upgraded members

## What HUNTIQ Is Not
- Not an e-commerce processor (no goods payment gateway)
- Not a delivery service
- Not a job board exclusively (broader opportunity platform)
- Not a social network (no feed, no follows, no likes)

## Source Evidence
- `frontend/src/lib/language/en.json` → `ui.app_name = "HUNTIQ"`
- `backend/internal/middleware/geoblock.go` → Ethiopia focus
- `frontend/tailwind.config.js` → brand color `#1769E0`
- `backend/internal/database/loccatdata/` → Ethiopia-only location data
