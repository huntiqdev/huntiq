# DOC-08-05-06 | File Upload Security

**Document ID:** DOC-08-05-06  
**Pillar:** 08 — Security and Compliance  
**Domain:** Application and API Security  
**Implementation Status:** IMPLEMENTED  
**Version:** 1.0  
**Last Reviewed:** 2026-12-10  
**Source:** `backend/internal/handler/upload_handler.go`

---

## 1. Upload Handler Architecture

**File:** `backend/internal/handler/upload_handler.go`  
**Max file size:** 22MB (Fiber body limit) / 20MB (configurable via `MAX_UPLOAD_MB`)

### Upload Flow
```
POST /api/seller/upload
  1. detectImageType(fileHeader) → mime, extension
  2. detectImageHeader(firstBytes) → magic byte validation
  3. Write to UPLOAD_DIR/{timestamp}_{random}.{ext}
  4. Return public URL
```

---

## 2. SSRF Prevention

**Function:** `validateHostForSSRF(hostname string) error`

```go
func isDisallowedIP(ip net.IP) bool {
    return ip.IsPrivate() || ip.IsLoopback() || ip.IsUnspecified() ||
           ip.IsMulticast() || ip.IsLinkLocalUnicast() ||
           ip.IsLinkLocalMulticast() || ip.Equal(net.IPv4(0, 0, 0, 0))
}
```

Rejects image URLs that resolve to:
- Private IP ranges (10.x, 172.16.x, 192.168.x)
- Loopback (127.x, ::1)
- Link-local addresses
- Multicast addresses
- Unspecified addresses (0.0.0.0)

**URL import endpoint:** `POST /api/seller/import-image` — validates hostname before fetching

---

## 3. Mime Type Validation

**Function:** `detectImageHeader(header []byte)`

Validates by magic bytes, not by file extension or Content-Type header:
- JPEG: `FF D8 FF`
- PNG: `89 50 4E 47`
- GIF: `47 49 46 38`
- WebP: `52 49 46 46 ... 57 45 42 50`

Rejects files where magic bytes don't match declared type.

---

## 4. URL Allowlist for Image References

**Function:** `ValidateImageURL(rawURL string) bool`  
**File:** `backend/pkg/validations/image_url.go`

Rejects:
- Non-HTTPS URLs (except localhost in dev)
- File:// and data: URLs
- Hosts resolving to private/loopback IPs (SSRF prevention)
- Paths with traversal sequences (`../`)

---

## 5. Storage

Uploaded files stored at: `UPLOAD_DIR` env var (default `./uploads`)  
Served as static files at: `/uploads/*`  
No cloud storage integration currently implemented.

---

## 6. Known Limitations

| Limitation | Severity | Recommendation |
|-----------|---------|----------------|
| Local filesystem storage only | Medium | Cloud storage (S3/GCS) for production (P1) |
| No antivirus scanning | Medium | ClamAV or similar (P2) |
| No watermarking or image signature | Low | P3 |
| No rate limit on upload endpoint | Medium | Add per-user/IP rate limit (P1) |
