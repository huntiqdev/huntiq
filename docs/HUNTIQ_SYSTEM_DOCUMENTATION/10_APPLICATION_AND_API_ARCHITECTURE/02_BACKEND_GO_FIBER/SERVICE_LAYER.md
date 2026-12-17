# Service Layer

**Source:** `backend/internal/service/`

## Service Layer Purpose

The service layer contains all business logic. Handlers call services, services call repositories. Services do not interact with HTTP (no Fiber context), making them testable independently.

## Service List

| Service | Responsibility |
|---------|---------------|
| `AuthService` | User registration, login, OTP, JWT, password reset |
| `SessionService` | Session lifecycle, refresh token management |
| `ProductService` | Listing creation, search, approval workflow |
| `CategoryService` / `CategoryHierarchyService` | Category tree management, alias resolution |
| `LocationService` | Location hierarchy, geocoding |
| `SellerService` | Seller profile, stats, notifications |
| `BuyerService` | Buyer profile, orders |
| `TransactionService` | Transaction recording and status |
| `PaymentService` | Unified payment orchestration |
| `TelebirrService` | Telebirr API integration |
| `WalletService` | Wallet ledger management |
| `ReferralService` | Referral tracking and commissions |
| `MembershipService` | Tier upgrade orchestration |
| `UltraService` | ULTRA workspace management |
| `OrganizationService` | Business organization management |
| `IdentityService` | National ID verification (NIDP/Fayda) |
| `BannerService` | Hero banner management |
| `NotificationService` | User and admin notifications |
| `FPAService` | Financial planning and analysis |
| `AIService` | AI orchestration (see Pillar 07) |

## Business Rule Location

Business rules are enforced in the service layer:

- **Listing fee gate** — A seller cannot post a listing without paying the listing fee (checked in `ProductService`)
- **Tier requirements** — `RequireSellerTier("gold")` for transaction history (enforced in middleware, validated in service)
- **Moderation queue** — New listings always enter `pending` status (enforced in `ProductService`)
- **Commission calculation** — Broker commission percentages applied in `TransactionService`
- **Referral validation** — Self-referral prevention in `ReferralService`

## Dependency Injection

Services are initialized in `main.go` and injected into handlers:

```go
productRepo := repository.NewProductRepo(db)
sellerRepo  := repository.NewSellerRepo(db)
productSvc  := service.NewProductService(productRepo, sellerRepo, cfg)
productHandler := handler.NewProductHandler(productSvc)
```

This constructor injection pattern makes dependencies explicit and allows testing with mock repositories.
