# Telebirr Integration

**Document ID:** 05/02/TELEBIRR_INTEGRATION  
**Pillar:** 05 — Financial and Payment System  
**Status:** DEMO_MODE

## Overview

Telebirr is Ethio Telecom's mobile money service — the most widely used mobile payment platform in Ethiopia. HUNTIQ integrates Telebirr for membership upgrade payments and listing fee payments.

**Current Status: DEMO MODE** — The integration is coded and deployed but runs against a simulator. No real money is transferred in the current deployment.

## Integration Architecture

```
User (browser/mobile) → HUNTIQ Backend → Telebirr API
                           ↑                  |
                           |                  ↓
                      HUNTIQ DB ←── Telebirr Callback
```

## Payment Initiation

**Handler:** `backend/internal/handler/telebirr_handler.go`

1. User selects payment option on HUNTIQ
2. HUNTIQ backend creates a pending transaction record
3. HUNTIQ backend sends a payment request to Telebirr API:
   - Amount in ETB
   - Reference ID (HUNTIQ transaction ID)
   - Customer phone number
   - Callback URL
4. Telebirr returns a redirect URL or USSD code
5. User is redirected to Telebirr to complete payment
6. In demo mode: payment is auto-approved with a simulated callback

## Payment Callback

**Endpoint:** `POST /api/payments/telebirr/callback`  
**Handler:** `backend/internal/handler/telebirr_handler.go`

When payment is completed (or failed), Telebirr sends a POST request to this endpoint with:
- Transaction status (success/failure)
- Telebirr reference number
- Amount
- Timestamp
- Signature (HMAC for authenticity verification)

**Callback processing:**
1. Verify the HMAC signature using the shared secret
2. Look up the HUNTIQ transaction by reference ID
3. If status == success: mark transaction as confirmed; trigger business action (tier upgrade, listing fee credit)
4. If status == failure: mark transaction as failed; notify user

## Telebirr Configuration

Environment variables required:
```
TELEBIRR_APP_ID=
TELEBIRR_APP_KEY=
TELEBIRR_PUBLIC_KEY=
TELEBIRR_BASE_URL=
TELEBIRR_CALLBACK_URL=
TELEBIRR_DEMO_MODE=true
```

## Idempotency

Callback handlers must be idempotent — if Telebirr sends the same callback twice (a common occurrence), the second callback must not create a duplicate transaction or trigger the business action twice.

Implementation: check if the transaction is already in `confirmed` state before processing. If confirmed: return 200 OK without any further action.

## Activation for Production

To activate real Telebirr payments:
1. Obtain production Telebirr API credentials from Ethio Telecom
2. Update environment variables with production values
3. Set `TELEBIRR_DEMO_MODE=false`
4. Test with a small real payment before going live
