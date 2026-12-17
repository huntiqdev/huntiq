# Document Ownership and Review

**Source:** documentation standards (`08_DOCUMENTATION_STANDARDS.md`); governance model of this documentation set

## Ownership Model

The documentation set is repository-owned: there is no separate editorial board or named individual owners per document. Ownership is defined by **surface accountability** — each document is owned by whatever change touches the platform surface it describes. Concretely:

| Documentation Surface | Accountable Change Type (De Facto Owner) |
|----------------------|-------------------------------------------|
| Pillar 01–04 business/commerce docs | Any change to tiers, listing rules, broker/order flows, ULTRA/organization capabilities |
| Pillar 05 finance/payment docs | Payment/fee/commission/wallet/FPA code or credential-surface changes |
| Pillar 06 communication/integration docs | Notification or provider integration changes |
| Pillar 07 AI docs | Any change to `backend/ai/*` or `internal/ai/*` |
| Pillar 08 security docs | Middleware, auth, passkey, schema-security, or config-validation changes |
| Pillar 09 data architecture docs | Any migration addition/renumber or repository query-pattern change |
| Pillar 10 application/API docs | Route additions/removals/gate changes; frontend structure changes; dependency version bumps |
| Pillar 11 infrastructure docs | Dockerfile/Makefile/CI/config-env changes affecting operations |
| Pillar 12 registers and audit docs | Any of the above — registers must move in lockstep (this is the cross-cutting ownership rule) |

## Review Cadence

| Review | Trigger | Scope |
|--------|---------|-------|
| Change-coupled review | Every merged change touching an accountable surface | Affected pillar documents + owning registers + changelog entry |
| Structural validation | Every change touching `docs/` | Run `validate_docs.py`; zero empty files required |
| Cross-document consistency review | Quarterly or after any pillar-wide rewrite | Contradiction/coverage/duplication registers refreshed |
| Full audit refresh | Major release milestones | Final-audit reports (completeness, parameter count/coverage, technology coverage, traceability, undocumented/unverified features) re-baselined |

## Escalation and Resolution Rules

1. Source code is authoritative: when a document and code disagree, code wins, the document is corrected, and the contradiction register gains an entry (existing precedent: C-01).
2. Defects must never be silently documented away: platform defects are recorded as defects with their consequences, and their removal requires code change plus register updates in one atomic documentation change.
3. Absence claims (no WebSocket/LinkedIn/email, stub statuses, deleted tests) must be re-verified whenever dependency manifests or route files change, since a new dependency can invalidate an absence statement.
