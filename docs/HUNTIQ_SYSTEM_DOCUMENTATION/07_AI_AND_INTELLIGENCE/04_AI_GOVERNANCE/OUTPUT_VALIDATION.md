# Output Validation

**Source:** `backend/internal/ai/service.go`, `backend/internal/ai/python_process.go`

## Current Output Validation

Output validation is currently limited to structural validation (JSON parsing) rather than semantic validation (content correctness).

### JSON Structural Validation

The Go supervisor validates that the Python engine returns valid JSON for every endpoint:

```go
var res ChatResponse
if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
    return nil, fmt.Errorf("invalid json from python ai engine: %w", err)
}
```

If the JSON is malformed, the error propagates to the Go service, which then attempts to use `InstantReply` as a fallback.

### HTTP Status Validation

The Go supervisor validates that the Python engine returns HTTP 200. Any non-200 response is treated as a failure:

```go
if resp.StatusCode != http.StatusOK {
    b, _ := io.ReadAll(resp.Body)
    return nil, fmt.Errorf("python ai engine error (%d): %s", resp.StatusCode, string(b))
}
```

### Empty Reply Handling

The Go service validates that the user message is non-empty before forwarding to the AI pipeline:

```go
trimmed := strings.TrimSpace(req.Message)
if trimmed == "" {
    return nil, fmt.Errorf("question cannot be empty")
}
```

## What is Not Validated

The following semantic validation is not currently implemented:

| Validation | Status |
|-----------|--------|
| Checking that `reply` text does not contain invented prices | ❌ Not implemented |
| Validating that listing IDs in reply exist in the database | ❌ Not implemented |
| Checking reply language matches requested language | ❌ Not implemented |
| Detecting toxic or harmful content in replies | ❌ Not implemented (relies on Gemini's built-in safety filters) |
| Rate of `fallback_used: true` responses | ❌ Not monitored |

## Gemini Built-in Safety

HUNTIQ relies on Google Gemini's built-in safety filters as the primary output safety layer. These filters block harmful, toxic, or policy-violating content before the response reaches the Go layer. The HUNTIQ system does not add an additional content filter layer on top of Gemini's.

## Recommended Future Improvements

For production hardening, consider:

1. **Language validation** — if `classifyRes.Language == "am"` but the reply contains no Ethiopic script and no Latin-Amharic markers, flag it.
2. **Price claim detection** — scan reply text for price claims and verify at least one matching listing was provided in context.
3. **Latency alerting** — if `LatencyMs > 5000`, log a warning to identify slow Gemini responses.
4. **Fallback rate monitoring** — if `fallback_used` rate exceeds 5% of requests, alert on Gemini availability issues.
