# Domain Restrictions

**Pillar:** 07 — AI and Intelligence
**Status:** Current source review; production provider state and quality are unverified.

**Sources:** `backend/ai/script.py`, `backend/ai/policy.json`

`DomainValidator.evaluate` uses local code to route requests before chat generation. It includes specific rejection patterns for pure arithmetic expressions, selected academic science, generic coding examples, and selected trivia. A marketplace-math pattern can exempt questions mentioning commercial concepts such as commission, discount, fuel consumption, or price per area.

Other requests are assessed using language markers, marketplace signal terms, intent patterns, and context-follow-up heuristics. These are finite rules, not a semantic guarantee that all unrelated requests are rejected or all relevant marketplace questions are accepted. The arrays `allowed_domains`, `allowed_intents`, and `excluded_domains` in `policy.json` are descriptive in this reviewed runtime: the classifier does not iterate them as a complete allow/deny policy.

A rejected request receives a local response before product and trend database lookup. Do not describe the system as a strict, exhaustive domain firewall.
