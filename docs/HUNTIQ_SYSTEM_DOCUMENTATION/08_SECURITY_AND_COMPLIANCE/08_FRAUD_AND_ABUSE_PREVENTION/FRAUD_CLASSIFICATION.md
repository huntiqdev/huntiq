# Fraud Classification

**Source:** `backend/internal/database/migrations/002_abuse_reports.sql`, `backend/cmd/api/routes.go`

## Fraud Taxonomy

HUNTIQ fraud is classified into five categories based on the attack surface:

### 1. Account and Identity Fraud

Attacks targeting the user registration and authentication system.

| Type | Description |
|------|------------|
| Fake account registration | Registering with false identity to bypass trust requirements |
| Account takeover | Stealing session tokens or OTP codes to hijack accounts |
| SIM swap | Intercepting OTP codes by taking over the target's phone number |
| Multi-account abuse | Creating multiple accounts to bypass per-account limits |
| Identity spoofing | Impersonating verified sellers or organizations |

### 2. Listing and Content Fraud

Attacks targeting the product listing and marketplace content.

| Type | Description |
|------|------------|
| Fake listings | Posting non-existent products to collect deposits |
| Price manipulation | Listing at inflated prices then pressuring for external payment |
| Category abuse | Miscategorizing items to reach unintended audiences |
| Image theft | Using other sellers' photos for fraudulent listings |
| Counterfeit goods | Listing counterfeit items as genuine |

### 3. Payment and Financial Fraud

Attacks targeting the payment and financial systems.

| Type | Description |
|------|------------|
| Payment bypass | Manipulating demo payment mode to unlock features |
| Webhook replay | Replaying legitimate payment webhooks |
| Chargeback fraud | Initiating chargebacks after receiving goods |
| Commission evasion | Completing transactions off-platform to avoid fees |
| Referral abuse | Creating fake referral chains to earn commissions |

### 4. Broker and Commission Fraud

Attacks specific to HUNTIQ's broker model.

| Type | Description |
|------|------------|
| Commission bypass | Completing broker transactions off-platform |
| Fake opportunity creation | Posting fake business opportunities to collect fees |
| Collusion | Buyer-seller collusion to manipulate broker metrics |

### 5. Bot and Automated Abuse

Attacks using automation to exploit platform limits.

| Type | Description |
|------|------------|
| Credential stuffing | Automated login attempts with leaked credentials |
| Rate limit evasion | Rotating IPs to bypass per-IP rate limits |
| Scraping | Automated collection of product listings and prices |
| Fake engagement | Automated view/click inflation |

## Abuse Reporting

Users can report abuse via `POST /api/reports`. Reports are stored in the `abuse_reports` table (migration `002_abuse_reports.sql`) and reviewed by admin staff with the `sellers` permission.
