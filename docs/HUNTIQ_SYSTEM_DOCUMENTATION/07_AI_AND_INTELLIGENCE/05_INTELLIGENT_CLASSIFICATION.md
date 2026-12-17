# Intelligent Classification

**Source:** `backend/ai/script.py`, `backend/ai/policy.json`

## Classification Architecture

Domain classification runs entirely in the Python layer with zero Gemini API calls. This is an explicit policy decision documented in `policy.json`:

```json
"classification_policy": {
    "gemini_classifier_call": false
}
```

This makes classification deterministic, fast (sub-millisecond for most paths), and free of external API latency.

## Classification Pipeline

```
Input message
      │
      ▼
1. Language Detection (detect_language)
      │
      ▼
2. Fast Pattern Matching
   ├── RE_JAILBREAK          → REJECTED (credential_theft_or_jailbreak)
   ├── RE_USER_PRIVACY       → USER_PRIVACY_PROTECTION (instant reply)
   ├── RE_GREETING           → GREETING (instant reply)
   ├── RE_COMPLIMENT         → COMPLIMENT (instant reply)
   ├── RE_APPRECIATION_THANKS → APPRECIATION (instant reply)
   ├── RE_ACKNOWLEDGEMENT    → ACKNOWLEDGEMENT (instant reply)
   ├── RE_CAPABILITY_OR_IDENTITY → CAPABILITY_QUESTION (instant reply)
   └── RE_GOODBYE            → GOODBYE (instant reply)
      │
      ▼
3. Domain Restriction Check
   ├── RE_PURE_SCIENCE → REJECTED (unless marketplace math exception)
   ├── RE_PURE_MATH    → REJECTED (unless marketplace math exception)
   ├── RE_GENERIC_CODING → REJECTED
   └── RE_GENERIC_TRIVIA → REJECTED
      │
      ▼
4. Marketplace Signal Scoring
   └── MARKETPLACE_SIGNALS list (100+ keywords in 4 languages)
         ├── Score ≥ 1 → allowed
         └── Score = 0 → may still be allowed by contextual analysis
      │
      ▼
5. Parameter Extraction
   ├── RE_PRICE_UNDER / RE_PRICE_ABOVE / RE_PRICE_AROUND → MinPrice / MaxPrice
   ├── RE_LISTING_RENT / RE_LISTING_SALE → ListingType
   ├── RE_CONDITION_USED / RE_CONDITION_NEW → Condition
   └── Search term extraction → SearchTerm
      │
      ▼
6. Path Assignment
   ├── PATH_SEARCH    → has search term or price filter or listing type
   ├── PATH_ADVISORY  → marketplace advice without product search
   ├── PATH_REJECTED  → out-of-domain
   └── PATH_INSTANT   → social/fast-path intents
```

## Intent Types

The 22 recognized intents from `policy.json`:

| Intent | Classification | Triggers Gemini |
|--------|---------------|-----------------|
| `MARKETPLACE_SEARCH` | Marketplace | Yes |
| `PRODUCT_AVAILABILITY` | Marketplace | Yes |
| `PRODUCT_COMPARISON` | Marketplace | Yes |
| `BUYER_ADVICE` | Marketplace | Yes |
| `SELLER_ADVICE` | Marketplace | Yes |
| `COMMERCIAL_ADVISORY` | Marketplace | Yes |
| `BROKER_MODEL_EXPLANATION` | Marketplace | Yes |
| `MARKETPLACE_BUSINESS_ADVICE` | Marketplace | Yes |
| `PLATFORM_NAVIGATION` | Marketplace | Yes |
| `COMMISSION_CALCULATION` | Marketplace | Yes |
| `PRODUCT_MATH_ANALYSIS` | Marketplace | Yes |
| `MARKET_TREND_ANALYSIS` | Marketplace | Yes |
| `RECOMMENDATION` | Marketplace | Yes |
| `SEARCH_REFINEMENT` | Marketplace | Yes |
| `CONTEXTUAL_FOLLOWUP` | Marketplace | Yes |
| `CLARIFICATION` | Marketplace | Yes |
| `GREETING` | Social | No (instant reply) |
| `APPRECIATION` | Social | No (instant reply) |
| `COMPLIMENT` | Social | No (instant reply) |
| `ACKNOWLEDGEMENT` | Social | No (instant reply) |
| `GOODBYE` | Social | No (instant reply) |
| `CAPABILITY_QUESTION` | Meta | No (instant reply) |
| `USER_PRIVACY_PROTECTION` | Security | No (instant reply) |

## Price Extraction

The classifier extracts price ranges using multiple pattern variants:

| Pattern | Example | Extracts |
|---------|---------|---------|
| `RE_PRICE_UNDER` | "under 50000 birr" | MaxPrice = 50000 |
| `RE_PRICE_ABOVE` | "above 100000 ETB" | MinPrice = 100000 |
| `RE_PRICE_AROUND` | "around 30k" | Min = 25500, Max = 34500 |
| `RE_STANDALONE_PRICE_K` | "30k laptop" | Approximate range |
| `RE_STANDALONE_PRICE_CURRENCY` | "50000 ETB" | Approximate price |
