# Listing and Content Fraud

**Source:** `backend/cmd/api/routes.go`, `backend/internal/database/migrations/027_products.sql`

## Listing Moderation Flow

All new listings go through an admin moderation queue before becoming publicly visible:

1. Seller creates listing → `POST /api/seller/products` → status: `pending`
2. Admin reviews → `PUT /api/admin/products/:id/review` → status: `active` or `rejected`
3. Active listings appear in public search results

This manual pre-moderation is the primary control against fake or fraudulent listings.

## Listing Fee Gate

Sellers must pay a listing fee before their listing is published. The fee payment flow:

1. Seller submits listing fee → `POST /api/seller/listing-fee`
2. Admin verifies fee payment → `PUT /api/admin/fee-payments/:id/verify`
3. Fee rejection → `PUT /api/admin/fee-payments/:id/reject`

The listing fee creates a financial commitment that discourages throwaway fake listings. A seller who creates fake listings loses their listing fee.

## KYC-Gated Listing Deletion

Migration `051_listing_deletion_payment_gate_and_kyc.sql` adds infrastructure for requiring KYC before certain listing operations. This prevents anonymous actors from creating and deleting listings to manipulate search results.

## Image Validation

Product image uploads are validated:
- Maximum 20 uploads per hour per user
- File type validation (magic bytes + MIME type)
- Maximum file size enforced

This prevents automated image flooding and reduces the viability of bulk fake listing creation.

## Content Fraud Reports

Users can report fraudulent listings via `POST /api/reports`. The report is associated with the reported listing and reviewer (admin).

## Canonical Entity System

Migration `055_canonical_entity_cross_discovery.sql` implements a `canonical_entity_id` system that links products to their canonical entity (e.g., "Toyota Vitz" is a canonical entity that appears in multiple category trees). This creates accountability linkages across listings and helps detect misclassified or misrepresented items.

## Admin Listing Controls

Admins can:
- View all products including pending: `GET /api/admin/products`
- Review pending: `GET /api/admin/products/pending`
- Delete any product: `DELETE /api/admin/products/:id`
- Issue seller warnings: `POST /api/admin/users/:id/warn`
- Ban sellers: `PUT /api/admin/users/:id/ban`
