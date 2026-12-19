# Listing Video and Document Uploads

**Document ID:** 03/06/VIDEO_AND_DOCUMENT_MANAGEMENT  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** NOT_IMPLEMENTED for listing attachments

## Current state

The public listing upload route accepts JPEG, PNG, and WebP images. No listing video upload, video transcoding, listing PDF/DOCX attachment, or private attachment-access workflow was found in the inspected upload routes and product form.

This status is limited to listing attachments. Separate identity, organization, or administrative evidence workflows may store or reference supporting documents and should be documented in their own domain pages.

## Proposal, not approved implementation

Any future listing-attachment feature would need accepted formats and size limits, malware scanning, access rules, retention/deletion behavior, storage durability, and user-facing download behavior. Video would additionally require thumbnailing and playback/transcoding decisions. No specific architecture or rollout phase is approved by the inspected source.

## Evidence inspected

- Upload routes and handlers: `backend/cmd/api/routes.go`, `backend/internal/handler/upload_handler.go`
- Listing form image flow: `frontend/src/components/seller/ProductForm.tsx`
- Product image persistence: `backend/internal/repository/product_repo.go`
