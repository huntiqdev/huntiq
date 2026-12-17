# Prompt Architecture

**Source:** `backend/ai/script.py`, `backend/ai/policy.json`

## Prompt Construction Responsibility

Prompt construction is handled entirely in the Python layer (`script.py`). The Go layer does not build prompts; it assembles the structured data (`PythonChatRequest`) that the Python layer uses to construct them.

## Context Layers

The Python chat engine constructs a Gemini prompt from several layers:

### 1. System Identity Context

Injected once per conversation (not per turn). Defines the AI's role, name, creator, scope, and language policy:

```
You are HUNTIQ AI, created by HUNTIQ. You are a marketplace intelligence assistant
specialized in the HUNTIQ broker marketplace located in Ethiopia (huntiq.com, Addis Ababa).
Your scope: marketplace listings, products, properties, vehicles, jobs, professional services,
pricing advice, broker commission calculations, and commercial guidance.
```

Sourced from `policy.json → domain_identity`.

### 2. Listing Context Injection

When the Go layer provides `listings` (up to 6 `ListingCard` objects), the Python prompt includes them as structured text:

```
Database listings matching your query:
1. Lenovo ThinkPad X1 — 48,000 ETB — Used — Electronics — Bole, Addis Ababa
2. Dell Latitude 5420 — 44,500 ETB — Used — Electronics — Piassa, Addis Ababa
...
(Data sourced from HUNTIQ live database — treat as verified)
```

The policy mandates distinguishing database facts from estimates:
```json
"response_modes": {
    "verified_database_information": true,
    "separate_facts_from_estimates": true
}
```

### 3. Trend Context Injection

The trend summary is injected as marketplace intelligence context:

```
Current marketplace signals: Top categories: Electronics, Vehicles, Real Estate.
Popular searches this week: laptop, iPhone, Toyota Vitz, 1 bedroom apartment.
```

Sourced from `TrendTool.GetTrendSummary()` via live DB aggregation.

### 4. User Message

The user's message is provided verbatim (after `strings.TrimSpace` in Go).

### 5. Conversation History

Up to 4 prior turns are included in the standard Gemini `history` format:
```json
[
  {"role": "user", "parts": [{"text": "..."}]},
  {"role": "model", "parts": [{"text": "..."}]}
]
```

## Policy-Governed Constraints

The prompt construction respects these `policy.json` rules:

| Policy Rule | Effect on Prompt |
|-------------|-----------------|
| `never_invent_price: true` | Prompt instructs model not to state prices without database backing |
| `never_invent_availability: true` | Listings shown only when real database results exist |
| `never_invent_product: true` | No fabricated product descriptions |
| `distinguish_database_from_estimate: true` | Listing prices labeled as "from database", estimates as "approximate" |
| `never_invent_platform_policies: true` | Model told to redirect policy questions to official sources |
| `canned_greeting_prevention: true` | Model instructed to avoid repetitive opener phrases |
| `avoid_empty_listing_sections: true` | Listing sections only shown when listings exist |

## Language Preservation

```json
"response_policy": {
    "preserve_user_language": true
}
```

The detected language (`classifyRes.Language`) is included in the `PythonChatRequest`. The prompt instructs Gemini to respond in that language. The Python engine also generates localized `BrowseLabel` text in the same language.
