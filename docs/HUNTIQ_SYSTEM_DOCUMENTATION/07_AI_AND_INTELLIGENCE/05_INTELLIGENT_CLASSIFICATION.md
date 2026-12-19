# Intelligent Classification

**Pillar:** 07 — AI and Intelligence
**Status:** Current source review; production provider state and quality are unverified.

**Sources:** `backend/ai/script.py`, `backend/ai/policy.json`

## Runtime behavior

Classification runs in Python before chat generation and does not call Gemini. `DomainValidator.evaluate` applies checks in order: language detection, specific jailbreak and private-account patterns, selected out-of-domain patterns, social intent rules, marketplace signal and context heuristics, then search/filter extraction and path selection.

The extracted fields can include language, intent, path, search term, price bounds, listing type, condition, browse-all flag, instant reply, and suggested queries. The behavior is implemented by Python code and finite pattern lists; `policy.json` intent/domain arrays are not a complete runtime routing table.

## Interpretation limits

The classifier is rule based, not a trained model or general semantic classifier. Its language detection and domain checks can misclassify short, ambiguous, misspelled, or unsupported phrasing. “Four language support” describes code paths and prompt directives, not a measured accuracy or quality result.

For allowed requests, Go can use extracted search fields to query approved listings. Social replies may go through Gemini when a key is configured; local deterministic social replies are specifically used when the Gemini key is absent. Other allowed requests use Gemini when available and have local fallback behavior on errors.
