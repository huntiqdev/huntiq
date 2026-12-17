# DOC-01-09 | Business Workflows
**Document ID:** DOC-01-09 | **Pillar:** 01 | **Status:** IMPLEMENTED | **Reviewed:** 2026-12-10

## Core Workflow 1: Seller Creates Listing
1. Seller registers → OTP verification → `otp_verified=true`
2. Seller uploads listing → `products.status=pending`
3. Seller pays listing fee → `fee_payment_pending=true`
4. Admin verifies fee → marks `fee_paid=true`
5. Admin approves listing → `status=approved`
6. Listing visible to buyers

## Core Workflow 2: Buyer Contacts Seller
1. Buyer finds listing (location-first discovery)
2. Buyer clicks contact → `order_requests` created (`status=pending`)
3. Seller receives notification
4. Seller responds: `accepted`, `declined`, or `contacted`
5. If deal completed: seller marks `status=completed`
6. Transaction recorded in `transactions` table (seller declaration)

## Core Workflow 3: Tier Upgrade (Seller)
1. Seller selects target tier (gold/premium/ultra)
2. System checks KYC requirements
3. Payment order created (`payment_orders.status=CREATED`)
4. Telebirr checkout URL returned
5. User pays via Telebirr app
6. Webhook/poll confirms → `status=SUCCESSFUL`
7. `users.tier` updated, expiry set
8. Admin review for gold (National ID OTP required)

## Core Workflow 4: AI Discovery
1. User types question in AI chat
2. Python classifier checks domain allowance
3. If in-domain: `ProductSearchTool` queries DB
4. Gemini formats response with real listings
5. Browse URL returned for in-app navigation

## Core Workflow 5: Admin Moderation
1. Listing created → added to pending queue
2. Admin reviews at `/admin/products/pending`
3. Admin approves (with optional notes) or rejects
4. Seller notified via notifications table
