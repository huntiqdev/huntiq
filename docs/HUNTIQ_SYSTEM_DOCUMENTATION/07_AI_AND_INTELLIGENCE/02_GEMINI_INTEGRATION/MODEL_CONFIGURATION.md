# Model Configuration

**Pillar:** 07 — AI and Intelligence
**Status:** Current source review; production provider state and quality are unverified.

**Sources:** `backend/internal/config/config.go`, `backend/internal/ai/python_process.go`, `backend/ai/script.py`

## Runtime setting

| Setting | Value |
|---|---|
| Environment variable | `GEMINI_MODEL` |
| Go default | `gemini-3.5-flash` |
| Python default | `gemini-3.5-flash` |
| Fallback candidates | `gemini-3.5-flash`, `gemini-3.5-flash-lite`, `gemini-flash-latest` |
| Attempts per call | At most two unique candidates, starting with the configured model |

Go passes a nonempty configured model to the Python process as a command-line argument and environment variable. `backend/ai/policy.json` does not establish the runtime model. Deployment configuration and current provider support are unverified.

## Request behavior

The Python client sends non-streaming `generateContent` requests with temperature `0.2` and `maxOutputTokens: 1024`. It reads `totalTokenCount` when provider metadata includes it. The client timeout is 8 seconds for each attempt.

No model availability, price, or relative quality claim is made here; those depend on provider state and deployment settings.
