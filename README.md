# HUNTIQ

HUNTIQ is a Go/Fiber API and Next.js application for listings and broker-mediated enquiries. It supports sale and rental listings, services, jobs, announcements, member accounts, and administration. A buyer enquiry or seller-declared outcome is not evidence of a completed or paid transaction.

## Repository map

| Path | Purpose |
|---|---|
| [`backend/`](backend/) | Go API, domain services, migrations, seed data, AI and provider adapters |
| [`frontend/`](frontend/) | Next.js App Router application and browser clients |
| [`docs/HUNTIQ_SYSTEM_DOCUMENTATION/`](docs/HUNTIQ_SYSTEM_DOCUMENTATION/00_MASTER_INDEX.md) | Authoritative system documentation, implementation statuses, and audit records |
| [`backend/internal/database/migrations/`](backend/internal/database/migrations/) | Versioned PostgreSQL schema changes; latest checked-in migration is 077 |

## Current implementation notes

- The API uses Go 1.26 and Fiber v2; the web application uses Next.js 16, React 19, and TypeScript.
- PostgreSQL is the system of record. The checked-in schema is represented by migrations 001–077; this does not prove those migrations are applied to a live database.
- The administration UI has six named console experiences and a shared Finance workspace. They use one application and identity system.
- A development payment simulator exists behind development and test-account controls. It does not transfer money or prove payment. Telebirr and CBE production adapters are pending official provider configuration and end-to-end verification.
- SMS provider code exists, including an AfroMessage adapter, but provider connectivity and delivery are not established by source presence alone.
- See the [implementation status register](docs/HUNTIQ_SYSTEM_DOCUMENTATION/12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/10_MASTER_REGISTERS/IMPLEMENTATION_STATUS_REGISTER.md) for current capability state and evidence limits.

## Start with the documentation

Use the [master index](docs/HUNTIQ_SYSTEM_DOCUMENTATION/00_MASTER_INDEX.md) for navigation, the [reader guide](docs/HUNTIQ_SYSTEM_DOCUMENTATION/00_DOCUMENTATION_README.md) for status conventions, and the [full document inventory](docs/HUNTIQ_SYSTEM_DOCUMENTATION/12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/12_FINAL_SYSTEM_AUDIT/DOCUMENT_INVENTORY.md) to find any Markdown file in the repository.

Development and deployment procedures are documented in [local development](docs/HUNTIQ_SYSTEM_DOCUMENTATION/11_INFRASTRUCTURE_AND_OPERATIONS/03_LOCAL_DEVELOPMENT_ENVIRONMENT.md) and [environment configuration](docs/HUNTIQ_SYSTEM_DOCUMENTATION/11_INFRASTRUCTURE_AND_OPERATIONS/04_DEPLOYMENT_ARCHITECTURE/ENVIRONMENT_CONFIGURATION.md). Check those documents against the environment you are using before supplying credentials or starting services.

## Evidence boundary

Documentation distinguishes checked-in code and migration evidence from runtime verification. Production provider credentials, live administrator assignments, migration application state, backup operations, and deployment monitoring were not inspected for this documentation audit. Do not use a repository credential note as a production account inventory.
