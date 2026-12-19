# Fraud Classification

**Pillar:** 08 — Security and Compliance  
**Status:** IMPLEMENTED as a descriptive risk taxonomy; automated fraud classification is not established.  
**Sources:** `backend/internal/handler/buyer_handler.go`, `backend/internal/database/migrations/002_abuse_reports.sql`, admin moderation routes

This page groups potential risks for review; the categories are not a scoring engine or automatic classifier.

| Risk area | Examples |
|---|---|
| Account and identity | Account takeover, OTP abuse, identity misrepresentation |
| Listings and content | Fake inventory, misleading prices, stolen images, prohibited content |
| Payments and finance | False payment claims, unverified transaction reports, referral abuse |
| Broker workflows | Off-platform dealing or collusive activity that cannot be verified from enquiry records alone |
| Automation | Credential stuffing, scraping, spam, or rate-limit evasion |

`POST /api/reports` accepts abuse reports. A report records a claim for review; it is not a finding that fraud occurred. Review permissions and actions are route-specific. The platform's reported order/transaction flows do not establish completed settlement or chargeback data for all cases.
