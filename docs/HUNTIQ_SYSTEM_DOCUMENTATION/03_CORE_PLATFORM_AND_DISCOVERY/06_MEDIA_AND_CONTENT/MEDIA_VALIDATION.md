# Media Upload and Validation

**Document ID:** 03/06/MEDIA_VALIDATION  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** PARTIALLY_IMPLEMENTED; backend upload checks exist. Persistent production storage, image transformation, and image-content moderation are not established here.

## Image Upload

`POST /api/upload/image` accepts an image upload for an authenticated account. The backend checks non-empty content, a configured maximum file size, and JPEG, PNG, or WebP signatures (including the WebP header). It generates a random filename and writes the file to the configured local upload directory. The API returns a relative `/uploads/...` URL when `APP_BASE_URL` is unset, or an absolute URL when configured.

The frontend also applies client-side file type and size checks, but backend validation is authoritative. Listing services separately restrict image URLs to backend upload paths or accepted CDN prefixes and enforce tier-based listing image counts.

The `POST /api/upload/image-url` import path has a membership check and SSRF-oriented hostname, connection, and redirect checks. Its presence does not establish a durable external media provider.

## Unverified and Missing Processing

The reviewed path does not establish dimension checks, image re-encoding, EXIF removal, malware scanning, or automated image-content safety review. Files are stored on local disk by this handler; durable object storage and production retention/backup behavior are unverified. A complete media moderation workflow is not documented as implemented.

## Source Anchors

- Upload routes and rate limit: `backend/cmd/api/routes.go`
- Signature/size checks and local storage: `backend/internal/handler/upload_handler.go`
- Listing URL and count validation: `backend/internal/service/product_service.go`
- Frontend uploader checks: `frontend/src/components/seller/ImageUploader.tsx`
- Upload size configuration: `backend/internal/handler/upload_handler.go`, `backend/internal/handler/admin_finance_handler.go`
