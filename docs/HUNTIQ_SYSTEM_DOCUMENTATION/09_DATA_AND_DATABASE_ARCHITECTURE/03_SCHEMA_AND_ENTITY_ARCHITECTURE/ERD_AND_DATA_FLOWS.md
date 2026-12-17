# ERD and Data Flows

**Source:** `backend/internal/database/migrations/`

## Core Entity Relationships (Textual ERD)

```
USERS (users)
  ├── [1:N] PRODUCTS (products.seller_id)
  │     ├── [1:N] PRODUCT_IMAGES (product_images.product_id)
  │     ├── [1:N] PRODUCT_ATTRIBUTES (product_attributes.product_id)
  │     └── [N:1] CATEGORY_HIERARCHY (products.category_id)
  │           └── [N:1 self] CATEGORY_HIERARCHY (category_hierarchy.parent_id)
  │
  ├── [1:N] ORDER_REQUESTS (order_requests.buyer_id)
  │     └── [N:1] PRODUCTS (order_requests.product_id)
  │
  ├── [1:N] TRANSACTIONS (seller_id or buyer_id)
  │     └── [N:1] PRODUCTS (transactions.product_id)
  │
  ├── [1:1] ADMIN_PERMISSIONS[] (admin_permissions.admin_id)
  ├── [1:N] ADMIN_PASSKEYS (admin_passkeys.admin_id)
  ├── [1:N] USER_REFRESH_TOKENS (user_refresh_tokens.user_id)
  ├── [1:N] NOTIFICATIONS (notifications.user_id)
  └── [1:N] OTP_CODES (otp_codes.user_id)

CATEGORY_HIERARCHY
  ├── [1:N self] children (parent_id)
  ├── [1:N] CATEGORY_ALIASES (category_aliases.category_id)
  └── [1:N] CATEGORY_ATTRIBUTES (category_attributes.category_id)

LOCATION_HIERARCHY
  └── [1:N self] children (parent_id)
  └── PRODUCTS reference location_id → location_hierarchy(id)
```

## Product Listing Data Flow

```
Seller creates listing
        │
        ▼
POST /api/seller/products
        │
        ▼
products table (status: 'pending')
        │
        ├── product_images records
        └── product_attributes records
        │
        ▼
Admin reviews listing
PUT /api/admin/products/:id/review
        │
        ▼
products.status = 'approved'
        │
        ▼
Visible in GET /api/products (public)
```

## Order and Transaction Data Flow

```
Buyer places order
POST /api/orders
        │
        ▼
order_requests (status: 'pending')
        │
        ▼
Seller accepts order
PUT /api/seller/orders/:id
        │
        ▼
order_requests (status: 'accepted')
        │
        ▼
Seller records transaction
POST /api/transactions
        │
        ▼
transactions (status: 'pending')
        │
        ▼
Admin verifies transaction
PUT /api/admin/transactions/:id/status
        │
        ▼
transactions (status: 'completed')
```

## Membership Upgrade Data Flow

```
User initiates upgrade
POST /api/membership/upgrades
        │
        ▼
upgrade_requests (status: 'pending')
        │
        ▼
Payment checkout
POST /api/payments/checkout
        │
        ▼
Payment order created (unified payment tables)
        │
        ▼
Telebirr / Chapa payment
        │
        ▼
Webhook received → payment verified
POST /api/payments/webhook/:provider
        │
        ▼
users.seller_tier / buyer_tier updated
upgrade_requests.status = 'approved'
```

## AI Chat Data Flow (Stateless)

```
User sends chat message
POST /api/ai/chat
        │
        ▼
AIService.ProcessQuestion()
        ├── SELECT from products (product search)
        ├── SELECT from search_analytics (trend summary)
        └── POST to Python /chat (Gemini API)
        │
        ▼
ChatResponse returned to user
(Nothing persisted to database)
```
