# DOC-01-12 | Business Risks and Assumptions
**Document ID:** DOC-01-12 | **Pillar:** 01 | **Status:** IMPLEMENTED | **Reviewed:** 2026-12-10

## Known Risks

| Risk | Severity | Mitigation |
|------|---------|-----------|
| Payment in demo mode — no real revenue | Critical | Switch `payment_operating_mode=production` with live Telebirr credentials |
| Fayda KYC unavailable — no real identity verification | High | Activate when NIDP integration goes live |
| Admin page URL bypass (5 pages) | Critical | Add page-level guards (see ADMIN_ISSUES.md) |
| Single server deployment — no HA | High | Requires load balancer + PostgreSQL replication for production |
| Email delivery not configured — admin may be locked out | High | Inject EmailSender before production |
| Secrets in .env file | High | Migrate to secrets vault before production |
| cbE/Chapa payment not implemented | Medium | Only Telebirr available |
| No real-time messaging | Medium | Order request system is text-only |
| 90 location zones lack GPS bboxes | Low | Cannot GPS-match to zone level |

## Assumptions
1. Telebirr is available and working for Ethiopian mobile money payments
2. Users have Ethiopian Ethio Telecom phone numbers (Safaricom excluded by design)
3. Admin team will manually verify listing fees and KYC documents
4. Fayda/NIDP will be activated before requiring Gold membership
5. Deployment is behind a reverse proxy (Nginx/Cloudflare) for TLS termination
