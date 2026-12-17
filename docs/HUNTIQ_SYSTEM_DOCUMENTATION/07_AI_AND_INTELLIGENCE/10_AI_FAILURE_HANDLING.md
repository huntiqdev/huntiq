# AI Failure Handling

**Source:** `backend/internal/ai/service.go`, `backend/internal/ai/python_process.go`, `backend/ai/script.py`

## Failure Scenarios and Handling

### 1. Python Process Fails to Start

**Trigger:** `python3` not found in `$PATH`, or `script.py` / `policy.json` not found, or startup timeout exceeded (10 seconds).

**Handling:** `PythonSupervisor.Start()` returns a `fmt.Errorf`. The Go main startup fails, preventing the server from starting. This is a hard failure — the AI subsystem cannot operate without the Python engine.

**User impact:** The entire backend fails to start. All endpoints, not just AI endpoints, become unavailable.

### 2. Python Process Crashes During Operation

**Trigger:** Python process exits unexpectedly after a successful start.

**Handling:** Subsequent calls to `Classify()` or `Chat()` check `baseURL == ""` and return `fmt.Errorf("python ai engine is not running")`. The Go service propagates this to the caller. If `InstantReply` is non-empty from the classification step, the fallback is used. Otherwise, the AI endpoint returns an HTTP 500 error.

**Current limitation:** There is no automatic restart of the Python subprocess. If it crashes, it stays crashed until the Go process is restarted. A watchdog/supervisor restart mechanism is not implemented.

### 3. Gemini API Call Fails

**Trigger:** Network error to Google APIs, Gemini API key invalid, quota exceeded, or Gemini model unavailable.

**Handling in Go** (`service.go`):
```go
chatRes, err := s.supervisor.Chat(ctx, pyChatReq)
if err != nil {
    if classifyRes.InstantReply != "" {
        return &ChatResponse{
            Reply:        classifyRes.InstantReply,
            FallbackUsed: true,
            TokensUsed:   0,
            LatencyMs:    time.Since(t0).Milliseconds(),
            Listings:     cards,
        }, nil
    }
    return nil, fmt.Errorf("chat processing error: %w", err)
}
```

**Handling in Python** (`script.py`): Localized error messages are generated based on the error type:
- `service_unavailable` / `provider_unavailable` → `get_localized_rejection(lang, "service_unavailable")`
- `timeout` → `get_localized_rejection(lang, "timeout")`
- `rate_limited` → `get_localized_rejection(lang, "rate_limited")`

### 4. HTTP Client Timeout

**Trigger:** Python engine takes more than 25 seconds to respond.

**Handling:** `p.httpClient.Do(req)` returns a timeout error. Treated as case 3 above.

**Configured in** `python_process.go`:
```go
httpClient: &http.Client{
    Timeout: 25 * time.Second,
}
```

### 5. Classification-Level Rejections (Intentional)

These are not failures — they are designed fast paths:

| Scenario | Response type | `fallback_used` |
|---------|--------------|----------------|
| Out-of-domain query | `is_out_of_domain: true` | false |
| Privacy scraping attempt | `path: PATH_ADVISORY` | false |
| Greeting/social message | `instant_reply` with correct intent | false |

### 6. Empty User Message

**Handling in Go** (`service.go`):
```go
if strings.TrimSpace(req.Message) == "" {
    return nil, fmt.Errorf("question cannot be empty")
}
```

Returns HTTP 400 to the caller.

## Graceful Shutdown

On Go server shutdown, `PythonSupervisor.Stop()` is called:
1. Sends `POST /shutdown` to the Python server with a 2-second timeout.
2. Waits up to 3 seconds for the process to exit.
3. If still running, sends `SIGKILL`.

This ensures the Python process is not orphaned when the Go server restarts.
