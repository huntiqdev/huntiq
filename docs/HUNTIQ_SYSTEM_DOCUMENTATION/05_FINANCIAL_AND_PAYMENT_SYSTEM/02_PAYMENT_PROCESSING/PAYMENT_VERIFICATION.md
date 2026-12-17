# Payment Verification

**Document ID:** 05/02/PAYMENT_VERIFICATION  
**Pillar:** 05 — Financial and Payment System  
**Status:** IMPLEMENTED

## Verification Purpose

Payment verification ensures that payment callbacks are genuine (from the payment provider, not a spoofed request) and that the payment amount matches what was expected.

## Telebirr Callback Verification

### Signature Verification
Telebirr signs callbacks using HMAC-SHA256 with a shared secret. HUNTIQ verifies the signature before processing:

```go
func verifyTelebirrSignature(payload []byte, signature string, secret string) bool {
    mac := hmac.New(sha256.New, []byte(secret))
    mac.Write(payload)
    expected := hex.EncodeToString(mac.Sum(nil))
    return hmac.Equal([]byte(expected), []byte(signature))
}
```

The comparison uses `hmac.Equal` (constant-time comparison) to prevent timing attacks.

The secret is loaded from `TELEBIRR_APP_KEY` environment variable.

### Amount Verification
After signature verification, the callback amount is compared to the expected amount in the HUNTIQ transaction record:

```go
if callbackAmount != transaction.ExpectedAmount {
    // Log discrepancy; reject callback
    return ErrAmountMismatch
}
```

This prevents an attacker from modifying the amount after signature verification (if the signature covers only some fields).

### Reference ID Verification
The `out_trade_no` (HUNTIQ's transaction ID) must match an existing, pending transaction in the database. Callbacks with unknown reference IDs are logged and rejected.

## Idempotency Check

Before processing a confirmed callback:
1. Load the transaction by reference ID
2. If status is already `confirmed`: the callback is a duplicate; return 200 OK without reprocessing
3. If status is `pending`: proceed with confirmation

This prevents double-confirmation from duplicate callbacks.

## Logging Verification Events

All verification events are logged:
- Successful verifications: timestamp, transaction ID, amount, provider reference
- Failed signature verifications: timestamp, IP, payload hash (not full payload)
- Amount mismatches: timestamp, expected amount, received amount

Failed verification logs are surfaced in the admin security monitoring dashboard. Repeated failures from the same IP may indicate an attack.

## Admin Override Verification

An admin with the finance sub-role can manually mark a transaction as confirmed after verifying with Telebirr through their merchant portal. This requires:
- The Telebirr transaction reference number
- Confirmation from Telebirr's portal that the payment succeeded
- Logging the admin ID and reason in the audit trail
