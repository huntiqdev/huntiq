# Output Validation

**Pillar:** 07 — AI and Intelligence
**Status:** Current source review; production provider state and quality are unverified.

**Sources:** `backend/ai/script.py`, `backend/internal/ai/types.go`

## Chat responses

For chat, the Python engine returns the Gemini candidate text as `reply` when the provider call succeeds. The reviewed path does not run a schema, factuality, safety, or PII validator over that text before returning it. The policy file's output and fact-separation rules are prompt guidance, not a post-generation validation layer.

Go supplies structured listing cards separately from the generated reply and attaches them to the response. This keeps the cards data-backed but does not validate claims inside the text.

## Translation responses

The translation endpoint asks Gemini for JSON with four language keys and parses the response. If the provider fails, output is empty, or JSON parsing fails, it returns the original input under all four language keys with `fallback: true`. Missing individual keys also default to the input text, while a parseable response is marked `fallback: false`; successful parsing does not establish translation quality.
