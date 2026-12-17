# Document Inventory

**Source:** filesystem inventory of `docs/HUNTIQ_SYSTEM_DOCUMENTATION/`

## Tree Shape

| Level | Count |
|-------|-------|
| Pillars (numbered domain folders) | 12 |
| Sub-directories (total) | ~57 |
| Markdown documents | ~350 (351 at skeleton creation) |
| Root documents | `00_MASTER_INDEX.md`, `00_DOCUMENTATION_README.md`, `00_SYSTEM_GLOSSARY.md`, `00_EXISTING_DOCUMENTATION_RECONNAISSANCE.md` |
| Validator artifact | `11_DOCUMENTATION_VALIDATION/validate_docs.py` |

## Inventory by Pillar

| Pillar | Contents |
|--------|----------|
| 01 Business and product architecture | 14 documents: model, personas, monetization, tiers, ULTRA positioning |
| 02 User identity and access management | ~28 documents: registration/auth, OTP, authorization, identity verification, account management, sessions/devices, admin role catalog, organizations, ULTRA identities |
| 03 Core platform and discovery | ~35 documents: listing management, sell/rent, category/taxonomy, search/discovery, location, media, discovery experience |
| 04 Central broker and opportunity system | ~19 documents: broker architecture, opportunity types, orders, organizations/ULTRA commerce |
| 05 Financial and payment system | Full set: payment processing (Telebirr live, Chapa/CBE stub-status), fees, commissions, transactions, refunds, wallet, reporting/FPA |
| 06 Communication and external integrations | 20 documents: messaging/notifications, integrations register incl. confirmed absences (WebSocket, LinkedIn, email) |
| 07 AI and intelligence | 20 documents: architecture, Gemini integration (4), prompt/context engineering (3), governance (5), classification, matching, recommendations, multilingual, monitoring, failure handling |
| 08 Security and compliance | ~44 documents: governance/inventory/threat model, identity access security, application/API security (7), data/crypto security (4), network/infra security (4), fraud prevention (9), monitoring/response (5), compliance/assurance (5) |
| 09 Data and database architecture | 18 documents: overview, inventory, schema/entity architecture (6), normalization, indexes, migrations, transactions, integrity, lifecycle, backup, performance, dictionary |
| 10 Application and API architecture | ~36 documents: system architecture, backend Go/Fiber (10), frontend Next.js (10), API architecture (7), internal communication, external dependencies, technology inventory (6), configuration |
| 11 Infrastructure and operations | 21 documents: overview, environments, local dev, deployment architecture (5), network, servers/resources, caching/storage, observability (5), DR, capacity, runbooks |
| 12 Quality/testing/documentation governance | ~58 documents: QA strategy, testing architecture (8), code quality, performance, compatibility, localization, release criteria, doc standards, parameter rules, master registers (14), validation suite (7), final audit (8), changelog/history/ownership |

## Completeness Statement

At the completion of this documentation effort, every inventory entry carries substantive, source-cited content; the empty-file count validated by the tree-wide validator is zero. Pre-existing repository documentation outside this tree was catalogued during reconnaissance in `00_EXISTING_DOCUMENTATION_RECONNAISSANCE.md` and in the repository reconnaissance report under this pillar's directory.
