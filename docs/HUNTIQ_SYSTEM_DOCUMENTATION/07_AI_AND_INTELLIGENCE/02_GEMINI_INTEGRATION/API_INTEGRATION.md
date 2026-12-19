# Gemini API Integration

**Pillar:** 07 — AI and Intelligence
**Status:** Current source review; production provider state and quality are unverified.

**Sources:** `backend/ai/script.py`, `backend/internal/ai/python_process.go`, `backend/internal/config/config.go`

## Provider client

`GeminiClient` uses Python's standard library `urllib.request` to call Google's `generateContent` REST endpoint over HTTPS. Chat and translation use this client. No third party Python Gemini SDK is used in this path.

`GEMINI_API_KEY` is passed from Go to the Python process environment when nonempty. The Python request places the key in the provider URL query parameter. Error sanitization replaces the configured key in error text before logging, but this is not a general-purpose secret scrubber.

## Model selection and retries

`GEMINI_MODEL` defaults to `gemini-3.5-flash`. The client considers the configured model followed by `gemini-3.5-flash`, `gemini-3.5-flash-lite`, and `gemini-flash-latest`, then attempts no more than the first two unique candidates. Current provider support for those identifiers is not established by this source review.

The Python client timeout is 8 seconds per attempt. The Go supervisor allows up to 25 seconds for a Python request.

## Classification and chat

`/classify` runs local Python rules; it does not call Gemini. For allowed chat requests, Go may fetch listing cards and always builds a trend summary before calling Python `/chat`. If `GEMINI_API_KEY` is absent, certain social intents use local replies. Other allowed chat intents produce a local fallback when the Gemini call fails.

The `/api/ai/chat` and `/api/ai/translate` routes use optional authentication and a limit of 30 requests per minute per IP. Presence of client code and environment variable support does not establish live provider availability or configured credentials.
