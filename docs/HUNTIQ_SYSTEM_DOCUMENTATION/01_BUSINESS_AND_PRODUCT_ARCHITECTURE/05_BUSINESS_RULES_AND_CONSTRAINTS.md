# DOC-01-05 | Business Rules and Constraints
**Document ID:** DOC-01-05 | **Pillar:** 01 | **Status:** IMPLEMENTED | **Reviewed:** 2026-12-10  
**Source:** `backend/pkg/validations/`, `backend/pkg/constants/fees.go`

## Phone Rules
- Ethiopian Ethio Telecom only (09xxxxxxxxx / +2519xxxxxxxxx)
- Safaricom (07xxx) permanently rejected
- Bogus/sequential phones rejected
- One phone = one master account (single account policy)

## Password Rules (6-digit PIN)
- Exactly 6 numeric digits
- No phone substring (forward or reversed)
- No consecutive ascending/descending
- No digit repeated >2 times
- At least 3 distinct digits

## Listing Rules
- Minimum 2 images required
- Min 2, max by tier (normal=2, gold=7, premium=20, ultra=35)
- Title max 200 chars, description max 5000 chars
- Must have region or location_hierarchy_id
- Fee must be paid before admin approval
- Admin review required before going live

## Tier Access Rules
- Gold product → buyer must be Gold or above to place order
- Premium product → buyer must be Premium or above
- Access tier stored on listing (`access_tier` column)

## Referral Rules
- Normal-tier buyers: zero commission (anti-abuse)
- Holding period before withdrawal eligibility
- Min withdrawal: 500 ETB, Max: 100,000 ETB

## Listing Duration Options
[2, 7, 30, 180, 365] days (from `pkg/constants/fees.go` → `ListingDurations`)
