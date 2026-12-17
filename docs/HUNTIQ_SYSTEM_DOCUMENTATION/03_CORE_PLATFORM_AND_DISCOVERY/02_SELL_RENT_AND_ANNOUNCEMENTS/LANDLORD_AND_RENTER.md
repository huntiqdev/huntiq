# Landlord and Renter

**Document ID:** 03/02/LANDLORD_AND_RENTER  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** IMPLEMENTED

## Overview

The landlord/renter relationship is a subset of the seller/buyer relationship, specialized for the rental market. HUNTIQ treats rental transactions as a distinct listing type to enable rental-specific filters and workflows.

## Landlord Profile

A landlord is any user posting a rental listing. Landlords range from individual homeowners renting a single room to property management companies with multiple units.

Landlords may:
- Post under a personal account
- Post under a business entity (more credible for multi-property operations)
- Request a "Landlord" badge on their profile (admin-granted, requires verification)

## Renter Profile

A renter is any user browsing and initiating leads on rental listings. No special account designation is required.

## Rental-Specific Attributes

Rental listings support attributes beyond the standard listing fields:

**Property Type:** apartment, house, room, villa, office space, shop, warehouse, land  
**Furnished:** furnished, semi-furnished, unfurnished  
**Bedrooms:** 0 (studio), 1, 2, 3, 4, 5+  
**Bathrooms:** 1, 2, 3+  
**Floor:** ground, 1st, 2nd, ... (for apartments)  
**Building Amenities:** lift, parking, security, generator  
**Rules:** pets allowed, smoking allowed, children allowed  
**Minimum Lease:** 1 month, 3 months, 6 months, 1 year  

## Rental Price Types

- **Monthly rent** — standard
- **Weekly rent** — for short-term lettings
- **Daily rate** — for short-stay accommodation
- **Deposit amount** — additional field indicating deposit required

## Lead Flow for Rentals

The rental lead flow is identical to the product lead flow with one difference: the commission event is typically triggered at lead acceptance (contact exchange) rather than at a confirmed purchase, because HUNTIQ cannot verify rental contract signing.

Landlords who accept a lead and then do not follow through may be flagged by renters, feeding into the platform's trust score system.

## Renter Access to the Browse Experience

The dedicated rent browse page (`frontend/src/app/rent/page.tsx`) provides rental-specific filters:
- Property type selector
- Price range (monthly rent)
- Bedroom count
- Location hierarchy selector
- Furnished/unfurnished toggle

## Long-Term Relationship Management

HUNTIQ does not manage the ongoing landlord-tenant relationship after the connection is established. Lease renewals, maintenance requests, and rent payments happen off-platform. If the landlord wants to find a new tenant, they create a new listing or reactivate an existing expired one.
