# DOC-05-07-03 | Payment Disputes
**Pillar:** 05 | **Status:** IMPLEMENTED | **Reviewed:** 2026-12-10

## Types
1. Listing fee dispute — paid but listing rejected
2. Membership upgrade dispute — paid but tier not upgraded
3. Goods dispute — between buyer/seller (HUNTIQ facilitates, cannot resolve payment)

## Trust & Safety
`POST /api/reports` → abuse report. Admin: `GET /admin/trust/reports`

## Account Appeals
`POST /api/appeals` → appeal_type, reason, evidence_urls. Admin: `GET /admin/appeals`

No structured mediation workflow. Users contact support via `POST /api/contact`. Future: mediation workflow (P2).
