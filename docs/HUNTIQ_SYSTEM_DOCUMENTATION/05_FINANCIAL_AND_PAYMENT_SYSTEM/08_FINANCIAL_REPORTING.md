# DOC-05-08 | Financial Reporting
**Pillar:** 05 | **Status:** IMPLEMENTED | **Reviewed:** 2026-12-10  
**Source:** `backend/internal/service/fpa_service.go`, `backend/internal/fpa/`

## FP&A Module
Scenarios: conservative, base, high_growth.
Sections: growth, workload, infra, staffing, revenue, tax, cash_flow.
Admin can override assumptions via DB without deployment.

## Admin Endpoints
`GET /admin/finance/forecast|scenarios|tax-rules|actuals|audit-logs|capacity-20m|export`
`GET /admin/profit/summary|by-tier|monthly|weekly|annual`

## DB Views
`seller_profit_summary`, `admin_profit_summary`, `profit_by_seller_tier`, `monthly_profit_trend`, `weekly_profit_trend`, `annual_profit_trend`

## Tax Rules
`financial_tax_rules` table stores ERCA VAT and income tax rules with source citations and effective dates.
Permission required: `profit` or `finance`.
