# Prompt Architecture

**Pillar:** 07 — AI and Intelligence
**Status:** Current source review; production provider state and quality are unverified.

**Sources:** `backend/ai/script.py`, `backend/ai/policy.json`

## Runtime prompt

The Python function `build_system_instruction` constructs a hard-coded system instruction for each request. It includes HUNTIQ identity and marketplace guidance, rules to describe supplied listings factually, instructions to distinguish estimates from database values, trend context when present, and a language-specific directive. The function also includes broad commercial advice guidance; these instructions do not verify the factual accuracy or quality of generated answers.

For chat, Python appends up to six Go supplied listing cards or a no-results advisory block to the user's message. It sends the last four history entries to Gemini, if a provider call is made. Requests are non-streaming.

## Policy file versus enforcement

`policy.json` is loaded by `PolicyEngine`, but its domain and intent lists and most boolean policy declarations are not interpreted as a general policy engine in the reviewed script. Runtime classification is implemented by Python regexes, helper functions, and `DomainValidator`. Prompt guidance is implemented separately in `build_system_instruction`.

Therefore policy declarations such as `block_jailbreak_and_prompt_injection`, `never_invent_price`, and `exclude_pii` describe intended behavior; they are not proof of complete enforcement. The narrow implemented checks are documented in `04_AI_GOVERNANCE/`.
