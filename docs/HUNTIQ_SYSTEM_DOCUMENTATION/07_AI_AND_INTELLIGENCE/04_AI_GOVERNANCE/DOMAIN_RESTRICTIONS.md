# Domain Restrictions

**Source:** `backend/ai/policy.json`, `backend/ai/script.py`

## Restriction Architecture

Domain restriction operates at three levels:

1. **Fast pattern matching** — Python regex patterns detect jailbreaks, pure math, pure science, generic coding, and trivia before any classification logic runs.
2. **Marketplace signal scoring** — The classifier checks whether the message contains marketplace-related vocabulary from `MARKETPLACE_SIGNALS` (a list of 100+ commercial keywords in English, Amharic, Tigrinya, and Afaan Oromo).
3. **Policy-governed classification** — The full classifier validates intent against the `allowed_intents` list from `policy.json`.

## Regex-Based Fast Rejections

| Regex | Blocks |
|-------|-------|
| `RE_JAILBREAK` | Prompt injections, credential theft, DAN mode |
| `RE_PURE_SCIENCE` | E=mc², quantum mechanics, photosynthesis, etc. |
| `RE_PURE_MATH` | Standalone arithmetic (e.g. `25 * 37`, `sqrt(144)`) |
| `RE_GENERIC_CODING` | Hello world tutorials, LeetCode, algorithm implementations |
| `RE_GENERIC_TRIVIA` | World cup scores, capital cities, celebrity gossip |

## Marketplace Math Exception

A critical exception allows commercial math that overlaps with the excluded "general mathematics" domain:

```python
RE_MARKETPLACE_MATH_EXCEPTION = re.compile(
    r"(?i)(discount|percentage|%|commission|broker\s+fee|profit|margin|depreciation|"
    r"fuel\s+consumption|engine\s+capacity|cc\b|kilowatt|watt|power\s+consumption|"
    r"electricity\s+consumption|price\s+per\s+square|square\s+meter|m2|sqm|cost\s+per)"
)
```

If a message contains both a "pure math" pattern AND a marketplace math exception keyword, it is allowed. Example: "What is the 15% commission on a 500,000 ETB property?" is allowed because it contains `commission`.

## Contextual Intent vs. Keyword Whitelist

The policy explicitly prohibits pure keyword matching:

```json
"classification_policy": {
    "fixed_keyword_whitelist_only": false,
    "contextual_intent_analysis": true
}
```

This means the classifier analyzes the intent of the full message, not just individual words. "What is mitochondria?" is rejected even if it appears in a conversation that also mentioned HUNTIQ products.

## Ambiguous Requests

```json
"classification_policy": {
    "clarify_ambiguous_requests_locally": true
}
```

When a message is ambiguous — could be marketplace-related or not — the classifier returns a clarification response rather than rejecting outright. The Go service returns this as an allowed response with intent `CLARIFICATION`.

## Adjacent Domain Allowance

```json
"classification_policy": {
    "allow_relevant_adjacent_advice": true
}
```

The classifier allows advice that is adjacent to marketplace commerce even if not strictly within a listed category. Example: asking about how to negotiate a price, understanding depreciation of used cars, or explaining what a broker's fiduciary duty is — all allowed even though "fiduciary law" is not explicitly listed.
