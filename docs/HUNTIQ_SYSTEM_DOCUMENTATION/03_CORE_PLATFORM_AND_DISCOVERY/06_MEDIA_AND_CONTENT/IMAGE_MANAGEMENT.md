# Image Management

**Document ID:** 03/06/IMAGE_MANAGEMENT  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** IMPLEMENTED

## Overview

Images are the most important trust and engagement signal for marketplace listings. HUNTIQ supports up to 10 images per listing and enforces format and size validation on upload.

## Upload Flow

1. The seller (or admin) selects image files in the listing creation/edit form.
2. Frontend performs basic client-side validation (file type, file size).
3. Frontend uploads each image individually to `POST /api/upload` with multipart form data.
4. Backend handler (`backend/internal/handler/upload_handler.go`) validates the uploaded file.
5. Valid images are stored in the configured media storage location.
6. The backend returns the stored image URL.
7. The seller's form collects the returned URLs and submits them with the listing payload.

## Upload Endpoint

**Endpoint:** `POST /api/upload`  
**Auth required:** Yes (verified marketplace user)  
**Handler:** `backend/internal/handler/upload_handler.go`

## Validation Rules

- **Accepted formats:** JPEG, PNG, WebP
- **Maximum file size:** 5MB per image
- **Minimum dimensions:** 400×300px (recommended; not strictly enforced)
- **Maximum images per listing:** 10

## Image Storage

Images are stored in the backend's configured media storage. The storage backend is configured via environment variables. Depending on deployment:
- **Local filesystem:** Development environments store images in a local directory
- **Object storage (S3-compatible):** Production environments use object storage for scalability and durability

The stored URL is a publicly accessible URL that can be embedded in listing cards and detail pages.

## Image Ordering

Images can be ordered within a listing. The first image is used as the thumbnail in listing cards. Sellers can reorder images in the listing edit interface.

## Image Deletion

When a listing is deleted, its associated images should be deleted from storage. The image URLs stored in the listing record are iterated over and each is deleted from the storage backend.

**Status:** This cleanup is designed but may not be fully automated in all deletion paths. Manual image cleanup may be needed in some cases.

## Profile Photo

User profile photos follow the same upload flow but are stored with a different path prefix to separate them from listing images. Maximum file size for profile photos is 2MB.

## Image Compression (Future)

**Status:** NOT_IMPLEMENTED — The backend does not currently resize or compress images on upload. If a user uploads a 5MB phone photo (high resolution), it is stored and served at full size. Image optimization (resize to max 1200×900, compress to WebP) is a recommended future enhancement to reduce storage costs and improve page load performance on mobile connections.
