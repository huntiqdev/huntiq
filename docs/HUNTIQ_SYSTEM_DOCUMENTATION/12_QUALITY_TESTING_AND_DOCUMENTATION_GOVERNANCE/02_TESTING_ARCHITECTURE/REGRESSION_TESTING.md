# Regression Testing

**Source:** sprint defect/fix history recorded in the conversation-level change log; route and i18n fixes committed on the working branch

## Regression History Being Protected

The recent development history produced a set of fixed defects whose recurrence a regression suite should prevent:

| Defect Class | Fixed Instance | Regression Guard Worth Having |
|--------------|----------------|-------------------------------|
| API base path mismatch (frontend `/api/backend` → `/api`) | Home page API 404s | Assert every frontend fetch path resolves through the rewrite proxy |
| AI/response key drift | GPS flow reading `resolved_levels` instead of `matched_location` | Assert location search response schema fields consumed by UI |
| Infinite render loops in data-fetch effects | HomeDiscovery loop | Render-count guard on the discovery/banner components |
| i18n key placement and short-label size | `nav` vs `ui` section; 2-char slot labels (`am='ቋንቋ'`, `en='LN'` bugs) | Validate all four locale JSON files share identical key sets and that short labels fit their UI slots |
| Hard-coded taxonomy data in code | emoji guessing function replaced by DB icons; category ID literals replaced by constants module | Lint/grep rule banning raw category IDs and emoji fallbacks outside the constants/DB sources |
| Migration numbering/order drift | 79→65 consolidation | Assert `schema_migrations` head equals the release's migration manifest |
| Dead/misleading routes | `/admin/security-login` resolving notFound | Route inventory snapshot asserting expected portals exist and dead aliases intentionally resolve 404 |
| Role guard asymmetry | Backend-allows/frontend-blocks mismatches (hr_director, finance_director, vip_account_director); five admin pages lacking page guards | Contract test enumerating console routes × roles asserting consistent allow/deny between backend gate and frontend guard |

## Current Regression Mechanism

Today, regression protection is limited to compile/type gates plus the disciplined manual smoke passes performed during fixes. There is no automated check that runs on every commit against any of the classes above.

## Recommended Minimal Regression Suite

Prioritize the table's first three columns into scripted checks (schema-shape assertions for the API surfaces the UI consumes; locale JSON parity across en/am/ti/or; migration-manifest vs recorded-versions equality). These are cheap, deterministic, and directly encode the historically observed failure modes.
