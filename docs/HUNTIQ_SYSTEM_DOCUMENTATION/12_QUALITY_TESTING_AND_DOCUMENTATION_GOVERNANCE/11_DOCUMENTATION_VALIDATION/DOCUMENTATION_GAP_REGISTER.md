# Documentation Gap Register

**Source:** platform-level gaps surfaced across all pillars

## Purpose

Registers capabilities and operational functions that are **not implemented** in the platform, so readers never mistake silence for absence. Each gap names the consequence and the pillar where it is elaborated.

## Register

| # | Gap | Consequence | Elaborated In |
|---|-----|-------------|---------------|
| G-01 | Automated test suites (Go/Python/frontend) removed | No automated behavioral verification; regression protection is build gates + manual smoke | Pillar 12 testing docs |
| G-02 | Metrics/tracing/alerting pipelines | No latency/error/fallback telemetry; incidents detected manually | Pillar 11 observability docs |
| G-03 | Backup and restore automation/testing | Data-loss exposure bounded by platform policy only; RTO unproven | Pillar 11 DR doc |
| G-04 | Deployment automation (CD, orchestration, blue/green) | Releases are manual platform deployments; rollback is redeploy/restore | Pillar 11 deployment docs |
| G-05 | Vulnerability scanning/Dependabot | CVE exposure of dependencies unknown between reviews | Pillar 08/12 security testing |
| G-06 | AI engine restart watchdog | Engine crash disables AI until full process restart | Pillar 07/11 |
| G-07 | Session/search-analytics cleanup jobs | Only four worker jobs ship (expiry, unverified-user cleanup, OTP+activity cleanup, commission confirmation); orphaned sessions and search aggregation lack scheduled jobs | Pillar 09/10 worker documents |
| G-08 | Expired-listing row deletion | Expiry job transitions status and notifies, but rows past expiry are not deleted (retention beyond status change is manual) | Pillar 09 lifecycle doc |
| G-09 | Redis-backed limiter state for multi-instance | Horizontal scaling would multiply effective rate limits | Pillar 11 capacity doc |
| G-10 | Object storage for uploads | Instance-local disk blocks elastic scaling and separate backup need | Pillar 11 storage doc |
| G-11 | Chapa/CBE live integrations | Only Telebirr (demo) available; multi-gateway payments unavailable | Pillar 05/06 |
| G-12 | NIDP/Fayda provider activation | National-ID KYC cannot complete despite adapter readiness | Pillar 02/05 |
| G-13 | Email/OTP delivery provider injection (SMS beyond OTP plumbing) | `EmailSender` interface and `otp_gateway` setting exist without an injected provider; OTP codes fall back to server logs — notification emails and reliable admin email 2FA unavailable until a sender is injected | Pillar 06/08 |
| G-14 | Data subject export/deletion endpoints | No account data download or delete-account API | Pillar 08 privacy doc |
| G-15 | Structured security event logging | Auth failures/limit rejects unobservable in logs | Pillar 08 logging doc |
| G-16 | Accessibility tooling and audits | WCAG conformance unverified | Pillar 12 accessibility testing |
| G-17 | Page-level guards on five admin console pages | Deep-link access beyond intended guard depth | Pillar 02/08 defect entries |
| G-18 | Frontend/backend role parity for three executive roles | Entitled roles blocked at frontend | Pillar 02/08 defect entries |
| G-19 | Real dashboard data for non-analytics admin roles | Placeholder values presented | Pillar 02 defect entry |
| G-20 | Down migrations/schema reversal | Schema rollback requires backup restore | Pillar 09/11 rollback docs |

## Closure Discipline

Closing a gap requires: implementing the capability, updating the affected pillar documents and registers, appending the changelog entry, and marking the row resolved here with the commit reference.
