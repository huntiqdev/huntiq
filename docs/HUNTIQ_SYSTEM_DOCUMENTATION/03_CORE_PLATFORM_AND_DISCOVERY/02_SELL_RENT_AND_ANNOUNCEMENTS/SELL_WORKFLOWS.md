# Sell Workflows

**Document ID:** 03/02/SELL_WORKFLOWS  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** IMPLEMENTED

## Overview

The sell workflow covers the lifecycle of a product listing from creation through to a completed broker-mediated sale. Products are classified under SYS_PROD.

## Seller Journey

### Step 1: Create a Sell Listing
Seller navigates to the listing creation page (`frontend/src/app/seller/product/new/page.tsx`). They:
- Select "Sell" as the listing type
- Choose SYS_PROD classification
- Navigate the taxonomy to find the appropriate product category
- Fill in title, description, price, condition (new/used/refurbished), location
- Upload images
- Set any category-specific attributes (e.g., brand, model, size, color)

### Step 2: AI Classification Suggestion
As the seller types the title and description, the classification engine suggests relevant categories from the 20,528-node taxonomy. The seller accepts or overrides the suggestion.

### Step 3: Listing Goes Live
After passing validation and content checks, the listing appears in search results and category browse pages for buyers.

### Step 4: Receive a Lead
When a buyer initiates a connection, the seller receives a notification. The seller views the lead details and decides to accept or reject.

### Step 5: Accept Lead and Complete Sale
If the seller accepts, contact details are exchanged. The sale is completed off-platform (physical exchange or delivery). The seller marks the transaction as "completed" on HUNTIQ.

### Step 6: Commission Event
When the seller marks the transaction complete, a commission event is recorded. The commission is charged based on the listing's category, price, and the seller's membership tier.

### Step 7: Listing Disposition
After marking a sale complete, the seller can:
- Mark the listing as "sold" (removes from active listings, optionally shows as sold)
- Keep it active if they have more stock
- Duplicate it to create a new listing for the same item

## Buy Side of the Workflow

See `BUYER_AND_SELLER.md` for the buyer's perspective in the same transaction.

## SYS_PROD-Specific Fields

| Field | Required | Notes |
|---|---|---|
| price | Yes | ETB; "negotiable" toggle |
| condition | Yes | new, used, refurbished |
| brand | Category-dependent | |
| model | Category-dependent | |
| quantity | Optional | For bulk listings |
| delivery_available | Optional | Whether seller can deliver |
| delivery_range | Optional | Location-based delivery radius |
