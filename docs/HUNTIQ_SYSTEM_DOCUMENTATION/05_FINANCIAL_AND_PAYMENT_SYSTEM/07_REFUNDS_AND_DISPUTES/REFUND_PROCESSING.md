# DOC-05-07-02 | Refund Processing
**Pillar:** 05 | **Status:** IMPLEMENTED | **Reviewed:** 2026-12-10

## Flow
Submit → pending → Admin reviews → approved → manual ETB transfer → mark processed
OR: Admin rejects → rejected with reject_reason

Endpoints: `GET /api/admin/refunds`, `PUT /api/admin/refunds/:id`, `PUT /api/admin/refunds/:id/process`

No automated Telebirr reverse payment. Future: Telebirr reverse payment API (P2).
