# Multi-Account and Collusion

**Pillar:** 08 — Security and Compliance  
**Status:** PARTIALLY_IMPLEMENTED — phone-role uniqueness and admin device governance exist; marketplace cross-account detection is not established.  
**Sources:** migration `036_users.sql`, `backend/internal/service/auth_service.go`, `backend/internal/service/admin_auth_service.go`

The users schema defines uniqueness on the pair `(phone, role)`. Phone verification and OTP controls establish control of a phone channel, not that one person has only one account. The separate admin device registry applies to administrator workstations; it is not a marketplace customer device-fingerprinting system.

No behavioral account graph, cross-account collusion score, or automated transaction relationship detector was found in the reviewed source. Admin analytics and transaction records do not by themselves constitute collusion detection. Organization member accounts are a supported business workflow, not evidence of independent identity verification.
