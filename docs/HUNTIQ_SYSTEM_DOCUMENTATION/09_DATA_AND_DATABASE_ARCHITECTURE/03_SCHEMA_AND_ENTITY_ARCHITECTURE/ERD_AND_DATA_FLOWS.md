# ERD and Data Flows

**Source:** `backend/internal/database/migrations/`

## Core Entity Relationships

```mermaid
erDiagram
    USERS ||--o{ PRODUCTS : "sells (seller_id)"
    USERS ||--o{ ORDER_REQUESTS : "places (buyer_id)"
    USERS ||--o{ TRANSACTIONS : "seller_id / buyer_id"
    USERS ||--o{ ADMIN_PERMISSIONS : "admin_id (M:N via composite PK)"
    USERS ||--o{ ADMIN_PASSKEYS : "admin_id"
    USERS ||--o{ USER_REFRESH_TOKENS : "user_id"
    USERS ||--o{ NOTIFICATIONS : "user_id"
    USERS ||--o{ OTP_CODES : "user_id"
    PRODUCTS ||--o{ PRODUCT_IMAGES : "product_id"
    PRODUCTS ||--o{ PRODUCT_ATTRIBUTES : "product_id"
    CATEGORY_HIERARCHY ||--o{ PRODUCTS : "category_id"
    CATEGORY_HIERARCHY ||--o{ CATEGORY_HIERARCHY : "parent_id (self)"
    CATEGORY_HIERARCHY ||--o{ CATEGORY_ALIASES : "category_id"
    CATEGORY_HIERARCHY ||--o{ CATEGORY_ATTRIBUTES : "category_id"
    LOCATION_HIERARCHY ||--o{ PRODUCTS : "location_id"
    LOCATION_HIERARCHY ||--o{ LOCATION_HIERARCHY : "parent_id (self)"
    PRODUCTS ||--o{ ORDER_REQUESTS : "product_id"
    PRODUCTS ||--o{ TRANSACTIONS : "product_id"
    TRANSACTIONS ||--o{ REFUND_REQUESTS : "transaction_id"
```

Preserved textual mapping (authoritative anchors): `products.seller_id → users(id)`; `products.category_id → category_hierarchy(id)`; `products.location_id → location_hierarchy(id)`; `order_requests.{product_id,buyer_id}`; `transactions.{product_id,seller_id,buyer_id}`; `admin_permissions` composite PK `(admin_id, permission)`; `otp_codes.user_id`; `user_refresh_tokens.user_id`; self-referential `parent_id` trees for categories and locations; `refund_requests.transaction_id`. Full column-level catalogs live in `COLUMN_CATALOG.md` and `TABLE_CATALOG.md`.

## Product Listing Data Flow

```mermaid
stateDiagram-v2
    [*] --> pending : seller creates via POST /api/seller/products<br/>(images + attributes rows written)
    pending --> approved : admin review PUT /api/admin/products/:id/review
    pending --> rejected : admin declines
    approved --> sold : seller marks sold
    approved --> expired : expiry worker (hourly)
    sold --> [*]
    expired --> [*]
    rejected --> [*]
```

Status values are the PostgreSQL `product_status` ENUM (`pending`, `approved`, `rejected`, `expired`, `sold`); approved listings become publicly visible via `GET /api/products`.

## Order and Transaction Data Flow

```mermaid
stateDiagram-v2
    state orders(order_requests) {
        [*] --> opending : buyer POST /api/orders
        opending --> accepted : seller PUT /api/seller/orders/:id
        opending --> declined : seller declines
        accepted --> completed : transaction recorded
        opending --> ocancelled : either party cancels
    }
    state tx(transactions) {
        [*] --> tpending : seller POST /api/transactions
        tpending --> tcompleted : admin verifies PUT /api/admin/transactions/:id/status
        tpending --> tcancelled : admin/system cancels
    }
    completed --> [*]
    tcompleted --> [*]
```

Order statuses use the `order_status` ENUM (`pending`, `accepted`, `declined`, `completed`, `cancelled`); transaction statuses use `transaction_status` (`pending`, `completed`, `cancelled`). API steps preserved: order placement `POST /api/orders`, seller acceptance `PUT /api/seller/orders/:id`, transaction recording `POST /api/transactions`, admin verification `PUT /api/admin/transactions/:id/status`.

## Membership Upgrade Data Flow

```mermaid
flowchart TD
  U["User initiates upgrade<br/>POST /api/membership/upgrades"] --> UR["upgrade_requests (pending)"]
  UR --> CK["Payment checkout<br/>POST /api/payments/checkout"]
  CK --> PO["Payment order (unified payment tables)"]
  PO --> PR["Provider payment<br/>(Telebirr/CBE production adapters fail closed; development simulator is separate)"]
  PR --> WH["Webhook received → verified<br/>POST /api/payments/webhook/:provider"]
  WH --> UPD["users.seller_tier / buyer_tier updated<br/>upgrade_requests.status = approved"]
```

## AI Chat Data Flow (Stateless)

```mermaid
flowchart LR
  C["POST /api/ai/chat"] --> S["AIService.ProcessQuestion"]
  S --> Q1["SELECT products (≤6 listing cards)"]
  S --> Q2["SELECT search_analytics (trend summary)"]
  S --> P["POST Python /chat → Gemini"]
  S --> R["ChatResponse to user"]
  R -.->|"nothing persisted"| N[("no DB writes")]
```
