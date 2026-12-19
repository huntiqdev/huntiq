# AI Architecture

**Pillar:** 07 — AI and Intelligence
**Status:** Current source review; production provider state and quality are unverified.

**Sources:** `backend/internal/ai/service.go`, `python_process.go`, `types.go`, `backend/ai/script.py`

## Request path

```mermaid
sequenceDiagram
    participant C as Client
    participant G as Go AI handler and service
    participant P as Python HTTP process
    participant DB as Go repository tools
    participant M as Gemini API
    C->>G: POST /api/ai/chat
    G->>P: POST /classify
    P-->>G: Local rule based classification
    alt rejected request or privacy intent
        G-->>C: Local reply
    else allowed request
        opt search or filters present
            G->>DB: Fetch up to 6 approved listing cards
        end
        G->>DB: Build aggregate trend summary
        G->>P: POST /chat with history and context
        opt API key configured and provider responds
            P->>M: generateContent request
            M-->>P: Text and usage metadata
        end
        P-->>G: Generated or fallback response
        G-->>C: Reply, cards, browse URL, diagnostics
    end
```

For allowed requests, the Go layer calls the trend tool even when no product search is needed. Listing lookup runs when the classification indicates search/browse or includes filters. Search errors are ignored by the current service and yield no listing cards. The AI service attaches cards and constructs a query scoped `/products` URL after Python returns.

## Python process boundary

`PythonSupervisor` starts `backend/ai/script.py` on an operating-system-assigned port. It binds to `127.0.0.1`; Go generates a 24-byte random token and sends it in `X-Internal-Token`. The Python process does not query PostgreSQL; Go repository tools provide the data. The supervisor waits up to 10 seconds for startup, uses a 25-second HTTP client timeout, and attempts graceful shutdown before killing the process.

The Python Gemini client has an 8-second timeout per provider attempt. It tries at most two model identifiers per request: the configured model and, if distinct, the first fallback candidate.

The checked-in `backend/Dockerfile` copies only the Go binary into its final Alpine image; it does not install Python or copy the AI script/policy. `main.go` logs a warning if Python startup fails and continues starting the API. Unless a deployment supplies those runtime dependencies and files separately, AI routes will be unavailable in that container.

## Routes

| Method and path | Authentication | Limit |
|---|---|---|
| `POST /api/ai/chat` | Optional auth | 30 requests/minute per IP |
| `POST /api/ai/translate` | Optional auth | Same AI IP limiter |
| `GET /api/ai/health` | No auth | No AI limiter |

The chat and translation routes are CSRF-exempt in the current route setup.

## Configuration and status

`GEMINI_API_KEY` is optional. `GEMINI_MODEL` defaults in Go and Python to `gemini-3.5-flash`. The Python client has a fixed candidate fallback list. No deployment environment or successful provider call was verified here, so configured code should not be read as proof of live Gemini service.

Response fields include `tokens_used`, `latency_ms`, and `fallback_used`. They are returned to the caller; the reviewed AI path does not persist them as an evaluation time series.
