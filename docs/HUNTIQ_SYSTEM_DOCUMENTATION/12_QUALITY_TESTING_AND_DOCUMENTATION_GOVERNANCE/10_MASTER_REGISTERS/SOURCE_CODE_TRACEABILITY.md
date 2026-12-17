# Source Code Traceability

**Source:** repository layout; per-document **Source:** citations throughout this documentation set

## Traceability Model

Every document in this set opens with a citation block — either an explicit **Source:** line enumerating the exact files it derives from (the format used in Pillars 07–12) or the registration header format (`**Document ID:**`/`**Pillar:**`/`**Status:**`/`**Reviewed:**` with in-body evidence sections such as `## Evidence` and code/grep excerpts, used across Pillars 01–06). Both formats satisfy the documentation standards' source-citation rule. This register consolidates the mapping between documentation domains and their authoritative source files so any claim can be walked back to code.

## Domain → Source Anchor Map

| Documentation Domain | Primary Source Anchors |
|----------------------|------------------------|
| Business/product architecture | Pillar 01 sources: route inventory, settings surfaces, tier/ULTRA capability endpoints |
| Identity and access | `internal/service/auth_service.go`, `session_service.go`, admin auth/passkey handlers, `internal/models/` user structs, migrations 004–011/034/036/044 |
| Catalog, taxonomy, location, search | `internal/handler/category_handler.go`, `service/category_hierarchy_service.go`, product/location handlers and services, `pkg/search/text.go`, `loccatdata/search_config.json`, migrations 012–015/020/027/040/054–064 |
| Broker/opportunity system | Order/transaction/organization/ULTRA routes and services; `internal/models/ultra.go`, `service/ultra_service.go` |
| Payments and finance | Payment/Telebirr/wallet/referral/FPA handlers and services; migrations 016/028/046/058/065; config credential fields |
| Communication/integrations | Notification handlers/tables; webhook route paths; NIDP/Telebirr config fields |
| AI intelligence | `internal/ai/{service,tools,types,python_process}.go`, `backend/ai/script.py`, `backend/ai/policy.json` |
| Security and compliance | `internal/config/config.go`, `internal/middleware/`, passkey tables/security migrations (002/003/008/045/051), route-level gates |
| Data architecture | `internal/database/{db,migrate,seed}.go`, migrations 001–065, `loccatdata/` manifest |
| Application/API architecture | `cmd/api/{main,routes}.go`, layer packages (`handler/service/repository/models`), `frontend/src/app/`, `frontend/src/components/`, `frontend/package.json`, `go.mod` |
| Infrastructure/operations | `backend/Dockerfile`, `backend/Makefile`, `.air.toml`, `.github/workflows/webpack.yml`, config env surface |
| Quality/governance | Deleted-suite history; `package.json` script hooks; this documentation tree incl. `validate_docs.py` |

## Traceability Rules

1. A document making a behavioral claim without a source anchor is a documentation defect and belongs in the gap register.
2. When source files move or split, the affected documents' Source lines and this map are updated in the same change.
3. Registers in `10_MASTER_REGISTERS/` are the canonical cross-references: endpoint facts resolve to `routes.go`; parameter facts resolve to config/policy/constant anchors; schema facts resolve to specific migration files.
