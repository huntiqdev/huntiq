# HUNTIQ System Glossary

**Document ID:** DOC-000-GLOSSARY  
**Review date:** 2026-12-19

This glossary defines shared business and technical terms. Capability status is recorded in the [implementation status register](12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/10_MASTER_REGISTERS/IMPLEMENTATION_STATUS_REGISTER.md).

## A

**Administrator approval** — An auditable decision record for a high-risk action. Approval does not itself grant permission, geographic scope, or execute the target operation.

**Administrator role** — A staff classification used by server authorization and permission defaults. A role name or account list does not prove a live account is active.

**API route** — A registered HTTP method and path in the Fiber application. Route presence does not establish successful end-to-end behavior.

## B

**Broker** — HUNTIQ's business role in connecting people around listings and opportunities. Broker mediation does not make HUNTIQ an escrow holder or proof-of-payment service.

**Buyer enquiry / order request** — A request expressing interest in a listing. It is distinct from a completed transaction, provider payment, lease, or fulfillment.

## C

**Canonical classification** — A normalized taxonomy or placement reference used to categorize listings. A category does not verify identity, quality, certification, or fulfillment.

**City-first location** — The product requirement that uses city as the primary operational location choice. Lower geographic levels and coordinates are separate data and may be incomplete.

## D

**Development payment simulator** — A restricted test-only payment path that records an internal simulated decision. It does not use a production provider or move money and is never evidence of production settlement.

## E

**Entitlement** — A server-side capability granted to an account, such as membership features. Entitlement state is separate from a payment order or provider settlement.

## F

**Fayda / NIDP** — Ethiopia's national identity program and provider boundary referenced by HUNTIQ identity code. Provider access and a complete production verification flow are not established by source presence.

**FP&A** — Financial planning and analysis records and calculations. Forecasts are planning data, not settled cash or a general ledger.

## G

**Gemini integration** — The optional external model path used through HUNTIQ's AI service boundary. A key or adapter does not prove provider availability, quality, or production operation.

## I

**Implementation status** — One of `IMPLEMENTED`, `PARTIALLY_IMPLEMENTED`, `IN_PROGRESS`, `PLANNED`, `NOT_IMPLEMENTED`, `BLOCKED`, `UNVERIFIED`, `DEPRECATED`, or `REMOVED`, as defined in the reader guide.

## L

**Listing** — A published or pending item represented by HUNTIQ's listing/product structures. It may describe a sale, rental, service, job, or announcement; the data model alone does not implement every downstream workflow.

## M

**Membership tier** — One of Normal, Gold, Premium, or Ultra. The current entitlement is a server-side account state; a tier label does not prove payment.

**Migration** — A versioned SQL file under `backend/internal/database/migrations/`. The checked-in sequence currently runs through 077. The per-database `schema_migrations` ledger determines what was applied in that environment; the live ledger was not inspected.

## O

**Opportunity** — A classified listing or announcement that may connect users, including a product, rental, service, job, or other information. Specialized hiring, lease, or service fulfillment is not implied.

## P

**Payment order** — HUNTIQ's internal record for a priced payment request. It is not a provider receipt or settlement.

**Payment reference claim** — A transaction/reference string supplied by a user for investigation. It is not independent payment evidence.

**Portal** — An administration UI workspace. Portal membership does not replace backend authentication, permission, or scope checks.

**Permission** — A server-checked authorization to perform an action or access a resource.

**Provider adapter** — Code implementing an integration boundary. It does not establish merchant enrollment, credentials, connectivity, or live support.

## R

**Referral** — Attribution and related internal records for an invitation or qualifying account event. A referral record does not establish payout.

**Role** — See *Administrator role* for staff; marketplace buyer/seller roles are account types.

## S

**Scope** — A restriction on the records an authorized administrator can access, such as a time-bounded geographic assignment. Missing or invalid scope should fail closed.

**Session authority** — Server-side state used to establish whether a presented account session remains valid. Migration 068 adds a central per-account authority; its deployment is unverified.

**Settlement** — Provider-confirmed receipt/transfer of funds under the provider's official contract. HUNTIQ does not currently verify production settlement through Telebirr or CBE.

## T

**Task assignment** — Allocation of work to a staff member/team. Individual queues exist, but a central assignment/SLA engine is not established.

**Transaction record** — A HUNTIQ marketplace record or financial record whose exact meaning depends on its owning table. It must not be treated as verified provider payment without evidence.

## W

**WebAuthn / passkey** — Public-key authenticator protocol used by administrator authentication code. Browser ceremonies and production rollout remain unverified.
