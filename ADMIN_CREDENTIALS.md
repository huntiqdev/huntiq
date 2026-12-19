# Administrator Credential Handling

**Status:** `REMOVED` — this repository must not contain administrator passwords, one-time codes, recovery answers, live tokens, or a reusable roster of privileged identities.

The former contents of this file were credential material and are not reproduced here. Treat any credential that may have been stored in the prior version or copied elsewhere as exposed: rotate it through the authoritative account system, revoke related sessions, and review authentication/audit records. This repository review did not access a production administrator database and cannot confirm rotation or account status.

For administrator setup, create or recover one account at a time through the approved identity process, assign a verified role/permission/scope, enroll a passkey, and retain only non-secret operational ownership records in an access-controlled system. Never put passwords or OTP values in Markdown, source control, issue attachments, or test output. See [administrator architecture and limitations](docs/HUNTIQ_SYSTEM_DOCUMENTATION/12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/12_FINAL_SYSTEM_AUDIT/ADMINISTRATION_ARCHITECTURE_IMPLEMENTATION_REPORT.md) and the [security control register](docs/HUNTIQ_SYSTEM_DOCUMENTATION/12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/10_MASTER_REGISTERS/SECURITY_CONTROL_REGISTER.md).
