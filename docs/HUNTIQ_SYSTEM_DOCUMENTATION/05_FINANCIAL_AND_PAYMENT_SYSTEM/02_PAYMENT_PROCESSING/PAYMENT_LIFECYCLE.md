# Payment Lifecycle

**Document ID:** 05/02/PAYMENT_LIFECYCLE  
**Pillar:** 05 — Financial and Payment System  
**Status:** IMPLEMENTED

## Payment States

```mermaid
stateDiagram-v2
    [*] --> INITIATED : checkout creates transaction row
    INITIATED --> PENDING : request sent to provider
    PENDING --> CONFIRMED : verified success callback
    PENDING --> FAILED : failure callback or 15-min timeout
    FAILED --> RETRIED : user retries (new transaction record)
    FAILED --> ABANDONED : no retry
    CONFIRMED --> SETTLED : provider funds cleared (T+0 demo / T+1–T+2 production)
    CONFIRMED --> REFUND_REQUESTED : admin-approved refund
    REFUND_REQUESTED --> REFUND_PROCESSED : refund completed (wallet or provider)
    SETTLED --> [*]
    ABANDONED --> [*]
    REFUND_PROCESSED --> [*]
```

Status vocabulary note: the payment-service states above (`initiated`, `pending`, `confirmed`, `failed`, `refund_requested`, `refund_processed`) are the transaction-service lifecycle states; the PostgreSQL `transaction_status` ENUM (`pending`/`completed`/`cancelled`) covers the broker transaction record separately (see `TRANSACTION_STATUS.md`).

## State Descriptions

### INITIATED
A payment request has been created by the HUNTIQ backend. A transaction record exists in the database with status `initiated`. The payment has not yet been sent to the provider.

### PENDING
The payment request has been sent to Telebirr (or another provider). HUNTIQ is waiting for the callback. The transaction record status is `pending`. A timeout is set — if no callback is received within 15 minutes, the payment is considered abandoned.

### CONFIRMED
The payment provider sent a successful callback. HUNTIQ verified the callback signature and the amount matches. Transaction status → `confirmed`. The business action (membership upgrade, listing fee) is triggered.

### SETTLED
Funds have cleared with the payment provider. For Telebirr, this is essentially simultaneous with CONFIRMED in the demo mode context. In production, there may be a settlement delay (T+1 or T+2 business days).

### FAILED
The payment provider sent a failure callback, or the payment timed out. Transaction status → `failed`. The user is notified. No business action is triggered.

### RETRIED
User attempts the payment again. A new transaction record is created (linked to the same membership/order). The original failed transaction is not reused.

### REFUND_REQUESTED
An admin has approved a refund for a confirmed transaction. Transaction status → `refund_requested`.

### REFUND_PROCESSED
The refund has been issued to the user's wallet or processed back through the payment provider. Transaction status → `refund_processed`.

## Transition Logic

Transitions are enforced in the transaction service:
- `initiated → pending`: when payment request is sent to provider
- `pending → confirmed`: when successful callback arrives and passes verification
- `pending → failed`: when failure callback arrives or timeout passes
- `confirmed → refund_requested`: when admin initiates a refund
- `refund_requested → refund_processed`: when refund is completed

Invalid transitions (e.g., `confirmed → pending`) are rejected.
