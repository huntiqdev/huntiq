# Transactions, Wallet, and Ledger
> Source-verified. 2026-12-10.

---

## Transaction Model

**Table:** `transactions`  
**File:** `internal/models/transaction.go`

| Field | Type | Purpose |
|-------|------|---------|
| `id` | int | PK |
| `user_id` | int | Buyer/requester |
| `product_id` | int | Listing |
| `seller_id` | int | Seller |
| `buyer_name`, `buyer_phone` | string | Denormalized buyer info |
| `amount` | float64 | Transaction value (ETB) |
| `fee_amount` | float64 | Listing fee charged |
| `broker_fee` | float64 | Platform commission |
| `seller_gets` | float64 | Net seller payout |
| `transaction_type` | string | sale / rent / service / brokerage |
| `tx_scope` | string | normal / reported_agreement |
| `payment_method` | string | telebirr / cash / other |
| `payment_reference` | string | Provider TX ID |
| `status` | string | pending / completed / cancelled |

**Transaction statuses (enum):** pending, completed, cancelled

---

## Wallet System

**Table:** `wallet_accounts`  
**File:** `internal/models/ledger.go`

| Field | Purpose |
|-------|---------|
| `available_balance` | ETB available for withdrawal |
| `pending_balance` | ETB awaiting confirmation |
| `reserved_balance` | ETB reserved for pending withdrawal |

---

## Ledger Entry Types

**File:** `internal/models/ledger.go` → `LedgerTransaction.EntryType`

| Entry Type | Description |
|-----------|-------------|
| `referral_reward_a` | Registration reward for inviter |
| `referral_commission_b` | Transaction commission for inviter |
| `withdrawal_hold` | Amount reserved for withdrawal |
| `withdrawal_settle` | Withdrawal completed, balance debited |
| `withdrawal_reversal` | Failed withdrawal reversed |
| `manual_compensation` | Admin-issued balance correction |

---

## Ledger Service Operations

**File:** `internal/service/ledger_service.go`

| Function | Purpose |
|----------|---------|
| `GetWallet()` | Get wallet balance |
| `GetLedgerHistory()` | Paginated ledger entries |
| `CreditRegistrationReward()` | Credit inviter for new referral signup |
| `CreditTransactionCommission()` | Credit inviter when referred user transacts |
| `ReserveWithdrawal()` | Move balance to reserved (before payout) |
| `SettleWithdrawal()` | Debit reserved after successful payout |
| `ReleaseWithdrawalReservation()` | Return reserved to available on failure |
| `CompensateBalance()` | Admin manual credit/debit with reason |
| `GetRewardPolicy()` | Load active referral reward policy |
| `UpdateRewardPolicy()` | Update policy (requires finance:manage permission) |

---

## Referral Commission Rules

**File:** `internal/service/referral_service.go`

1. Normal buyers (tier=normal) **generate zero commission** — anti-fake-account rule
2. Commission recorded as `pending` for holding period (defined in reward policy)
3. Only after holding period: status → `confirmed`, eligible for withdrawal
4. Reversal possible during holding period (refund scenario protection)
5. `referral_suspended` = soft block (can be lifted)
6. `referral_permanently_blocked` = lifetime block with reason

---

## Withdrawal Flow

```
1. User requests withdrawal: amount, payment_method, payer_phone
2. ValidateWithdrawalAmount() — min=500 ETB, max=100,000 ETB
3. ReserveWithdrawal() — balance moved to reserved
4. Admin review: GET /admin/referral/withdrawals
5. Admin approve: PUT /admin/referral/withdrawals/:id/approve
   → SettleWithdrawal() — reserved → out + ETB paid via Telebirr/bank
6. Admin reject: PUT /admin/referral/withdrawals/:id/reject
   → ReleaseWithdrawalReservation() — reserved → available
7. Admin mark paid: PUT /admin/referral/withdrawals/:id/paid
```

---

## FP&A (Financial Planning and Analysis)

**Table:** `fpa_records`  
**Service:** `internal/service/fpa_service.go`  
**Admin endpoints:** `/admin/finance/*`

Modules:
- `forecast` — revenue projections by scenario
- `scenarios` — base / conservative / high_growth
- `actuals` — real monthly revenue data
- `tax-rules` — ERCA VAT and income tax rules
- `capacity-20m` — capacity analysis for 20M ETB milestone
- `audit-logs` — financial audit trail

**Permissions:** `profit` or `finance` (view) | `finance:manage` (modify)

---

## Admin Financial Endpoints

| Endpoint | Permission |
|----------|-----------|
| `GET /admin/transactions` | transactions |
| `GET /admin/financial/ledger` | finance or analytics |
| `GET /admin/profit/summary` | profit |
| `GET /admin/profit/by-tier` | profit |
| `GET /admin/profit/monthly` | profit |
| `GET /admin/profit/weekly` | profit |
| `GET /admin/profit/annual` | profit |
| `GET /admin/finance/forecast` | profit or finance |
| `GET /admin/finance/scenarios` | profit or finance |
| `GET /admin/finance/tax-rules` | profit or finance |
| `GET /admin/finance/actuals` | profit or finance |
| `GET /admin/finance/audit-logs` | profit or finance |
| `GET /admin/finance/capacity-20m` | profit or finance |
| `GET /admin/finance/export` | profit or finance |
| `POST /admin/financial/compensate` | finance:manage or platform_owner (executive portal) |
