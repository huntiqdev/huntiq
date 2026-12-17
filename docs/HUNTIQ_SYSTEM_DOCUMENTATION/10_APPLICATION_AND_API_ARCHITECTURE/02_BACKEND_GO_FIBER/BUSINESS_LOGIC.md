# Business Logic

**Source:** `backend/internal/service/`

## Core Business Rules

### Listing Fee Gate

Sellers must pay a listing fee before their product goes live. The service layer enforces:
1. Product created → status `pending`, fee_paid = false
2. Seller submits listing fee (`POST /api/seller/listing-fee`)
3. Admin verifies fee (`PUT /api/admin/fee-payments/:id/verify`)
4. Product status → `approved`

This creates a revenue stream and discourages fake listings.

### Moderation Queue

All new listings enter `pending` status. The `ProductService.CreateProduct()` always sets `status = 'pending'`. Admin review via `PUT /api/admin/products/:id/review` transitions to `approved` or `rejected`.

No listing is visible to the public without admin approval.

### Seller Tier Progression

Sellers upgrade through `normal → gold → premium` tiers:
- `normal`: Basic listing quota
- `gold`: Expanded quota, access to transaction history and order management
- `premium`: Maximum quota, all features

The `RequireSellerTier("gold")` middleware checks the seller's current tier before allowing access to tier-gated endpoints.

### Referral Commission System

The referral system creates commissions through the following chain:
1. User A refers User B (via referral link/code)
2. User B registers and uses the platform
3. When User B completes a qualifying action (transaction, tier upgrade), User A earns a commission
4. Commission stored in `referral_commissions` table
5. User A can withdraw via `POST /api/seller/referral/withdraw`

Self-referral is prevented by the service layer.

### Membership Upgrade Orchestration

The `MembershipService` orchestrates the complete upgrade flow:
1. User initiates upgrade → `upgrade_requests` record created
2. Payment checkout → payment order created
3. Payment webhook received → payment verified
4. Upgrade confirmed → `users.seller_tier` updated
5. User notified via notification system

### ULTRA Enterprise Logic

ULTRA is an enterprise workspace tier (not in the `seller_tier` ENUM). `UltraService` manages:
- Workspace creation and configuration
- Custom domain verification (CNAME records)
- Staff management and access control
- API key lifecycle
- Webhook configuration
- CRM customer management
- Automation rule management

The ULTRA workspace model allows businesses to operate with custom branding and API access while remaining within HUNTIQ's platform.

### Canonical Entity System

Migration `055` introduced canonical entities — master representations of real-world items (e.g., "Toyota Vitz" is a canonical entity that may appear across multiple categories: Vehicles, Auto Parts, Car Rentals). The service layer ensures that products are linked to canonical entities when creating listings, enabling cross-category discovery.
