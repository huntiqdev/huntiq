# Rent Workflows

**Document ID:** 03/02/RENT_WORKFLOWS  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** IMPLEMENTED

## Overview

Rental workflows cover property and item rentals. Landlords post rental listings; tenants/renters find and connect with landlords through the broker layer. Rental listings use the SYS_PROD classification with a "rent" listing type, or a dedicated category path within the taxonomy.

Rental listings are accessible through `frontend/src/app/rent/page.tsx`.

## Rental Listing Fields

| Field | Required | Notes |
|---|---|---|
| title | Yes | e.g., "2-bedroom apartment in Bole, Addis Ababa" |
| description | Yes | Detailed property description |
| category_id | Yes | From property/rental taxonomy categories |
| listing_type | Yes | `rent` |
| price | Yes | Monthly rent in ETB |
| price_period | Yes | monthly, weekly, daily |
| location_id | Yes | Specific location from Ethiopia hierarchy |
| gps_lat / gps_lon | Optional | GPS coordinates for map display |
| attributes | Varies | Bedrooms, bathrooms, furnished/unfurnished, amenities |
| images | Recommended | Photos of the property |

## Landlord Journey

1. **Create Rental Listing:** Landlord fills in the rental listing form with property details and photos.
2. **Set Availability:** Landlord specifies availability date and rental duration options.
3. **Go Live:** Listing is published after validation.
4. **Receive Tenant Leads:** When tenants initiate connections, landlord reviews and accepts suitable tenants.
5. **Exchange Contact Details:** After lead acceptance, the platform releases contact information.
6. **Off-Platform Agreement:** The rental agreement is negotiated and signed off-platform (HUNTIQ does not manage rental contracts or escrow).
7. **Mark as Rented:** Landlord marks the listing as rented (paused/sold status).

## Tenant Journey

1. **Search Rentals:** Tenant searches using the rent-focused browse page, filtering by location, price range, number of bedrooms, etc.
2. **View Listing:** Tenant views listing details; landlord contact is hidden.
3. **Initiate Lead:** Tenant initiates a broker connection to express interest.
4. **Wait for Acceptance:** Landlord reviews and accepts or rejects.
5. **Contact Exchange:** If accepted, tenant receives landlord contact details.
6. **Arrange Viewing and Agreement:** Off-platform.

## Multiple Units

A landlord with multiple units at the same property can create:
- One listing per unit (most visible, allows independent lead tracking)
- One listing with a "quantity" or "available units" field (less granular but easier to manage)

## Renewal Listings

When a rental tenant vacates, the landlord can unpause or renew the listing to attract new tenants.

## Commission on Rental Leads

Rental connection commissions are calculated based on the monthly rent value and the landlord's tier rate. The commission is typically charged at lead acceptance (when contact is exchanged), not at lease signing, because HUNTIQ cannot verify when a lease is signed off-platform.
