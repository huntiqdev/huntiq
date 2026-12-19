# Listing and Content Fraud

**Pillar:** 08 — Security and Compliance  
**Status:** PARTIALLY_IMPLEMENTED — pending review, image checks, and user reports exist; payment claims and generated checks are not proof of legitimacy.  
**Sources:** `backend/internal/handler/product_handler.go`, `backend/internal/handler/upload_handler.go`, `backend/cmd/api/routes.go`, Pillar 03 listing lifecycle docs

New listings enter review as `pending`; authorized admin review can set `approved` or `rejected`. Public listing eligibility also depends on availability and expiry. A listing fee reference submitted by a seller is a payment claim subject to review, not verified provider settlement. Do not describe fee payment as a fraud-proof publication gate.

Image upload accepts JPEG, PNG, and WebP signatures, applies configured size and hourly request limits, and stores files locally. No image-content moderation, malware scan, or automatic counterfeit/fake-listing classifier was found. Prohibited-term checks and manual review are documented in the listing moderation pages.

Users can create abuse reports through `POST /api/reports`. Admin review and removal actions are permission-gated; see the route register for current endpoints. Canonical entity/category links support discovery and classification, not fraud detection.
