# Refund Review and Processing Records

**Document ID:** DOC-05-07-02  
**Pillar:** 05 — Financial and Payment System  
**Status:** PARTIALLY_IMPLEMENTED  
**Reviewed:** 2026-12-19

## Workflow

1. Buyer or seller submits a refund request; the case starts as pending.
2. An administrator reviews it and records an approved or rejected decision and reason. The requester cannot review their own case.
3. To execute an approved refund, an authorized administrator must provide a reference and an approved central approval request for that exact refund. The approval policy requires two distinct approvals.
4. The repository marks the case processed, stores the supplied reference, and consumes the approval record.

## What processing means

The processing endpoint records a refund reference. It does not call Telebirr, CBE, Chapa, or another payment provider and does not independently verify that money moved. Processed is an internal case status, not proof of transfer or a provider-confirmed refund.

## Routes and source

- Requests: POST /api/buyer/refunds, POST /api/seller/refunds
- Admin review: GET /api/admin/refunds, PUT /api/admin/refunds/:id/review
- Execution record: PUT /api/admin/refunds/:id/processed
- Implementation: backend/internal/repository/admin_operations_repo.go
- Two-approver policy: migration 073_admin_approval_engine.sql

Live provider refund capability and transfer evidence remain unverified.
