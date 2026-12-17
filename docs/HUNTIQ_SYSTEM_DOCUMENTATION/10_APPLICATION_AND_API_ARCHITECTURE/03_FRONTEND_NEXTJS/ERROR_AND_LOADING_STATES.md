# Error and Loading States

**Source:** `frontend/src/components/errors/`, `frontend/src/app/error.tsx`, `frontend/src/app/global-error.tsx`, `frontend/src/app/not-found.tsx`

## Route-Level Error Handling

| File | Scope | Behavior |
|------|-------|----------|
| `app/error.tsx` | Root segment | Catches render/runtime errors in route segments, shows a recoverable error UI with a retry action |
| `app/global-error.tsx` | Entire `<html>` document | Fatal fallback when the root layout itself fails |
| `app/not-found.tsx` | Unmatched routes | 404 page |
| `app/maintenance/page.tsx` | Backend maintenance | Shown when the Go API returns 503 maintenance mode |

## Component-Level Error States

The `components/errors/` directory provides reusable error presentation components. Data-fetching components follow the three-state pattern:

```tsx
const [data, setData] = useState<T | null>(null)
const [loading, setLoading] = useState(true)
const [error, setError] = useState<string | null>(null)
```

- **Loading** — skeleton/spinner UI from `components/ui/` primitives while `loading` is true
- **Error** — localized error message rendered from the API's `error` string; retry where applicable
- **Empty** — empty-state illustration when the request succeeds but returns no items (e.g., zero search results)

## API Error Consumption

The Go API returns errors as `{ "success": false, "error": "message" }`. The frontend surfaces the `error` string directly after localization-aware formatting. HTTP status codes drive special handling:

| Status | Frontend Behavior |
|--------|-------------------|
| 401 | Redirect to login; clear stale auth state |
| 403 | Permission-denied message |
| 404 | Not-found state or 404 page |
| 429 | Rate-limit message with wait hint |
| 500 | Generic failure message |

## AI Chat Failure States

The AI widget handles the response flags the backend provides:
- `is_out_of_domain: true` — renders the localized out-of-domain advisory reply
- `fallback_used: true` — renders the fallback reply normally (no user action needed)
- Network/500 failure — shows a localized unavailability message matching `get_localized_rejection(lang, "service_unavailable")` in `backend/ai/script.py`

## Previous Fixed Defects

- Home page discovery card previously entered an infinite render loop; fixed during the home-page rebuild (commit `ea38c80`) by correcting the effect dependency that re-triggered state updates on every render.
- Location gate previously threw when GPS failed; replaced with the graceful two-step location→intent flow.
