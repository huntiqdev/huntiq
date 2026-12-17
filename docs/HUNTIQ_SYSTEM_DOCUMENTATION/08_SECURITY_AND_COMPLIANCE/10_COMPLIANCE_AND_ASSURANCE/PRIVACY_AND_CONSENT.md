# Privacy and Consent

**Source:** `backend/internal/config/config.go`, `backend/ai/policy.json`, `backend/internal/database/migrations/`

## Privacy Architecture

HUNTIQ's privacy approach is primarily technical (data minimization, access controls) rather than process-driven (consent management, privacy notices). No explicit consent management system is implemented in the codebase.

## Data Minimization Practices

| Practice | Implementation |
|---------|---------------|
| AI chat not stored | `retain_permanent_chat_transcripts: false` in `policy.json` |
| AI context bounded | `max_history_turns: 4` — only 4 turns sent to Gemini |
| Trend data anonymized | `anonymize_all_signals: true` in `policy.json` |
| Product search results minimal | 6 `ListingCard` objects with no buyer PII |

## User Data Access Controls

Users can access and manage their own data:

| Data Type | User Access |
|-----------|------------|
| Profile | `GET/PUT /api/seller/profile`, `GET/PUT /api/buyer/profile` |
| Orders | `GET /api/buyer/orders` |
| Notifications | `GET /api/seller/notifications`, `GET /api/buyer/notifications` |
| Referral earnings | `GET /api/seller/referral/balance` |
| Membership status | `GET /api/entitlements/me` |
| Identity verification status | `GET /api/identity/status` |

There is no "download my data" or "delete my account" API endpoint currently implemented.

## National ID Data (NIDP/Fayda)

The KYC system is designed to verify users against Ethiopia's national ID database. When active (`NIDPEnabled=true`), it will process:
- National ID number
- Biometric verification data
- Verification status

Currently `NIDPEnabled=false`. When activated, additional privacy controls and consent mechanisms for national ID data will be required.

## AI Privacy Controls

The AI subsystem implements specific privacy protections (see `08_SECURITY_AND_COMPLIANCE/04_AI_GOVERNANCE/AI_PRIVACY.md`):
- `USER_PRIVACY_PROTECTION` intent blocks user data extraction via AI
- No user PII in Gemini prompts
- No persistent chat storage

## Missing Privacy Controls

| Control | Status |
|---------|--------|
| Explicit user consent tracking | ❌ Not implemented |
| Privacy policy acceptance recording | ❌ Not implemented |
| Data deletion (right to be forgotten) | ❌ No endpoint |
| Data portability (download my data) | ❌ No endpoint |
| Cookie consent management | ❌ Not implemented |
| Privacy impact assessment documentation | ❌ Not documented |
