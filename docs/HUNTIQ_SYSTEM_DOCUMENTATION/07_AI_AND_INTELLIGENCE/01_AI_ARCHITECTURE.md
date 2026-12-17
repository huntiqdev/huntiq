# AI Architecture

**Source:** `backend/internal/ai/service.go`, `backend/internal/ai/python_process.go`, `backend/internal/ai/types.go`

## Architectural Pattern: Dual-Process Orchestration

The AI system uses a dual-process architecture. The Go backend starts and supervises a long-running Python subprocess on first use. The Python process runs a local HTTP server on a randomly assigned port (port `0` = OS-assigned). The Go layer communicates with it over loopback HTTP using a session-scoped random auth token.

```mermaid
sequenceDiagram
    participant B as Browser
    participant H as AIHandler (Go/Fiber)
    participant S as AIService.ProcessQuestion
    participant P as Python engine /classify → /chat
    participant DB as PostgreSQL (tools)
    participant G as Gemini API
    B->>H: POST /api/ai/chat (message, language, history)
    H->>S: ProcessQuestion()
    S->>P: classify (local, zero Gemini calls)
    alt out-of-domain / privacy / social fast path
        S-->>B: instant reply · tokens_used=0
    else allowed marketplace path
        S->>DB: product search (≤6 cards) + trend summary
        S->>P: chat with listings + trend context
        P->>G: generate reply (model per GEMINI_MODEL)
        G-->>P: reply + token metadata
        P-->>S: ChatResponse
        S-->>B: reply + listings + scoped browse URL + latency_ms
    end
```

```
Browser / Frontend
       │
       ▼
POST /api/ai/chat   ──► AIHandler (Go/Fiber)
                             │
                             ▼
                       AIService.ProcessQuestion()
                        ├── PythonSupervisor.Classify()   ── POST /classify → Python HTTP
                        ├── ProductSearchTool.SearchListings()  (direct DB via pgx)
                        ├── TrendTool.GetTrendSummary()         (direct DB via pgx)
                        └── PythonSupervisor.Chat()       ── POST /chat    → Python HTTP
                                                                    │
                                                                    ▼
                                                             Google Gemini API
                                                           (gemini-1.5-flash via HTTPS)
```

## Go Layer: `AIService`

**File:** `backend/internal/ai/service.go`

The `AIService` struct holds three dependencies:
- `supervisor *PythonSupervisor` — manages the Python subprocess lifecycle
- `productTool *ProductSearchTool` — queries the product database
- `trendTool *TrendTool` — fetches aggregate marketplace trend signals

### Request Processing Pipeline (`ProcessQuestion`)

The pipeline executes 7 sequential steps:

1. **Classify** — calls `/classify` on the Python engine. Returns `ClassifyResponse` with `IsAllowed`, intent, path, search parameters, and an optional `InstantReply`.
2. **Domain rejection** — if `classifyRes.IsAllowed == false`, returns the `InstantReply` immediately. Zero Gemini calls, zero DB queries.
3. **Privacy protection** — if intent is `USER_PRIVACY_PROTECTION`, returns the privacy advisory from `InstantReply`. Zero Gemini calls.
4. **Product search** — if `classifyRes.Path == "PATH_SEARCH"` or any filter is populated, calls `ProductSearchTool.SearchListings()` with up to 6 results.
5. **Trend summary** — always calls `TrendTool.GetTrendSummary()` to inject current marketplace signals.
6. **Gemini chat** — sends the augmented request to `/chat`. If the Python engine fails and an `InstantReply` exists, returns it with `FallbackUsed: true`.
7. **Browse URL assembly** — builds a scoped `/products?...` browse URL from the extracted search parameters.

## Python Layer: `PythonSupervisor`

**File:** `backend/internal/ai/python_process.go`

### Startup Sequence

1. Generates a 48-hex-character random `authToken` via `crypto/rand`.
2. Finds `python3` or `python` in `$PATH`.
3. Locates `backend/ai/script.py` by walking up to 6 directory levels from `os.Getwd()`.
4. Launches `python3 script.py --port 0 --auth-token <token> --policy policy.json [--gemini-model <model>]`.
5. Reads stdout line-by-line until it sees `HUNTIQ_AI_PORT=<n>`.
6. Builds `baseURL = http://127.0.0.1:<n>`.
7. Runs an initial health check at `/health` with a 3-second timeout.
8. Total startup timeout: **10 seconds**.

### HTTP Client Configuration

- Timeout: **25 seconds** per request.
- All requests include `X-Internal-Token: <authToken>` header.
- All requests use `Content-Type: application/json`.

### Endpoints Consumed

| Go method | Python endpoint | Purpose |
|-----------|----------------|---------|
| `Classify()` | `POST /classify` | Language detection + domain validation + intent routing |
| `Chat()` | `POST /chat` | Gemini response generation with augmented context |
| `Translate()` | `POST /translate` | Multilingual translation (source-free auto-detect) |
| `healthCheck()` | `GET /health` | Liveness probe |
| `Stop()` | `POST /shutdown` | Graceful shutdown (2s timeout, then `SIGKILL`) |

### Shutdown Sequence

1. POST `/shutdown` with 2-second timeout.
2. Wait up to 3 seconds for process exit.
3. If no exit: `cmd.Process.Kill()`.

## Type Contracts

**File:** `backend/internal/ai/types.go`

| Type | Purpose |
|------|---------|
| `ChatRequest` | Inbound user request: `message`, `language`, `history []ChatMessage` |
| `ClassifyRequest` | Classify call: `message`, `language`, `history` |
| `ClassifyResponse` | Classification result: `IsAllowed`, `Intent`, `Path`, `SearchTerm`, `MinPrice`, `MaxPrice`, `ListingType`, `Condition`, `BrowseAll`, `InstantReply`, `SuggestedQueries` |
| `PythonChatRequest` | Chat call with augmented context: adds `Listings`, `TrendSummary`, `ListingType`, `Condition`, `BrowseAll` |
| `ChatResponse` | Full response: `Reply`, `Language`, `Intent`, `Path`, `IsOutOfDomain`, `FallbackUsed`, `TokensUsed`, `LatencyMs`, `SuggestedQueries`, `Listings`, `BrowseURL`, `BrowseLabel` |
| `ListingCard` | Minimal product representation for AI context: `ID`, `Title`, `Price`, `Currency`, `CategoryName`, `LocationName`, `Condition`, `ListingType` |
| `TranslateRequest` | `Text`, `FromLang` |
| `TranslateResponse` | `SourceLanguage`, `Translations map[string]string`, `Fallback bool` |

## Security Model

- Python process binds to `127.0.0.1` only (loopback); never externally accessible.
- Auth token is generated per Go process start; not persisted or logged.
- Python process never connects directly to PostgreSQL; all DB access goes through Go tools.
- Python process never receives raw user credentials; only sanitized chat message text.

## Configuration

| Env Var | Go Config Field | Default | Purpose |
|---------|----------------|---------|---------|
| `GEMINI_API_KEY` | `Config.GeminiAPIKey` | — | Gemini API authentication |
| `GEMINI_MODEL` | `Config.GeminiModel` | `gemini-3.5-flash` | Model selection (note: config.go default; policy.json documents `gemini-1.5-flash`) |

## API Routes

| Method | Path | Auth | Rate Limit |
|--------|------|------|-----------|
| `POST` | `/api/ai/chat` | Optional (OptionalAuth) | 30 req/min/IP |
| `POST` | `/api/ai/translate` | Optional | 30 req/min/IP |
| `GET` | `/api/ai/health` | None | None |

The `/api/ai/chat` and `/api/ai/translate` paths are exempt from CSRF protection (see `routes.go` `ExemptPaths`).
