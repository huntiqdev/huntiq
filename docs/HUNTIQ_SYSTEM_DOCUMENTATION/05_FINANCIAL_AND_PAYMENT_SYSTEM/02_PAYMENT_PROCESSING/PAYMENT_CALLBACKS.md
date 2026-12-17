# Payment Callbacks

**Document ID:** 05/02/PAYMENT_CALLBACKS  
**Pillar:** 05 — Financial and Payment System  
**Status:** IMPLEMENTED

## Callback Overview

A payment callback (also called a webhook) is an HTTP POST request sent by the payment provider to HUNTIQ after a payment is completed or failed. It is the primary mechanism by which HUNTIQ learns about payment outcomes.

## Telebirr Callback Endpoint

**URL:** `POST /api/payments/telebirr/callback`  
**Handler:** `backend/internal/handler/telebirr_handler.go`

This endpoint must be:
- Publicly accessible (no authentication required — the provider calls it)
- Highly available (payment outcomes depend on it)
- Idempotent (safe to call multiple times with the same payload)
- Fast to respond (return 200 OK quickly; process asynchronously if needed)

## Callback Payload

Telebirr sends a JSON payload with:
```json
{
  "out_trade_no": "HUNTIQ-TXN-UUID",
  "trade_no": "TELEBIRR-REF-123",
  "total_amount": "500.00",
  "trade_status": "TRADE_SUCCESS",
  "notify_time": "2024-01-15T10:30:00Z",
  "sign": "HMAC_SHA256_SIGNATURE"
}
```

Field `out_trade_no` is the HUNTIQ transaction ID that was sent in the payment initiation request. It is used to look up the corresponding transaction record.

## Callback Verification

Before processing, the callback signature is verified:
1. Extract the `sign` field from the payload
2. Compute the expected HMAC-SHA256 signature using the Telebirr shared secret
3. Compare computed signature to received signature (constant-time comparison to prevent timing attacks)
4. If signatures match: proceed with processing
5. If signatures do not match: return `401 Unauthorized`; log the failed verification attempt

## Callback Processing Flow

1. Receive callback
2. Verify signature
3. Look up transaction by `out_trade_no`
4. If transaction not found: return `404 Not Found`
5. If transaction is already `confirmed` (duplicate callback): return `200 OK` without further action (idempotency)
6. If `trade_status == "TRADE_SUCCESS"`: mark transaction `confirmed`, trigger business action
7. If `trade_status == "TRADE_FAIL"`: mark transaction `failed`, notify user

## Callback Failure Recovery

If the callback endpoint is down when Telebirr tries to deliver:
- Telebirr will retry the callback (frequency depends on their retry policy)
- HUNTIQ should implement a callback replay mechanism: store all incoming callbacks in a queue; process them in order
- **Status:** NOT_IMPLEMENTED — Callback replay/retry is not currently implemented. If the callback endpoint is down, the payment may be permanently missed until manually reconciled

## Manual Reconciliation

If callbacks are missed, an admin with the finance sub-role can manually look up Telebirr transaction status using the Telebirr reference number and manually confirm or fail the HUNTIQ transaction record.
