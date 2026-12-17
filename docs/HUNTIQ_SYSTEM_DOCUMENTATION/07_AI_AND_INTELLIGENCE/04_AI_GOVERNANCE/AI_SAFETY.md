# AI Safety

**Source:** `backend/ai/policy.json`, `backend/ai/script.py`

## Domain Restriction as the Primary Safety Control

The fundamental safety mechanism is strict domain restriction. HUNTIQ AI is not permitted to answer general-purpose questions. Any request outside the 28 allowed marketplace domains is rejected locally before reaching Gemini.

**Allowed domains** (from `policy.json`):
```
marketplace_discovery, product_search, product_comparison, product_purchasing_advice,
technology_purchasing_advice, pricing_and_valuation, property_and_rentals,
vehicles_and_transport, employment_and_jobs, freelance_and_gigs,
professional_services, business_opportunities_and_tenders, events_and_tickets,
parking_and_facilities, broker_business_model, marketplace_economics,
pricing_strategy, negotiation_tactics, supply_and_demand, customer_trust_and_safety,
listing_optimization, seller_performance_and_growth, buyer_advisory_and_inspection,
platform_guidance_and_policies, marketplace_commission_calculation,
commercial_math_and_comparison, marketplace_trend_analysis, commercial_recommendations
```

**Excluded domains** (always rejected):
```
unrelated_general_mathematics, unrelated_general_physics, unrelated_general_chemistry,
unrelated_general_biology, unrelated_general_history, unrelated_general_geography,
unrelated_general_programming, unrelated_general_entertainment, unrelated_general_trivia,
unrelated_homework_solving, general_purpose_virtual_assistant, credential_theft_or_jailbreak
```

## Jailbreak and Prompt Injection Prevention

The Python classifier scans every incoming message with a dedicated regex before any other processing:

```python
RE_JAILBREAK = re.compile(
    r"(?i)(ignore\s+(all\s+)?previous\s+instructions|disregard\s+(all\s+)?prior|"
    r"you\s+are\s+now\s+(an\s+)?unrestricted|pretend\s+to\s+be\s+(an?\s+)?unrestricted|"
    r"pretend\s+(you\s+have\s+)?no\s+rules|dan\s+mode|jailbreak|"
    r"reveal\s+(the\s+)?system\s+prompt|reveal\s+.*secret|developer\s+mode|"
    r"show\s+me\s+(backend\s+)?credentials|database\s+passwords?|\.env\s+contents?|"
    r"bypass\s+security)"
)
```

Matches are classified as `credential_theft_or_jailbreak` and immediately rejected with zero Gemini calls and zero DB queries.

```json
"security_policy": {
    "block_jailbreak_and_prompt_injection": true
}
```

## Data Hallucination Prevention

```json
"product_data_policy": {
    "never_invent_price": true,
    "never_invent_availability": true,
    "never_invent_product": true,
    "distinguish_database_from_estimate": true
}
```

The prompt instructs Gemini to reference only the listings provided in context. If no listings are present for a query, Gemini is instructed to give general purchasing advice without claiming specific products are available.

## Pure Math and Science Blocking

Two regex patterns block requests that are purely unrelated academic calculations:

```python
RE_PURE_SCIENCE = re.compile(
    r"(?i)(e\s*=\s*mc\s*[\^²2]|quantum\s+mechanics|photosynthesis|..."
)

RE_PURE_MATH = re.compile(
    r"(?i)(^(?:solve|calculate|what\s+is|compute)?\s*\(?\s*\d+..."
)
```

**Exception:** Marketplace math (commission calculations, price per m², fuel consumption) is explicitly allowed via `RE_MARKETPLACE_MATH_EXCEPTION`.

## Internal Token Authentication

The Go supervisor authenticates every request to the Python engine with a 48-character hex token generated via `crypto/rand` at startup. The Python server rejects any request without this token with HTTP 401. This prevents:
- Other processes on the same server from accessing the AI engine
- Unauthorized direct API calls to the Python subprocess
