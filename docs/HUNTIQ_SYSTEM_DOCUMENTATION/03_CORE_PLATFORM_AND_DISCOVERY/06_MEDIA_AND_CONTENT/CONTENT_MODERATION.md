# Content Moderation

**Document ID:** 03/06/CONTENT_MODERATION  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** PARTIALLY_IMPLEMENTED; prohibited-term validation and admin listing review exist. Automated AI moderation and a complete user-report workflow are not established by this evidence.

## Listing Content Checks

ProductService.CreateForSeller and UpdateForSeller run a deterministic prohibited-content term check against title and description. A match rejects the request; it does not create a pending moderation case. Listing creation separately inserts a pending product that is later reviewed by an administrator.

The current create/update path does not call the Python/Gemini AI assistant, score images, assign a fraud-risk score, or automatically publish clean content. The presence of AI policy files or an AI service does not establish that those systems moderate listings.

## Administrative Review

Pending products are listed and reviewed through admin product endpoints. The review route requires the pending permission and uses the administrator scope context. Approval or rejection records the review result and notes. Approval also starts listing expiry and sets an internal fee-paid flag; see LISTING_PUBLICATION.md for that separate accounting boundary.

## Appeals and Reports

The public appeal endpoint accepts a user ID, appeal type, reason, and optional evidence references; an authenticated caller's identity overrides a supplied user ID. An admin with the appeals permission can review account and listing-rejection appeal cases. Approval can restore an appealed listing or account depending on appeal type and action.

This does not establish a complete listing-report intake, automated fraud-detection, or moderation-notification system. No moderator turnaround SLA is specified.

Source anchors: backend/internal/service/product_service.go, backend/internal/handler/admin_handler.go, backend/internal/handler/buyer_handler.go, backend/internal/repository/admin_operations_repo.go, backend/cmd/api/routes.go, and backend/ai/policy.json (policy-file presence only).
