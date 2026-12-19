# Listing Image Uploads

**Document ID:** 03/06/IMAGE_MANAGEMENT  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** IMPLEMENTED; STORAGE AND IMAGE PROCESSING ARE LIMITED

## Upload flow

Authenticated clients upload one image at a time to `POST /api/upload/image` using the `image` multipart field. The backend checks file size and image signatures, writes a randomly named file to the configured local upload directory, and returns a URL. The listing form collects uploaded URLs and submits them with the product payload. Listing image-count limits are enforced separately by seller-tier service logic.

The route currently constructs the upload handler with a 20 MB limit. Although `MAX_UPLOAD_MB` is read into configuration with a 20 MB default, that config value is not passed to the handler in `main.go`; changing the environment variable does not change this route's limit. A non-positive handler argument would fall back to 5 MB. `UPLOAD_DIR` defaults to `./uploads`.

## Validations and limits

- Accepted file signatures: JPEG, PNG, and WebP.
- No minimum or maximum image dimensions are checked by the upload handler.
- No resizing, compression, EXIF stripping, or image-content moderation was found in the upload path.
- The listing form submits image URLs; it does not encode a fixed ten-image limit. Backend image-count limits are tier-configured.
- `POST /api/upload/image-url` is a separate authenticated URL-import path with its own fetch and redirect checks.

## Implementation references

- Routes: `backend/cmd/api/routes.go`
- Local file validation and writes: `backend/internal/handler/upload_handler.go`
- Runtime size and directory settings: `backend/internal/config/config.go`
- Tier image limits and listing image validation: `backend/internal/service/product_service.go`
- Client upload flow: `frontend/src/components/seller/ProductForm.tsx`

See [Media Storage](MEDIA_STORAGE.md) for the storage boundary. Durable object storage, CDN availability, and production backup behavior are not established by this upload implementation.
