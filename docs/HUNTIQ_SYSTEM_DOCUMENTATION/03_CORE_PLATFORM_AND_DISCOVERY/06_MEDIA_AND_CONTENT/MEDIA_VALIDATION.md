# Media Validation

**Document ID:** 03/06/MEDIA_VALIDATION  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** IMPLEMENTED

## Validation Layers

Media validation occurs at two points:
1. **Frontend (client-side):** File type and size checked before upload begins, providing immediate feedback.
2. **Backend (server-side):** Authoritative validation against the actual file content, not just the file extension.

## File Type Validation

Backend validation checks the MIME type from the actual file content (magic bytes), not from the file extension:
- Accepted: `image/jpeg`, `image/png`, `image/webp`
- Rejected: all other types (SVG, GIF, TIFF, PDF, executable, etc.)

Checking magic bytes prevents extension spoofing attacks (renaming a .php file to .jpg to bypass extension checks).

## File Size Limits

| Media Type | Maximum Size |
|---|---|
| Listing image | 5MB |
| Profile photo | 2MB |
| Entity logo | 2MB |
| Banner image (admin) | 5MB |

Oversized files are rejected with `413 Payload Too Large` and a descriptive error message.

## Dimension Checks

**Status:** PARTIAL — The backend validates file format and size. Explicit minimum dimension checks (e.g., rejecting images smaller than 400×300px) are not fully enforced. Very small images (thumbnails, icons) may be uploaded but will render poorly on listing pages.

Future enhancement: add dimension validation using an image decoding library to ensure a minimum useful resolution.

## Image Content Safety

**Status:** NOT_IMPLEMENTED — Automated image content moderation (detecting explicit content, violence, etc.) is not implemented. HUNTIQ relies on the AI text content policy (title/description) and manual admin review for content moderation.

Future: integrate an image safety API (e.g., Google Cloud Vision SafeSearch) to automatically flag inappropriate images.

## Image Metadata Stripping

For privacy, image EXIF metadata (which may contain GPS coordinates, device information, timestamps) should be stripped from uploaded images before storage.

**Status:** NOT_IMPLEMENTED — EXIF stripping is not currently applied. This is a privacy gap. Users who upload photos taken on GPS-enabled devices are inadvertently sharing their location in the image metadata.

Recommended fix: use an image processing library (Go: `github.com/disintegration/imaging` or similar) to decode and re-encode images, dropping EXIF data in the process.
