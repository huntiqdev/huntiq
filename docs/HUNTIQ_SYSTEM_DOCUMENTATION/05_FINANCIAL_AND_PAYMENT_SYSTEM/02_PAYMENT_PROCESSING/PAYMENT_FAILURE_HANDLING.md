# Payment Failure Handling

**Document ID:** 05/02/PAYMENT_FAILURE_HANDLING  
**Pillar:** 05 — Financial and Payment System  
**Status:** IMPLEMENTED

## Failure Types

| Type | Description | Recovery |
|---|---|---|
| Provider unreachable | Cannot reach Telebirr API | Retry with backoff |
| User cancelled | User abandoned the payment flow | No retry; user can reinitiate |
| Insufficient funds | User's Telebirr balance too low | User must top up; can retry |
| Timeout | No callback within 15 minutes | Mark as failed; user can retry |
| Signature mismatch | Callback verification failed | Log; investigate (possible fraud) |
| Duplicate payment | Same payment submitted twice | Second is idempotently ignored |
| Provider error | Telebirr returned a 5xx error | Retry with backoff |

## Failure Detection

**Provider unreachable:** Go's HTTP client timeout triggers when Telebirr API does not respond. Backend catches the error and marks the initiation as failed.

**User cancellation:** Telebirr sends a failure callback or the timeout elapses.

**Timeout:** A background job checks for transactions in `pending` status older than 15 minutes and marks them as `failed`. Job runs every 5 minutes.

## User Communication on Failure

When a payment fails:
1. User is redirected back to the HUNTIQ payment page with a failure message
2. An SMS is sent: "Your payment for [item] failed. Please try again."
3. The failed transaction record is logged with the failure reason

The error message shown to the user is generic (not exposing internal error details): "Payment could not be processed. Please try again or contact support."

## Retry Behavior

Users can retry a failed payment:
1. User navigates back to the subscription/payment page
2. A new payment initiation is created (new transaction ID)
3. The old failed transaction record is retained for audit

There is no automatic retry — the user must explicitly choose to retry.

## Payment vs. Business Action Separation

A failed payment must NEVER trigger the business action (membership upgrade, listing fee credit). The separation between payment confirmation and business action is enforced:
- Business action is only triggered inside the callback handler's `confirmed` branch
- If the callback handler crashes after marking `confirmed` but before triggering the action: a recovery mechanism is needed

**Recovery gap:** If the backend crashes between `confirmed` DB write and business action execution, the transaction will show as confirmed but the user won't have their membership upgrade. This can be detected by admin queries and manually resolved. An idempotent business action trigger (check if action already applied before applying) would fully close this gap.
