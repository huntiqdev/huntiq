# Broker Workflow Accountability

**Document ID:** DOC-04-11  
**Pillar:** 04 — Central Broker and Opportunity System  
**Review date:** 2026-12-19  
**Status:** `PARTIALLY_IMPLEMENTED`

## Evidence captured today

HUNTIQ records order-request status and seller-submitted agreement reports. Reports remain unverified until an independent process establishes evidence; the current report endpoint does not collect provider settlement proof. An accepted or completed order-request status is a user workflow declaration, not proof of a completed sale, lease, or payment.

Contact-privacy requests and decisions are separately recorded and audited. Referral reward records and withdrawal decisions are also separate financial workflows; they are not broker fee events tied to every listing enquiry.

## Known accountability gaps

- The repository does not establish independent proof that off-platform goods changed hands or rent was paid.
- No supported broker commission collection or commission-dispute lifecycle is established for completed marketplace sales.
- A manual withdrawal reference is not a provider confirmation or independently verified disbursement.
- Broad analytics and anomaly-detection rules described in older drafts are not established as implemented controls.

## Current responsibilities

Admins can review the specific moderation, contact-privacy, transaction-report, finance, and approval records exposed by current routes and permissions. Each action's authority and audit behavior must be checked in its owning handler/service and the admin status report; this page does not imply one unified trust-and-safety case engine.

See [broker business rules](13_BROKER_BUSINESS_RULES.md), [transaction report lifecycle](08_OPPORTUNITY_LIFECYCLE.md), [financial status](../05_FINANCIAL_AND_PAYMENT_SYSTEM/00_DOMAIN_INDEX.md), and the [implementation status register](../12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/10_MASTER_REGISTERS/IMPLEMENTATION_STATUS_REGISTER.md).
