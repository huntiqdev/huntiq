# Routing and Handlers

**Source:** `backend/cmd/api/routes.go` (680 lines, ~394 routes)

## Route Organization

Routes are organized into groups:

| Group | Prefix | Auth Requirement |
|-------|--------|----------------|
| Public | `/api` | None |
| Seller | `/api/seller` | RequireAuth + RequireRole("seller") |
| Buyer | `/api/buyer` | RequireAuth + RequireRole("buyer") |
| Admin | `/api/admin` | RequireAuth + RequireRole("admin") |
| Ultra | `/api/ultra` | RequireAuth |

## Handler Registry (29 Handler Types)

| Handler | Struct | Routes |
|---------|--------|--------|
| `ProductHandler` | CRUD for listings | `/api/products/*`, `/api/seller/products/*` |
| `CategoryHandler` | Category tree | `/api/categories/*`, `/api/admin/category-hierarchy/*` |
| `AttributeHandler` | Product attributes | `/api/attributes/*` |
| `ClassificationHandler` | Universal classification | `/api/classification/*` |
| `LocationHandler` | Location hierarchy | `/api/locations/*`, `/api/admin/location-hierarchy/*` |
| `AuthHandler` | Authentication | `/api/auth/*`, `/api/seller/auth*`, `/api/buyer/auth*` |
| `AdminAuthHandler` | Admin passkeys | `/api/admin/passkeys/*`, `/api/admin/auth/*` |
| `AdminHandler` | Admin operations | `/api/admin/*` (28+ endpoints) |
| `AdminHierarchyHandler` | Admin location management | `/api/admin/location-hierarchy/*` |
| `SellerHandler` | Seller operations | `/api/seller/*` |
| `BuyerHandler` | Buyer operations | `/api/buyer/*` |
| `TransactionHandler` | Transaction management | `/api/transactions/*` |
| `BannerHandler` | Hero banners | `/api/banners` |
| `ReferralHandler` | Referral program | `/api/*/referral/*` |
| `TelebirrHandler` | Telebirr payments | `/api/telebirr/*` |
| `WalletHandler` | Wallet | `/api/wallet/*` |
| `AdminFinancialHandler` | Financial admin | `/api/admin/finance/*` |
| `FPAHandler` | Financial planning | `/api/admin/finance/*` |
| `SearchHandler` | Search | `/api/search/*` |
| `IdentityHandler` | Identity verification | `/api/identity/*` |
| `OrganizationHandler` | Organizations | `/api/organizations/*` |
| `MasterDataHandler` | Master data | `/api/master-data/*` |
| `PaymentHandler` | Unified payments | `/api/payments/*` |
| `MembershipHandler` | Membership upgrades | `/api/membership/*`, `/api/entitlements/*` |
| `UltraHandler` | ULTRA workspaces | `/api/ultra/workspaces/*` |
| `UploadHandler` | File uploads | `/api/upload/*` |
| `AIHandler` | AI chat | `/api/ai/*` |
| `EntityHandler` | Universal entity | Registered via `RegisterRoutes()` |

## Route Count by Domain

| Domain | Approximate Route Count |
|--------|------------------------|
| Admin management | ~90 routes |
| Seller operations | ~25 routes |
| Buyer operations | ~20 routes |
| Auth and identity | ~25 routes |
| Products and search | ~20 routes |
| Categories and locations | ~30 routes |
| Classification | ~15 routes |
| ULTRA workspaces | ~20 routes |
| Payments and finance | ~25 routes |
| AI endpoints | 3 routes |
| Other | ~20 routes |
| **Total** | **~394 routes** |

## Handler Pattern

All handlers follow the same pattern:

```go
func (h *ProductHandler) SellerCreate(c *fiber.Ctx) error {
    userID, ok := c.Locals("userID").(int)
    if !ok {
        return c.Status(401).JSON(fiber.Map{"error": "unauthorized"})
    }
    var req CreateProductRequest
    if err := c.BodyParser(&req); err != nil {
        return c.Status(400).JSON(fiber.Map{"error": "invalid request"})
    }
    // validate req...
    product, err := h.service.CreateProduct(c.Context(), userID, req)
    if err != nil {
        return c.Status(500).JSON(fiber.Map{"error": err.Error()})
    }
    return c.Status(201).JSON(fiber.Map{"success": true, "product": product})
}
```
