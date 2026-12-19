# File Upload Security

**Pillar:** 08 — Security and Compliance  
**Status:** PARTIALLY_IMPLEMENTED — image signature/size checks and SSRF checks exist; storage and content-safety limits remain.  
**Sources:** `backend/internal/handler/upload_handler.go`, `backend/cmd/api/routes.go`, `backend/internal/config/config.go`

## Direct image upload

`POST /api/upload/image` requires authentication and uses an upload limiter of 20 requests per hour, keyed by user ID when available and otherwise IP. The handler accepts an `image` multipart field, checks nonempty size, and verifies JPEG, PNG, or WebP magic bytes. GIF is not accepted. It writes a random server-generated filename into local `UPLOAD_DIR` storage (default `./uploads`), creating directories with mode 0700 and files with mode 0600. The static route serves `/uploads`.

`main.go` currently constructs the route handler with a 20 MB limit. Although `MAX_UPLOAD_MB` is read into configuration with a 20 MB default, that value is not passed to the handler, so changing the environment variable does not change this route's limit. The handler uses 5 MB if constructed with a nonpositive limit. No image dimension processing, EXIF removal, antivirus scan, or image-content moderation was found in this path.

## External image import

`POST /api/upload/image-url` requires authentication and checks that a non-admin account has a Gold or Premium tier. It accepts HTTP or HTTPS, resolves the host, rejects private/loopback/link-local/unspecified addresses, rechecks redirect destinations, and also blocks disallowed IPs at connection time. It limits redirects to five, the request to 15 seconds, and downloaded content to 10 MB, then validates image signatures before storing it locally.

These checks reduce SSRF risk but are not an external URL allowlist. Production filesystem persistence, backups, static access controls, and deployment size limits were not verified.
