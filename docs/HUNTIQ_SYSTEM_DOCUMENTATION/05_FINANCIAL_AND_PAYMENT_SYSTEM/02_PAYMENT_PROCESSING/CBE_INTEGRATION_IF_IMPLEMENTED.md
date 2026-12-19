# CBE Payment Integration Status

**Document ID:** DOC-05-02-CBE  
**Review date:** 2026-12-18  
**Status:** `BLOCKED` / not implemented

The repository contains a `CBEAdapter` boundary that reports `ErrCBEIntegrationPending` for health, initiation, verification, and webhook processing. This reserves a provider slot; it is not a working CBE integration. A route exemption or provider name is not payment support.

No official HUNTIQ merchant agreement, provider API contract, credentials, callback verification details, or end-to-end CBE test was verified. This document therefore does not specify endpoints, signing, payloads, or settlement behavior.

Before implementation, obtain and review the official merchant material, implement authenticated initiation/query/callback handling, bind results to server-created order and amount/currency, add replay/idempotency and reconciliation, and test in an approved provider environment. Until that evidence exists, do not offer or record CBE as an available payment method.
