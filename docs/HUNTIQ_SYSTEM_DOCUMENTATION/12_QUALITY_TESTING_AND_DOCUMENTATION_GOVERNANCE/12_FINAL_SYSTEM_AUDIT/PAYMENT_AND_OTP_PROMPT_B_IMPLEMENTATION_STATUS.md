# HUNTIQ Payment and OTP Prompt B Implementation Status

**Document ID:** DOC-12-AUDIT-PROMPT-B  
**Source:** current worktree services, adapters, routes, migrations, frontend payment/admin pages, and tests.  
**Updated:** 2026-12-19  
**Status:** Safety and development foundations implemented; Prompt B is not fully accepted or production-ready.

## Implemented

- Real Telebirr and generic Ethio telecom payment adapters fail closed. They cannot create fabricated checkout or provider transaction references or report a payment as verified. CBE is represented as a future, unavailable adapter until an official merchant contract and credentials exist.
- The development payment simulator is restricted by explicit flags, an allowlist of test accounts, an isolated database name (`_dev`, `_development`, or `_test`), and demo payment mode. It has a dedicated admin permission/workspace, append-only decision records, test-only notifications, and transactional membership activation. Simulator references are stored separately from provider references.
- The existing membership checkout continues to use backend plan pricing and KYC checks. Approved simulator decisions activate the linked test membership in the same database transaction as the decision and audit record.
- Real production tier-upgrade orders can accept a user-submitted reference as a claim and expose it in a restricted finance exception workspace. `finance.payment.investigate` records evidence; a different admin with `finance.payment.verify` must review it. Verification rechecks exact amount/currency and provider-reference uniqueness, then records payment success, updates the upgrade, activates membership, and writes the audit/event records in one transaction. Rejection leaves the order unverified.
- The unauthenticated public OTP peek endpoint was removed. The development OTP console requires explicit enablement, an isolated database, allowlisted test identities, an authenticated admin session, and the `development.otp.generate` permission. OTP values are not put in audit records or persisted by the console; normal OTP hashes and purpose checks are reused.
- SMS mock-success behavior and the generic Ethio telecom request adapter were removed. An AfroMessage send adapter uses server-side environment credentials and reports provider acceptance as `queued`. A migration adds a disabled provider record without credentials.
- Added provider-pending, simulator-configuration, and SMS adapter unit tests.

## Required local development configuration

The simulator and OTP console default to disabled. To exercise them, use a non-production configuration with an isolated PostgreSQL database whose name ends in `_dev`, `_development`, or `_test`, demo payment mode, explicit test account IDs, and the appropriate admin permission. Set:

```dotenv
APP_ENV=development
PAYMENT_SIMULATOR_ENABLED=true
DEV_OTP_CONSOLE_ENABLED=true
DEVELOPMENT_TEST_ACCOUNT_IDS=<comma-separated test account IDs>
```

Only enable each console needed for the session. These flags alone do not enable access: database isolation, account allowlisting, authentication, and permission checks also apply.

AfroMessage configuration uses `AFROMESSAGE_API_KEY`, `AFROMESSAGE_IDENTIFIER_ID`, and `AFROMESSAGE_SENDER`. No values are included here. Live SMS remains unconfigured until merchant credentials are issued and a provider delivery/status workflow is operational.

## Still required for full Prompt B acceptance

- Select and implement the HUNTIQ merchant's official Telebirr integration flow with issued credentials, test-bed verification, authenticated callback handling, provider query recovery, and health monitoring. Public documentation reviewed includes the [Telebirr developer portal](https://developer.ethiotelecom.et/user/product), [H5 C2B guide](https://developer.ethiotelecom.et/docs/H5%20C2B%20Web%20Payment%20Integration%20Quick%20Guide/Introduction), [Fabric token guide](https://developer.ethiotelecom.et/docs/MiniApp%20Integration%20with%20Supper%20APP/ApplyFabricToken), and [queryOrder guide](https://developer.ethiotelecom.et/docs/In%20App%20SDK%20Integration/queryOrder). Those sources do not provide HUNTIQ's merchant credentials or enrollment.
- Obtain CBE's official direct merchant API documentation and contract before implementing live payment support. The [public CBE merchant page](https://cbetradeunion.cbe.com.et/products/cberetail) does not establish an API contract.
- The payment exception workflow is implemented for membership tier upgrades, but finance reviewers must inspect the referenced provider query or approved settlement record outside HUNTIQ. HUNTIQ does not yet fetch or authenticate that evidence itself. No provider query/settlement connection is live, and the workflow has not been exercised against PostgreSQL.
- Configure and verify the high-risk approval policy for financial adjustments/refunds. A submitted reference or screenshot is not payment proof.
- Add durable provider-event recording and reconciliation, settlement matching, operational payment health metrics, and provider-supported refund/dispute execution after the relevant contracts are confirmed.
- Consolidate `MembershipService` and legacy `PaymentService` behind one payment lifecycle, and continue consolidating all production OTP purposes and delivery status.
- Add AfroMessage status polling/callback handling and delivery reconciliation before treating queued messages as delivered. Configure no fake fallback when provider credentials are absent.
- Apply and verify migrations in an isolated PostgreSQL environment, then run the simulator and OTP browser journeys. No test database URL was configured during this implementation, and no provider credentials were available for live tests.

## Verification run

- `GOCACHE=/tmp/huntiq-payment-promptb-gocache go test ./...` — passed.
- `GOCACHE=/tmp/huntiq-payment-promptb-gocache go vet ./...` — passed.
- Frontend `npm run lint`, `npm run typecheck`, and `npm run build` — passed in this work. Lint reports existing warnings but no errors.
- Frontend `npm test` — command passed and discovered zero tests.
- `TEST_DATABASE_URL` was unset. The migration files were not applied; database-backed integration and browser acceptance scenarios remain unverified.

See [the audit matrix](PAYMENT_AND_OTP_EXISTING_VS_MISSING_MATRIX.md) for the pre-change findings and implementation-by-area status.
