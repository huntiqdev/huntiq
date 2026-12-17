# AI Monitoring and Evaluation

**Source:** `backend/internal/ai/python_process.go`, `backend/internal/ai/service.go`, `backend/cmd/api/routes.go`

## Health Check Endpoint

```
GET /api/ai/health
```

No authentication required. No rate limiting applied. This endpoint is designed for infrastructure health checks (load balancer probes, uptime monitors).

The Go `AIHandler.Health()` calls `AIService.Health()` which calls `PythonSupervisor.healthCheck()`:

```go
func (p *PythonSupervisor) healthCheck(ctx context.Context) error {
    req, _ := http.NewRequestWithContext(ctx, http.MethodGet, p.baseURL+"/health", nil)
    req.Header.Set("X-Internal-Token", p.authToken)
    resp, err := p.httpClient.Do(req)
    // ...
    if resp.StatusCode != http.StatusOK {
        return fmt.Errorf("health check returned status %d", resp.StatusCode)
    }
    return nil
}
```

The Python server's `/health` handler returns HTTP 200 `{"status": "ok"}` if the process is running and accepting requests.

The health check is also run automatically at Python supervisor startup (after the port is published) with a 3-second timeout.

## Latency Tracking

Every `ChatResponse` includes `latency_ms int64` — the total wall clock time from when the Go service received the request to when it assembled the final response. This includes:
- Python `/classify` call time
- PostgreSQL product search time
- PostgreSQL trend query time
- Python `/chat` call time (which includes Gemini API latency)
- Browse URL construction time

This field is returned to the frontend and can be displayed in the AI chat widget for transparency.

## Logged Events

The Go supervisor logs the following events to stderr/stdout (captured by the Go runtime):

| Event | Log Message |
|-------|------------|
| Python process started | `[HUNTIQ AI] Python AI process successfully initialized on http://127.0.0.1:<port> (PID: <n>)` |
| Health check warning at startup | `[HUNTIQ AI] Initial health check warning: <err>` |
| Graceful shutdown initiated | `[HUNTIQ AI] Stopping Python AI process gracefully...` |
| Clean stop | `[HUNTIQ AI] Python AI process stopped cleanly.` |
| Kill required | `[HUNTIQ AI] Python process did not exit in time; killing process...` |
| Policy loaded | `[HUNTIQ-AI] <timestamp> [INFO] Loaded policy from <path> (v<version>)` |

## Missing Monitoring (Not Yet Implemented)

| Metric | Status |
|--------|--------|
| `fallback_used` rate | ❌ Not aggregated or alerted |
| `is_out_of_domain` rate | ❌ Not aggregated |
| `tokens_used` per request | ❌ Not persisted to DB |
| Average `latency_ms` | ❌ Not tracked in time series |
| Python subprocess restart count | ❌ Not counted |
| Classification intent distribution | ❌ Not logged |

These would be valuable for understanding AI usage patterns, Gemini API cost trends, and identifying abuse patterns.
