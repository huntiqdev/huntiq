# Contradiction Register

**Source:** cross-document review across this documentation set

## Purpose

Records contradictions found between documentation statements, between documentation and source code, and between configuration sources. Resolution rule: source code wins; documentation is corrected; the contradiction is logged here so history is preserved.

## Register

| # | Contradiction | Sources in Tension | Resolution Recorded |
|---|---------------|--------------------|--------------------|
| C-01 | Gemini model default value | `backend/internal/config/config.go` default `gemini-3.5-flash` vs `backend/ai/policy.json` documenting `gemini-1.5-flash` | Runtime truth is the `GEMINI_MODEL` env override; both defaults recorded with drift note in Pillar 07/10 version matrix and the parameter register — no silent pick |
| C-02 | Admin security login location | Legacy assumptions of `/admin/security-login` vs actual route behavior | Frontend route resolves notFound; real portal is `/security-console/login` — documented in routing doc and portal inventory |
| C-03 | Payment integration claims | Marketing-level implication of multiple live gateways vs code reality | Register records Telebirr implemented (demo posture), Chapa/CBE stubs only — enforced across Pillar 05/06 and the integration register |
| C-04 | Testing posture | Any statement implying live automated suites vs deletion history | All quality documents state suites were deleted; verification today is build/type gates + recorded manual smoke — asserted in every affected document |
| C-05 | Role entitlement descriptions | Backend permission model allowing executive roles vs frontend blocking them | Treated as defect (BR-21), not as a capability claim; both layers' behavior documented |
| C-06 | Admin dashboard analytics claims | Dashboard page rendering data for all roles vs backend analytics gating | Documented as defect BR-23: non-analytics roles see placeholder data |
| C-07 | History table names inside view migration | `038_core_views.sql` header references legacy numbering (051/068) while files are renumbered 001–065 | Migration register documents renumbering consolidation; header comments treated as legacy artifacts, filenames/`schema_migrations` as truth |
| C-08 | Listing context size expectations | Broad "AI shows products" phrasing vs implementation detail | Standardized to the precise 6-card cap with browse URL continuation in Pillar 07 documents |
| C-09 | Email capability posture | Early register drafts asserted "no email/SMTP sending code anywhere" vs actual backend source | Corrected in favor of source: `internal/service/auth_service.go` defines the `EmailSender` interface with `WithEmailSender` injection and an `otp_gateway` platform setting (email/log gateways); no provider implementation is injected, so OTP codes fall back to server logs. External-dependency, integration, technology, gap, and audit documents were amended to record interface-present/provider-absent status; Pillar 02/06/08 documents already described this posture correctly |
| C-10 | Background-worker posture | Earlier documentation asserted "no background job scheduler — OTP/listing/tier cleanup not automated" vs actual backend source | Corrected in favor of source: `backend/internal/worker/` implements four boot-started jobs (listing + tier expiry, unverified-user cleanup via `cleanup_unverified_users()`, OTP + activity-log cleanup, referral commission confirmation), all wired in `cmd/api/main.go` and recorded per run in `job_execution_log`. Pillar 10 background-processes doc, Pillar 09 lifecycle/retention doc, Pillar 11 resource doc, and gap register entries G-07/G-08 were amended; master index metrics now cite the worker package |
| C-11 | Broker "lead record" storage vocabulary | Pillar 04 broker document described a `leads` entity with `lead_id`, `responded_at`, `completed_at`, per-lead `commission_rate`, and `expired`/`disputed` statuses | Corrected in favor of source: no `leads` table exists; the persisted unit is an `order_requests` row per migration `022_order_requests.sql` (product/seller/buyer contact fields, offer_price, status varchar default pending, indexes). Commission rate is applied at transaction-record time by trigger logic (default 0.05 from platform_settings — migrations 037/060). Pillar 04 broker and opportunity-lifecycle documents were amended; legacy lead vocabulary is flagged as unverified rather than asserted |
| C-12 | Admin session timeout figures | Session lifecycle document stated 2-hour inactivity / 8-hour hard TTL for admin sessions | Corrected in favor of source (`backend/internal/service/admin_auth_service.go`): idle timeout 30 minutes (normal consoles) or 15 minutes (executive portal / platform_owner); absolute lifetime 12 hours (normal) or 4 hours (executive). The refresh-token table name was also corrected to `user_refresh_tokens` |
| C-13 | Order-status persistence typing | Data-dictionary documents presented `order_status` as the persisted ENUM for orders | Corrected in favor of source: `order_requests.status` is `varchar(20)` default `pending` per migration `022_order_requests.sql`; the ENUM remains the canonical handler/API value vocabulary. The Pillar 09 data dictionary now carries an explicit persisted-type note distinguishing vocabulary from storage typing |

## Open Items

None unresolved at documentation time. New contradictions discovered in future reviews must be added to the register table above with the same fields before the conflicting documents are edited.
