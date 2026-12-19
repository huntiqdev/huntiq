# Transactions and Concurrency

**Source:** `backend/internal/database/db.go`, `backend/internal/database/migrations/037_core_functions_and_triggers.sql`

## Transaction Usage

pgx v5 supports both single-statement and multi-statement transactions. HUNTIQ uses transactions for:

### Critical Multi-Step Operations

1. **Migration execution** — Each migration SQL file runs in a transaction. If any statement fails, the entire migration is rolled back.

2. **Payment processing** — Creating a payment order and recording the initial state uses a transaction to ensure atomicity.

3. **Membership upgrade** — Updating `users.seller_tier` and creating an `upgrade_requests` record uses a transaction.

4. **Referral commission** — Recording a referral click and creating a commission record uses a transaction.

### Implicit Single-Statement Transactions

Simple INSERT, UPDATE, DELETE operations use PostgreSQL's implicit per-statement transaction (auto-commit mode). pgx executes these without explicit `BEGIN/COMMIT`.

## Concurrency Controls

### View Count Race Condition Prevention

Product view counts are incremented using an atomic SQL update:

```sql
UPDATE products SET view_count = view_count + 1 WHERE id = $1
```

This is an atomic read-modify-write operation in PostgreSQL's row-level locking model. No application-level mutex is needed.

### OTP Expiry Race Condition

OTP verification uses a database-level expiry check:

```sql
SELECT ... FROM otp_codes WHERE user_id = $1 AND expires_at > NOW() AND used = false
```

The `used` column is set atomically with `UPDATE ... SET used = true WHERE id = $1 AND used = false`. This prevents double-use of an OTP code even if two requests arrive simultaneously.

### Concurrent Product Approval

If two admins simultaneously approve or reject the same product, the last write wins. There is no optimistic locking (no version column). This is an accepted limitation for the current scale.

## Trigger-Based Consistency

Migration `037_core_functions_and_triggers.sql` defines baseline triggers for the following operations; later migrations add additional triggers and safeguards:

| Trigger Type | Purpose |
|-------------|---------|
| `updated_at` triggers | Automatically set `updated_at = NOW()` on UPDATE |
| Audit triggers | Record changes to sensitive tables in audit log |
| Consistency triggers | Maintain derived data consistency |
| Notification triggers | Create notifications on specific events |

The `updated_at` auto-update pattern is applied to all tables with an `updated_at` column, ensuring the column is always accurate without application code responsibility.

## Connection Pool Concurrency

The `pgxpool` connection pool handles concurrent requests:
- Up to 25 simultaneous database connections
- Requests beyond the pool size queue until a connection is available
- Context cancellation propagates to the database layer (timed-out requests cancel their DB queries)

## Known Concurrency Limitation

There is no distributed locking or pessimistic locking for high-contention resources. For example:
- Two concurrent membership upgrades for the same user could both succeed
- Concurrent listing fee verification for the same listing could double-verify

These edge cases are handled by UNIQUE constraints at the database level rather than application-level locks.


The trigger set is not represented by a current live count in this document. Approval and payment verification event protections are added in migrations 073, 074, and 076. The current trigger state in a deployed database is `UNVERIFIED` until queried and tested there.
