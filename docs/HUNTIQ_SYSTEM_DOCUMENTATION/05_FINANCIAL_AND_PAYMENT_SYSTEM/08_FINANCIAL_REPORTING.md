# Financial Forecasting and Reporting

**Document ID:** DOC-05-08  
**Pillar:** 05 — Financial and Payment System  
**Status:** PARTIALLY_IMPLEMENTED  
**Reviewed:** 2026-12-19

## FP&A forecast service

The admin finance module provides conservative, base, and high-growth forecast scenarios, capacity assessment, saved assumption overrides, export, tax-rule records, actual-record listings, and audit logs. Forecast output is generated from code baseline scenario configuration with optional database overrides in fpa_records; it is a planning model, not an audited financial statement.

Tax-rule and actual records are stored as application data. Their presence, is_verified or is_audited flags, and source-citation fields do not independently establish legal review, audit completion, or current regulatory accuracy.

## Admin routes

The routes are under /api/admin/finance and include forecast, scenarios, capacity planning, tax rules, actuals, audit logs, assumption update/reset, and forecast export. Separate /api/admin/profit/* routes expose summary and period reports based on transaction/reporting queries.

## Limits

- Database settings and records in the live environment were not queried.
- Forecast assumptions are not observed marketplace outcomes.
- Reported agreements are scoped separately and must not be counted as verified platform settlement.
- No externally audited financial report or tax opinion is established by these endpoints.

## Implementation references

- Service: backend/internal/service/fpa_service.go
- Persistence and records: backend/internal/repository/fpa_repo.go
- Route permissions: backend/cmd/api/routes.go
- Forecast implementation: backend/internal/fpa/
