# HUNTIQ AI — Architecture and Integration
> Source-verified. 2026-12-10.

---

## Architecture Overview

```
Browser / User
    ↓
POST /api/ai/chat   (rate limit: 30/min per IP)
    ↓
Go AIService.ProcessQuestion()
    │
    ├─ 1. Python subprocess classify()
    │      ├─ Policy validation (ai/policy.json)
    │      ├─ Intent detection (without Gemini)
    │      ├─ Language detection (en/am/or/ti)
    │      └─ Out-of-domain rejection → InstantReply returned
    │
    ├─ 2. Fast deterministic intents (zero Gemini, zero DB)
    │      GREETING, COMPLIMENT, APPRECIATION, ACKNOWLEDGEMENT,
    │      GOODBYE, CAPABILITY_QUESTION, USER_PRIVACY_PROTECTION
    │
    └─ 3. Product search intents
           ├─ ProductSearchTool.SearchListings() ← live DB query
           ├─ TrendTool.GetTrends()              ← aggregate analytics
           └─ Python Gemini API call
                  model: gemini-1.5-flash (live)
                  Returns: reply + listings + browse_url
```

---

## Python AI Engine

**File:** `backend/ai/script.py`  
**Runtime:** Python 3, standard library only (no third-party deps)  
**Server:** `http.server` on loopback port (internal only)  
**Binding:** `bind_loopback_only = true` (security_policy in ai/policy.json)

### Functions
- Load and validate `ai/policy.json` on startup
- `/classify` → Intent + language + domain validation (without Gemini)
- `/chat` → Full Gemini call with context injection
- `/translate` → 4-language product translation
- `/health` → Healthcheck

---

## AI Policy File

**File:** `backend/ai/policy.json`  
**Version:** 2.0

### 15 Policy Sections

| Section | Purpose |
|---------|---------|
| `policy_version` | "2.0" |
| `domain_identity` | name, creator, purpose, scope |
| `supported_languages` | en, am, ti, or |
| `allowed_domains` | 28 permitted topic areas |
| `allowed_intents` | 23 intent types |
| `excluded_domains` | 12 rejected topic categories |
| `classification_policy` | Contextual intent analysis rules |
| `conversation_policy` | Natural conversation rules, max 4 history turns |
| `response_modes` | Verified DB info, advisory, zero-result fallback |
| `product_data_policy` | Never invent price/availability/product |
| `category_policy` | Use only canonical HUNTIQ categories |
| `trend_policy` | Use authorized marketplace signals only, anonymized |
| `recommendation_policy` | Consider purpose + budget + explain tradeoffs |
| `response_policy` | Preserve language, distinguish facts from estimates |
| `security_policy` | No SQL, sanitize errors, block jailbreak |

### Allowed Domains (28)
marketplace_discovery, product_search, product_comparison, product_purchasing_advice, technology_purchasing_advice, pricing_and_valuation, property_and_rentals, vehicles_and_transport, employment_and_jobs, freelance_and_gigs, professional_services, business_opportunities_and_tenders, events_and_tickets, parking_and_facilities, broker_business_model, marketplace_economics, pricing_strategy, negotiation_tactics, supply_and_demand, customer_trust_and_safety, listing_optimization, seller_performance_and_growth, buyer_advisory_and_inspection, platform_guidance_and_policies, marketplace_commission_calculation, commercial_math_and_comparison, marketplace_trend_analysis, commercial_recommendations

### Excluded Domains (12)
unrelated mathematics, physics, chemistry, biology, history, geography, programming, entertainment, trivia, homework solving, general virtual assistant, credential theft/jailbreak

---

## AI Configuration

| Parameter | Source | Value |
|-----------|--------|-------|
| `AI_ENABLED` | `platform_settings.ai_enabled` | `true` |
| `AI_MODEL` | `platform_settings.ai_model` | `gemini-1.5-flash` |
| `AI_RATE_LIMIT` | `platform_settings.ai_rate_limit_per_min` | 30/min |
| `AI_TIMEOUT` | `platform_settings.ai_timeout_seconds` | 15s |
| `AI_MAINTENANCE_MODE` | `platform_settings.ai_maintenance_mode` | `false` |
| `GEMINI_API_KEY` | env var | Required for live |
| `GEMINI_MODEL` | env var | `gemini-3.5-flash` (overridden by DB setting) |

---

## AI Chat Request/Response

### Request
```json
{
  "message": "string",
  "language": "en|am|or|ti",
  "history": [{"role": "user|model", "parts": [{"text": "..."}]}]
}
```
Max history turns: 4 (conversation_policy)

### Response
```json
{
  "reply": "string",
  "language": "en|am|or|ti",
  "intent": "MARKETPLACE_SEARCH|...",
  "path": "search path",
  "is_out_of_domain": false,
  "fallback_used": false,
  "tokens_used": 0,
  "latency_ms": 0,
  "suggested_queries": [],
  "listings": [{"id", "title", "price", "currency", "category_name", "location_name", ...}],
  "browse_url": "/products?...",
  "browse_label": "Browse All Phones"
}
```

---

## Translation Service

**Endpoint:** `POST /api/ai/translate`  
**Input:** `{ "text": "...", "from_lang": "en" }`  
**Output:** `{ "source_language": "en", "translations": {"am": "...", "or": "...", "ti": "..."}, "fallback": false }`

Used by: Product listing creation form to generate 4-language descriptions.

---

## AI DB Table

**Table:** `ai_conversations`  
Stores: session-bound chat history (bounded context, no permanent PII)  
`retain_permanent_chat_transcripts = false` per conversation_policy

---

## AI Tools

**File:** `internal/ai/tools.go`

| Tool | Purpose |
|------|---------|
| `ProductSearchTool.SearchListings()` | Query `products` table for real listings |
| `TrendTool.GetTrends()` | Get trending categories from search_analytics |

ProductSearchTool calls `ProductRepo.ListApproved()` with multi-token fallback: if multi-word search yields 0 results, splits terms and retries individually.
