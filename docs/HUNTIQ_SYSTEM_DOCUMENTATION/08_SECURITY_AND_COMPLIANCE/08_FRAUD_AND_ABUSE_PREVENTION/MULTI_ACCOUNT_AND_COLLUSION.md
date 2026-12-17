# Multi-Account and Collusion

**Source:** `backend/internal/database/migrations/036_users.sql`, `backend/cmd/api/routes.go`

## Multi-Account Detection

HUNTIQ currently relies on **phone number uniqueness** as the primary multi-account prevention mechanism. Each phone number can register once per account type (seller, buyer, admin).

### Current Limitations

| Bypass Method | Feasibility |
|---------------|------------|
| Use multiple phone numbers (SIM cards) | Easy — SIMs are cheap in Ethiopia |
| Use different phone numbers per account type | Allowed by design (seller + buyer with different phones) |
| Share phone numbers across family accounts | Not currently blocked |

The phone uniqueness constraint prevents the most trivial multi-account abuse but does not prevent determined actors.

## Collusion Detection

Collusion refers to coordinated actions between multiple accounts that appear independent but are controlled by the same actor. Examples:
- Seller A and Buyer B are the same person, using the platform to launder money through fake transactions
- Group of sellers artificially inflating each other's view counts
- Sellers coordinating to price-fix a product category

**Current state:** No collusion detection is implemented. The admin dashboard provides analytics (`GET /api/admin/analytics/overview`) but does not include behavioral graph analysis or velocity checks.

## Organization Model as a Multi-Account Alternative

The organization system (`POST /api/organizations`) provides a legitimate multi-user structure:
- An organization can have multiple members
- Members share the organization's listing privileges
- Member roles can be managed by the organization owner

This allows businesses with multiple staff members to operate under a single verified organization identity rather than creating multiple independent accounts.

## Admin Oversight

Admins can review:
- All seller accounts: `GET /api/admin/sellers`
- All transactions: `GET /api/admin/transactions`
- Analytics heatmap: `GET /api/admin/analytics/heatmap`
- Financial data: `GET /api/admin/finance/*`

Suspicious patterns (e.g., a seller and buyer repeatedly transacting with each other at inflated prices) would need to be identified through manual admin review of analytics data.

## Recommended Detection Improvements

1. **IP address logging** — Log the IP address used for registration and login. Flag accounts sharing an IP.
2. **Device fingerprint correlation** — Identify accounts using the same device.
3. **Transaction graph analysis** — Flag buyer-seller pairs with unusually high transaction rates.
4. **Referral chain analysis** — Detect circular referral chains (A refers B, B refers C, C refers A).
