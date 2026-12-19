# AI Safety

**Pillar:** 07 — AI and Intelligence
**Status:** Current source review; production provider state and quality are unverified.

**Sources:** `backend/ai/script.py`, `backend/ai/policy.json`, `backend/internal/ai/service.go`

## Implemented request checks

Before Gemini, `DomainValidator` checks the message against a finite set of patterns for jailbreak language, certain account-data requests, selected academic math/science, coding, and trivia. A marketplace-math exception allows selected commercial terms. Other intent and search extraction uses rule based text handling and keyword signals.

The jailbreak expressions cover specific phrases such as requests to ignore prior instructions, reveal prompts or secrets, and bypass security. They are not a general prompt-injection detector. The privacy and out-of-domain expressions are similarly bounded and may miss paraphrases or languages they do not cover.

## Generation guidance and limits

`build_system_instruction` tells Gemini to rely on supplied listings for inventory claims and separate database facts from estimates. Python returns generated text without a separate factuality checker or comprehensive output moderation step in the reviewed path. Prompt wording is guidance, not a guarantee against fabricated or unsafe content.

`policy.json` declares broader restrictions, but most policy fields are not read as enforcement rules. Do not interpret those declarations as proof that every prompt injection, private-data request, or unsupported claim is blocked.

## Process boundary

The Python engine binds to loopback and Go supplies a random internal token. Python receives its data from Go and does not query the database itself. These controls protect the internal process boundary; they do not make generated content factually verified.
