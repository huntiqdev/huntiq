# Prompt Versioning

**Pillar:** 07 — AI and Intelligence
**Status:** Current source review; production provider state and quality are unverified.

**Sources:** `backend/ai/policy.json`, `backend/ai/script.py`

## Current state

The prompt text is embedded in `build_system_instruction` in `script.py`. The policy file has `policy_version: "2.0"`, and the loader logs that value when it loads a policy file. This is a policy metadata version, not a prompt registry or evidence of versioned deployments.

No named prompt variants, database backed prompt store, A/B assignment, shadow comparison, rollback workflow, or hot reload were found in the reviewed AI code. Updating the Python prompt requires updating the source artifact used by the deployed service. The source alone does not establish which revision is deployed.

## Policy caveat

`policy.json` is loaded, but most declared behavior flags are not read as runtime controls. The Python classifier and prompt builder contain their own logic. Review the code paths when assessing whether a policy statement is enforced.
