# Repository Layer

**Source:** `backend/internal/repository/`

## Repository Layer Purpose

The repository layer is responsible for all database interactions. Services call repositories; repositories never call services or handlers. All SQL queries live in the repository layer.

## Repository List

| Repository | Tables Accessed |
|-----------|----------------|
| `ProductRepo` | `products`, `product_images`, `product_attributes` |
| `CategoryRepo` | `category_hierarchy`, `category_aliases`, `category_attributes`, `category_redirects` |
| `LocationRepo` | `location_hierarchy`, `locations` |
| `UserRepo` | `users`, `user_tier_history`, `user_warnings` |
| `SellerRepo` | `users` (seller role), `seller_verification_documents` |
| `BuyerRepo` | `users` (buyer role) |
| `AdminRepo` | `users` (admin role), `admin_permissions`, `admin_sessions`, `admin_passkeys` |
| `TransactionRepo` | `transactions`, `order_requests` |
| `PaymentRepo` | Payment tables from migration 046 |
| `TelebirrRepo` | Telebirr-specific payment tables |
| `WalletRepo` | Wallet ledger tables |
| `ReferralRepo` | `referral_commissions`, `referral_withdrawals` |
| `MembershipRepo` | `upgrade_requests`, `buyer_tier_payments` |
| `NotificationRepo` | `notifications`, `admin_notifications` |
| `BannerRepo` | `hero_banners` |
| `SearchRepo` | `search_analytics` |
| `SettingsRepo` | `platform_settings`, `settings_change_log` |
| `FPARepo` | `financial_*` tables |
| `OrganizationRepo` | Organization tables |
| `UltraRepo` | ULTRA workspace tables |

## Query Pattern

All repositories use the injected `pgxpool.Pool` for queries:

```go
type ProductRepo struct {
    db *pgxpool.Pool
}

func (r *ProductRepo) GetByID(ctx context.Context, id int) (*models.Product, error) {
    var p models.Product
    err := r.db.QueryRow(ctx,
        `SELECT id, title, price, condition, status FROM products WHERE id = $1`,
        id,
    ).Scan(&p.ID, &p.Title, &p.Price, &p.Condition, &p.Status)
    if err != nil {
        return nil, err
    }
    return &p, nil
}
```

## Error Handling in Repositories

Repositories return Go errors to the service layer. The service layer is responsible for translating database errors into appropriate application errors (not found, conflict, etc.).

`pgx.ErrNoRows` is used to detect "not found" conditions.

## No ORM

There is no ORM. All SQL is handwritten, which provides:
- Full control over query plans
- No N+1 query generation
- Predictable query shapes
- Zero reflection overhead at runtime
