# Cost and Usage Management

**Source:** `backend/ai/policy.json`, `backend/internal/ai/service.go`, `backend/cmd/api/routes.go`

## Token Usage Tracking

Every `ChatResponse` returned to the frontend includes `tokens_used int`. The Python engine populates this field from the Gemini API response metadata. This field is forwarded to the frontend verbatim and can be used for dashboard monitoring or cost estimation.

Out-of-domain rejections and social fast-paths (greetings, goodbyes, etc.) return `tokens_used: 0` because they never reach the Gemini API.

## Rate Limiting

The primary cost control mechanism is an IP-level rate limiter on the Go API layer:

```go
// From routes.go
aiLimiter := limiter.New(limiter.Config{
    Max:        30,
    Expiration: 1 * time.Minute,
    KeyGenerator: func(c *fiber.Ctx) string { return c.IP() },
})
api.Post("/api/ai/chat", aiLimiter, ...)
api.Post("/api/ai/translate", aiLimiter, ...)
```

Each IP can send at most **30 AI requests per minute**. Requests beyond this return HTTP 429 with a localized error message.

## Classification-First Cost Avoidance

The classifier runs locally (pure Python, no Gemini API call) and gates every request before it reaches Gemini. This means:

- Greetings, goodbyes, compliments, acknowledgements → `instant_reply` returned with zero Gemini calls
- Out-of-domain requests (math, science, programming, trivia) → rejected with zero Gemini calls
- Privacy-protection requests → returned with zero Gemini calls

The intent categories that bypass Gemini are defined in `service.go`:

```go
func isFastDeterministicIntent(intent string) bool {
    switch intent {
    case "GREETING", "COMPLIMENT", "APPRECIATION", "ACKNOWLEDGEMENT", "GOODBYE", "CAPABILITY_QUESTION", "USER_PRIVACY_PROTECTION":
        return true
    }
    return false
}
```

## Context Window Limitation

`policy.json` sets `max_history_turns: 4`. Conversation history older than 4 turns is not sent to Gemini, capping per-request token cost regardless of session length.

`session_isolated_context: true` and `retain_permanent_chat_transcripts: false` mean no persistent session data is stored. Each new browser session starts fresh.

## No Automatic Retraining

```json
"trend_policy": {
    "automatic_model_retraining": false
}
```

HUNTIQ does not fine-tune or retrain the Gemini model. All marketplace intelligence comes from live database queries (product search, trend aggregation) injected as context at inference time, not from model weights.

## Production Cost Controls (Recommended)

The following controls are supported by the architecture but require deployment configuration:

1. Set `GEMINI_MODEL=gemini-1.5-flash` (confirmed in `policy.json`) for the lowest cost-per-token flash model.
2. Set a Gemini API budget alert in Google Cloud Console.
3. Monitor `tokens_used` in application logs to identify unusually expensive queries.
4. Consider implementing per-user daily token budgets at the Go layer for authenticated sessions.
