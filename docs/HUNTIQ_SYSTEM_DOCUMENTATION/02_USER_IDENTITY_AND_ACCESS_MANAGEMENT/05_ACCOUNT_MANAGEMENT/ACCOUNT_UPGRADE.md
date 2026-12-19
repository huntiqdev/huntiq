# Membership Upgrade Workflow

**Document ID:** DOC-02-05-ACCOUNT-UPGRADE  
**Pillar:** 02 — User Identity and Access Management  
**Review date:** 2026-12-19  
**Status:** `PARTIALLY_IMPLEMENTED`

## Current upgrade flow

Membership plans and entitlements are read from the membership services. An authenticated user can request a progressive tier upgrade through `POST /api/membership/upgrades`; the service validates the requested transition, reads the authoritative plan price, applies any plan identity-verification requirements, and creates upgrade/payment workflow records. Upgrade requests can be listed or cancelled through the corresponding membership routes.

Payment checkout is a separate workflow. The development simulator is restricted to allowlisted test identities in an isolated development/test database. Telebirr and CBE adapters fail closed pending official provider integration and verification. A payment order, user-entered reference, or admin-entered note is not by itself proof of payment. Paid entitlements require the appropriate verified payment or authorized exception path.

## Membership rules

- Tier transitions follow the configured progressive plan rules; a request that skips a required tier is rejected.
- Plan price and entitlement limits are read server-side; the client does not choose the authoritative amount.
- Plans that require national identity verification are gated on the identity state recorded by the backend.
- Upgrade initiation does not itself activate the target entitlement.

## Evidence and limitations

Implementation is partial. Database rollout, provider payment, full browser journey, and production entitlement activation were not verified in this repository review. The older Telebirr redirect, callback-signature, immediate activation, annual plan, referral-wallet discount, and SMS confirmation steps are not established as the current flow.

Source anchors: `backend/internal/handler/membership_handler.go`, `backend/internal/service/membership_service.go`, `backend/internal/handler/payment_handler.go`, `backend/internal/payment/`, and `backend/cmd/api/routes.go`.

See [membership billing](../../05_FINANCIAL_AND_PAYMENT_SYSTEM/03_SUBSCRIPTION_AND_MEMBERSHIP_BILLING.md), [payment verification](../../05_FINANCIAL_AND_PAYMENT_SYSTEM/02_PAYMENT_PROCESSING/PAYMENT_VERIFICATION.md), and the [implementation status register](../../12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/10_MASTER_REGISTERS/IMPLEMENTATION_STATUS_REGISTER.md).
