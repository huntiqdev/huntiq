# Audit Trails and Compliance
> Source-verified. 2026-12-10

---

## 1. Admin Audit Log
**Table:** `audit_logs`  
**Character:** Immutable append-only — no DELETE endpoint

Fields: `id`, `domain`, `actor_user_id`, `action` (enum), `target_user_id`, `product_id`, `details` (jsonb), `ip_address`, `created_at`

Enum values: approve, reject, flag, edit, delete, note, activate, deactivate, tier_change, permission_change, create, setting_change, invitation

**Admin endpoint:** `GET /admin/logs` (requires `logs` permission)

## 2. Settings Change Log
**Table:** `settings_change_log` (via migration 032)  
Fields: `setting_key`, `old_value`, `new_value`, `changed_by`, `change_reason`, `ip_address`, `created_at`

The `/admin/settings` page requires an audit reason before saving — enforced in frontend (`handleSave` checks changeReason).

**Admin endpoint:** `GET /admin/settings/log`

## 3. User Activity Logs
**Table:** `user_activity_logs` (via migration 032)  
Fields: `user_id`, `event`, `phone`, `email`, `user_type`, `ip_address`, `user_agent`, `success`, `failure_reason`, `metadata`, `created_at`

**Admin endpoint:** `GET /admin/activity-logs` (requires `logs` or `otp_logs`)

## 4. OTP Audit Logs
**Admin endpoint:** `GET /admin/otp-logs` (requires `otp_logs` permission)

## 5. SMS Delivery Logs
**Table:** `sms_delivery_log` (implicit via SMS model)  
Fields: `phone_masked`, `purpose`, `provider`, `provider_ref`, `status` (queued/delivered/failed/rejected), `error_category`, `retry_count`  
**Admin endpoint:** `GET /admin/sms/logs`

## 6. Job Execution Log
**Table:** `job_execution_log`  
Fields: `job_name`, `status` (success/failed/running), `started_at`, `completed_at`, `duration_ms`, `records_processed`, `error_message`  
**Admin endpoint:** `GET /admin/operations/jobs`

## 7. Financial Audit Logs
**Table:** `financial_audit_logs` (via 016_financial_tables)  
Fields: `user_id`, `scenario_id`, `action`, `details` (jsonb), `ip_address`, `created_at`  
**Admin endpoint:** `GET /admin/finance/audit-logs`

## 8. Taxonomy Audit Logs
**Table:** `taxonomy_audit_logs` (via 032_audit_log_tables)  
Fields: `admin_id`, `category_id`, `action`, `old_values` (jsonb), `new_values` (jsonb), `reason`, `ip_address`  
**Admin endpoint:** `GET /admin/classification/audit-logs`

## 9. Admin Session Log
**Table:** `admin_sessions`  
Full session lifecycle: IP address, user agent, portal, idle timeout, absolute expiry, revocation reason  
**Admin endpoint:** `GET /admin/security/active-sessions`

## 10. Admin Auth Attempts
**Table:** `admin_credentials` (also stores challenges)  
Auth attempts logged with identifier, IP, portal, success/failure, reason

## 11. Referral Reward Policy Versioning
**Table:** `referral_reward_policies` + policy version history  
Every policy change is immutable — full version trail preserved

## 12. Classification Change Tracking
**Admin endpoint:** `GET /admin/classification/impact-analysis`  
Tracks downstream impact when categories are reorganized

## 13. Compliance Boundaries Known

| Area | Status |
|------|--------|
| GDPR-style consent management | ❓ Not implemented — privacy page exists but no consent DB |
| Data retention policy | ❓ Not documented in code |
| Right to erasure | ❓ No user data deletion endpoint found |
| ERCA (Ethiopian Revenue) tax compliance | ✅ Tax rules table + tax_controller admin role |
| AML/KYC audit trail | ✅ identity_verifications, verification_sessions tables |
