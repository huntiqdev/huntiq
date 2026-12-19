# Account Deletion and Data Erasure

**Document ID:** DOC-02-05-ACCOUNT-DELETION  
**Pillar:** 02 — User Identity and Access Management  
**Review date:** 2026-12-19  
**Status:** `NOT_IMPLEMENTED` as a verified end-to-end user workflow

## Current implementation evidence

The current API route and service scan did not find a self-service user account deletion flow. The repository does not establish an OTP-confirmed deletion request, 14-day cooling-off period, scheduled user-data erasure, or the retention/deletion lifecycle described in older versions of this page. Do not use those earlier endpoint or process details as current instructions.

Some unrelated deletion behavior exists, including cleanup of unverified registration records and product/image deletion. These do not constitute account erasure. Admin identity management also has separate constraints and must not be treated as a user account deletion mechanism.

## Required policy and evidence

Account deletion requires an approved policy covering identity confirmation, active sessions, listings, enquiries, financial/referral records, legal retention, user notification, and completion evidence. The repository review did not verify a complete implementation or production deletion job.

See the [implementation status register](../../12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/10_MASTER_REGISTERS/IMPLEMENTATION_STATUS_REGISTER.md), [data lifecycle](../../09_DATA_AND_DATABASE_ARCHITECTURE/09_DATA_LIFECYCLE_AND_RETENTION.md), and [data retention and deletion](../../08_SECURITY_AND_COMPLIANCE/10_COMPLIANCE_AND_ASSURANCE/DATA_RETENTION_AND_DELETION.md). Live data retention settings were not inspected.
