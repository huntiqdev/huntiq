# Model Configuration

**Source:** `backend/internal/config/config.go`, `backend/internal/ai/python_process.go`, `backend/ai/policy.json`

## Model Identifier

The model is configured via the `GEMINI_MODEL` environment variable.

| Setting | Value |
|---------|-------|
| Go default (`config.go`) | `gemini-3.5-flash` |
| Policy documentation (`policy.json`) | `gemini-1.5-flash` |
| Runtime source of truth | `GEMINI_MODEL` env var |

The discrepancy between `config.go` and `policy.json` is a documentation drift. The runtime model is whatever `GEMINI_MODEL` is set to in the deployment environment.

## Model Passing to Python

The Go supervisor passes the model to Python in two ways:

1. CLI argument: `--gemini-model <value>`
2. Environment variable: `GEMINI_MODEL=<value>`

The Python script reads both:
```
# CLI args: --gemini-model gemini-1.5-flash
# Env:      GEMINI_MODEL=gemini-1.5-flash
```

## Why Flash Models

The `flash` model family is used because HUNTIQ's AI queries are low-latency conversational queries, not complex reasoning tasks. The marketplace use case — product search, price advice, broker model explanation — does not require the full capability of `pro` or `ultra` model variants.

## Context Window

The conversation history is bounded by `max_history_turns: 4` in `policy.json`. This means the model receives at most 4 prior turns of conversation context, limiting token consumption and preventing context window exhaustion.

## No Streaming

The current implementation uses standard request-response HTTP calls to the Gemini API. Streaming responses (Server-Sent Events or chunked transfer) are not implemented. The full reply is buffered before being returned to the client.

## Token Tracking

The `ChatResponse` struct includes a `TokensUsed int` field. The Python engine populates this from the Gemini API response metadata. The Go service includes it in the final response to the frontend. This field can be used for cost monitoring.
