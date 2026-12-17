# Prompt Versioning

**Source:** `backend/ai/policy.json`, `backend/ai/script.py`

## Current Versioning State

As of the current codebase, the AI system does not implement formal prompt versioning with named versions, A/B testing, or rollback capabilities. The prompt logic is embedded in `script.py` and the policy in `policy.json`.

**Policy version:** `policy.json → policy_version: "2.0"`

This version number is logged at startup:
```python
logger.info("Loaded policy from %s (v%s)", policy_path, loaded.get("policy_version", "1.0"))
```

## Policy-Driven Prompt Control

The closest thing to versioned prompt management is the `policy.json` file. It controls prompt behavior without code changes:

| Policy Section | Controls |
|---------------|---------|
| `domain_identity` | System identity text |
| `allowed_domains` | 28 whitelisted marketplace domains |
| `allowed_intents` | 22 recognized intent types |
| `classification_policy` | Whether to call Gemini for classification |
| `conversation_policy` | History turns, session isolation |
| `response_policy` | Language preservation, canned-greeting prevention |
| `product_data_policy` | Facts vs. estimates rules |
| `recommendation_policy` | How to structure recommendations |

Changing `policy.json` changes prompt behavior without deploying new Go code.

## Prompt Evolution History

| Version | Changes |
|---------|---------|
| v1.0 | Initial basic marketplace assistant |
| v2.0 | Added `USER_PRIVACY_PROTECTION` intent; added 4-language support; added `classification_policy.gemini_classifier_call: false`; added trend injection; expanded allowed domains to 28 |

## Recommended Future Improvements

The following improvements are architecturally possible but not yet implemented:

1. **Named prompt variants** — store prompt templates in a database table, select by `prompt_version` config key.
2. **Shadow testing** — run two prompt versions in parallel, compare response quality before promoting.
3. **Hot reload** — reload `policy.json` on `SIGHUP` without restarting the Python process.

None of these are implemented in the current codebase.
