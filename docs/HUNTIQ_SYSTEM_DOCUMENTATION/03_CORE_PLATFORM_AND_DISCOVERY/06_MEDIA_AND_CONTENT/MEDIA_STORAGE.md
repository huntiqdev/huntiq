# Media Storage

**Document ID:** 03/06/MEDIA_STORAGE  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** IMPLEMENTED

## Storage Architecture

HUNTIQ's media storage is configured through environment variables, allowing deployment to different backends without code changes.

## Storage Configuration

The storage backend is configured via:
- `STORAGE_PROVIDER` — `local`, `s3`, or `r2` (Cloudflare R2)
- `STORAGE_BASE_PATH` — base directory or bucket name
- `STORAGE_PUBLIC_URL` — the public base URL for serving files
- `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`, `AWS_REGION` — for S3-compatible providers

## Storage Types

### Local Filesystem (Development)
Files are stored in a local directory on the server. This is suitable for development and single-server deployments but not for horizontally scaled deployments (files would not be shared across instances).

Path structure: `{STORAGE_BASE_PATH}/listings/{listing_id}/{filename}`

### S3-Compatible Object Storage (Production)
Files are stored in an S3-compatible bucket (AWS S3, Cloudflare R2, or similar). This provides:
- High durability (multiple copies)
- Scalable capacity
- CDN-friendly (direct URL serving)
- Cross-instance accessibility

Path structure: `listings/{listing_id}/{filename}`

## File Naming

Uploaded files are renamed to prevent collisions and path traversal attacks:
- Original filename is discarded
- New filename: `{uuid}-{timestamp}.{extension}`
- UUID prevents enumeration; timestamp provides natural chronological ordering

## Public URL Generation

Stored files are accessed via their public URL. The URL format depends on the storage provider:
- Local: `{STORAGE_PUBLIC_URL}/uploads/{path}`
- S3/R2: `https://{bucket}.{region}.s3.amazonaws.com/{path}` or custom CDN URL

## Storage Security

- Storage buckets are configured to public-read for listing images (no authentication required to view)
- Write access requires the backend service credentials
- Admin-only uploads (e.g., banner images) may use a separate bucket with more restrictive access

## Orphaned File Cleanup

When a listing is deleted or images are removed from a listing, the corresponding storage files should be deleted. A background cleanup job can identify and remove orphaned files (files in storage with no corresponding database reference). Status: NOT_IMPLEMENTED as an automated job; manual cleanup may be needed.
