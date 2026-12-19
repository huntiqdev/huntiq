# Platform Identity and Vision

**Document ID:** DOC-01-01  
**Pillar:** 01 — Business and Product Architecture  
**Status:** PARTIALLY_IMPLEMENTED; this page records product intent and separates it from the current code.

## Identity

HUNTIQ is an Ethiopian multi-purpose listing and central-broker enquiry platform. Its current workflows cover sale, rent, service, employment, and announcement listings. The platform records enquiries and administrative/payment workflow data; it is not a goods checkout, escrow, or delivery service. ETB pricing and Ethiopian location/phone constraints appear in current source.

## Mission

Connect buyers, sellers, landlords, renters, employers, job seekers, service providers, and opportunity seekers through one platform and shared discovery system.

## Product Principles and Current Boundaries

1. **Location-aware discovery:** Listings can use a canonical Ethiopian location hierarchy; universal location selection on every journey is not guaranteed.
2. **Connection before transaction:** HUNTIQ records interest and party-reported outcomes; it does not verify goods payment or transaction settlement.
3. **Unified-account intent:** The intended product model is one account with additive capabilities. Current registration selects a buyer or seller role and the checked-in uniqueness constraint is phone plus role, so one phone across both roles is not enforced today.
4. **Multilingual product:** English, Amharic, Afaan Oromo, and Tigrinya fields and UI resources exist. Complete equal translation coverage is not verified.
5. **Tiered entitlements:** Membership plans and entitlement data are implemented and configurable. A tier label does not prove payment, identity verification, reduced fees, or public trust.

## Scope Boundaries

HUNTIQ is not a delivery operator, goods-payment processor, social network, or dedicated job board. Current production collection and settlement through payment providers are not verified.

## Source Anchors

- Application identity and language resources: frontend/src/lib/language/
- Phone/role uniqueness: backend/internal/database/migrations/036_users.sql and user registration services
- Geographic route policy: backend/internal/middleware/ and backend/internal/database/loccatdata/
- Listing and payment boundaries: business requirements and implementation status register
