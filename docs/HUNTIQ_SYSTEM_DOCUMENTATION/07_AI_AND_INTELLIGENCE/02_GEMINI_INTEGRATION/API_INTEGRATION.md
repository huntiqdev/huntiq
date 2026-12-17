# Gemini API Integration

**Source:** `backend/ai/script.py`, `backend/internal/ai/python_process.go`, `backend/internal/config/config.go`

## Integration Pattern

HUNTIQ integrates with Google Gemini via the Python standard library only — no third-party SDKs. All Gemini API calls are made from `backend/ai/script.py` using `urllib.request`, which is part of Python's standard library.

The script.py file header states: *"Uses ONLY Python Standard Library (no third-party dependencies)."*

This means the Gemini integration has no dependency on `google-generativeai`, `langchain`, or any other Python package. The HTTP calls are made directly to the Gemini REST endpoint.

## Authentication

The Gemini API key is passed to the Python subprocess via the environment variable `GEMINI_API_KEY`. The Go supervisor injects it at process start:

```go
// From python_process.go
env := os.Environ()
if p.geminiKey != "" {
    env = append(env, "GEMINI_API_KEY="+p.geminiKey)
}
cmd.Env = env
```

The key is never written to disk, logged, or transmitted to the frontend.

## Model Selection

The model is controlled by the `GEMINI_MODEL` environment variable. It is passed to the Python process both as a CLI argument (`--gemini-model`) and as an environment variable (`GEMINI_MODEL`).

Default value in `config.go`: `gemini-3.5-flash`

```go
GeminiModel: getEnv("GEMINI_MODEL", "gemini-3.5-flash"),
```

The `policy.json` documents `gemini-1.5-flash` as the intended model. The actual model in production depends on the `GEMINI_MODEL` environment variable set at deployment.

## Request Flow (Classify → Chat)

Gemini is called **only for chat completion** (step 6 of the pipeline). The classification step (`/classify`) is handled entirely by Python-native logic (regex, keyword scoring, language markers) without any Gemini API call. This is explicitly configured in `policy.json`:

```json
"classification_policy": {
    "gemini_classifier_call": false
}
```

This means classification has zero external API latency.

## Internal Token Security

The Python HTTP server validates every request against the `X-Internal-Token` header using the random token generated at Go startup. Any request without the correct token is rejected. This prevents any other process on the same machine from accessing the AI engine.

## Fallback on Gemini Failure

If the `/chat` call to the Python engine returns an error, and `classifyRes.InstantReply` is non-empty, the Go service returns the instant reply with `FallbackUsed: true`. This covers:

- Gemini API key missing or invalid
- Gemini API quota exceeded
- Network timeout to Google
- Python subprocess crash

If no instant reply is available and Gemini fails, the Go service returns an error to the caller.
