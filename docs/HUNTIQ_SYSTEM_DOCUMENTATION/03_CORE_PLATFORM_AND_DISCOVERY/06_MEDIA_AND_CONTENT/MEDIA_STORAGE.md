# Media Storage

**Document ID:** 03/06/MEDIA_STORAGE  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** PARTIALLY_IMPLEMENTED

## Current storage path

The inspected image upload handler writes files to a local filesystem directory. `UPLOAD_DIR` selects the directory and defaults to `./uploads`; the backend returns a URL based on its configured application base URL. No S3, R2, object-storage provider selection, bucket credentials, or storage abstraction was found in this upload handler.

Uploaded filenames are generated from random bytes and the detected image extension. The handler creates the upload directory with restrictive permissions and writes files with owner-only permissions, subject to the host operating system and deployment configuration.

## Deployment implications

Local filesystem writes do not establish durable backups, shared storage across replicas, CDN delivery, or object-store availability. Production durability and public-access behavior depend on the runtime filesystem, reverse proxy/static serving, container volumes, and backup configuration; those were not verified here.

The repository includes listing deletion paths, but no general orphaned-file cleanup job was found in the inspected upload and product paths. Do not claim uploads are automatically deleted in every listing deletion scenario.

## Implementation references

- Upload handler: `backend/internal/handler/upload_handler.go`
- Upload directory and size config: `backend/internal/config/config.go`
- Product image URL acceptance: `backend/internal/service/product_service.go`
- Listing media: [Listing Image Uploads](IMAGE_MANAGEMENT.md)
