# Backend Service Layer

**Source:** backend/internal/service/, route wiring in backend/cmd/api/

## Responsibility

The service package contains domain operations called by HTTP handlers. Many services delegate persistence to repositories, though the concrete dependency pattern varies by feature. Route registration and dependency injection in cmd/api are the source for the active handler/service wiring.

## Key Domain Services

| Service area | Current responsibility |
|---|---|
| Authentication and sessions | Registration/login, OTP paths, recovery, token/session lifecycle |
| Products and taxonomy | Listing validation and persistence, category eligibility, approval-related operations |
| Locations | Canonical/legacy location resolution and policy checks |
| Membership and payments | Upgrade/order creation and payment-state orchestration; live provider settlement is not established by the service interface alone |
| Transactions and referrals | Seller-reported agreement records and referral reward flows, which are separate domain records |
| Administration | Role/permission checks, approvals, moderation, finance, and operational actions |
| Identity and contact privacy | National-ID integration boundary and mediated owner-contact requests |

This table is a map of important areas, not a complete inventory of service types.

## Business Rule Boundaries

- New seller listings are validated and persisted as pending. The create path does not require proof of listing-fee payment before inserting the listing.
- Reported seller/buyer agreements are stored as pending and unverified; this path does not calculate broker fees, seller proceeds, or a platform settlement.
- Referral rewards have their own qualification and ledger rules. They are not equivalent to a broker fee on a reported agreement.
- Payment orders, simulator records, user-submitted references, staff evidence, and verified provider settlement represent different states.

The owning product, financial, and implementation-status documents describe these flows in detail. No generic RequireSellerTier policy is implied for all transaction history; route-specific middleware and permission checks govern access.

## Verification Boundary

The service source establishes implemented branches and validations, not provider connectivity, deployed database state, or complete end-to-end success. Tests and live integration evidence should be referenced by the owning feature document where available.
