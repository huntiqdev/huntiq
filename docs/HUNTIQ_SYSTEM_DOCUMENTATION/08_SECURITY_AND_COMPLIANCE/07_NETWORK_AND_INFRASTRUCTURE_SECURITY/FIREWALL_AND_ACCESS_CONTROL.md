# Firewall and Access Control

**Source:** `backend/cmd/api/routes.go`, `backend/internal/middleware/`

## Application-Level Access Control

HUNTIQ's access control is implemented in the application layer, not at the firewall or network layer. The firewall configuration depends on the deployment platform.

## Route-Level Access Control Matrix

| Route Pattern | Public | Seller | Buyer | Admin | Notes |
|--------------|--------|--------|-------|-------|-------|
| `GET /api/products` | ✅ | ✅ | ✅ | ✅ | Rate limited |
| `GET /api/categories/*` | ✅ | ✅ | ✅ | ✅ | No auth required |
| `POST /api/auth/login` | ✅ | — | — | — | Rate limited |
| `GET /api/seller/*` | ❌ | ✅ | ❌ | ❌ | RequireRole("seller") |
| `GET /api/buyer/*` | ❌ | ❌ | ✅ | ❌ | RequireRole("buyer") |
| `GET /api/admin/*` | ❌ | ❌ | ❌ | ✅ | RequireRole("admin") |
| `GET /api/admin/analytics/*` | ❌ | ❌ | ❌ | ✅ | + RequirePermission("analytics") |
| `PUT /api/admin/users/:id/ban` | ❌ | ❌ | ❌ | ✅ | + RequirePlatformOwner |
| `POST /api/ultra/*` | ❌ | ✅ | ✅ | — | RequireAuth (any role) |
| `POST /api/ai/chat` | ✅ | ✅ | ✅ | ✅ | No role required |

## Admin Permission Hierarchy

Admin permissions are granular strings, not hierarchical roles. Each admin is assigned specific permission strings:

| Permission | Grants Access To |
|-----------|-----------------|
| `products` | All product listing management |
| `pending` | Pending product review and fee verification |
| `sellers` | Seller account management; user warnings and bans |
| `buyers` | Buyer account management |
| `analytics` | Analytics endpoints |
| `transactions` | Transaction listing and status updates |
| `profit` | Profit summary and financial data |
| `finance` | Financial forecast and actuals |
| `finance:manage` | Financial assumption updates |
| `settings` | Platform settings |
| `notifications` | Notification management |
| `categories` | Category hierarchy management |
| `locations` | Location hierarchy management |
| `operations` | System health |

## Recommended Infrastructure Firewall Rules

For production deployment, the following firewall rules are recommended:

| Port | Protocol | Source | Destination | Allow |
|------|---------|--------|-------------|-------|
| 443 | HTTPS | Internet | Reverse proxy | ✅ |
| 80 | HTTP | Internet | Reverse proxy | ✅ (redirect to 443) |
| 8080 | HTTP | Reverse proxy only | Go backend | ✅ |
| 5432 | TCP | Go backend only | PostgreSQL | ✅ |
| 6379 | TCP | Go backend only | Redis | ✅ |
| 8080 | HTTP | Internet (direct) | Go backend | ❌ Block |
| 5432 | TCP | Internet | PostgreSQL | ❌ Block |

The Go backend should never be directly accessible from the internet.
