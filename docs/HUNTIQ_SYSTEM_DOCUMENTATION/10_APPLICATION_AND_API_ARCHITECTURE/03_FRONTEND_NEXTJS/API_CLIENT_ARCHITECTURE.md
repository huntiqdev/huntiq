# API Client Architecture

**Source:** `frontend/src/`

## API Client Design

HUNTIQ's frontend uses native `fetch()` without a dedicated API client library. There is no Axios, ky, or generated OpenAPI client.

## Base URL Configuration

**Previous bug (documented):** The core API client (`src/core.ts` or similar) was returning `/api/backend` as the base URL. Next.js rewrites were configured for `/api/backend/something`, causing 404 errors. Fixed by changing the base URL to `/api`.

The correct base URL is `/api` — Next.js rewrites proxy `/api/*` to the Go backend.

## API Call Pattern

All API calls follow this pattern:

```typescript
const response = await fetch('/api/products', {
    method: 'GET',
    headers: {
        'Content-Type': 'application/json',
        'Authorization': `Bearer ${token}`,
        'X-CSRF-Token': csrfToken,
    },
})

if (!response.ok) {
    const error = await response.json()
    throw new Error(error.error || 'Request failed')
}

const data = await response.json()
```

## CSRF Token Management

Mutating requests (POST, PUT, DELETE) require the `X-CSRF-Token` header matching the `huntiq_csrf` cookie. The frontend reads the CSRF token from the cookie and includes it in all state-changing requests.

## Authentication

JWT access tokens are stored client-side (localStorage or cookie). The token is included in the `Authorization: Bearer <token>` header for authenticated API calls.

Token refresh is handled by calling `POST /api/auth/refresh` before the access token expires.

## Error Handling

Failed API responses are handled at the call site:

```typescript
try {
    const data = await apiCall(...)
    // success path
} catch (err) {
    setError(err instanceof Error ? err.message : 'An error occurred')
}
```

There is no global error handler or interceptor.

## Loading State Pattern

Each API-dependent component manages its own loading state:

```typescript
const [loading, setLoading] = useState(true)
const [error, setError] = useState<string | null>(null)
const [data, setData] = useState<T | null>(null)

useEffect(() => {
    setLoading(true)
    fetchData()
        .then(setData)
        .catch(err => setError(err.message))
        .finally(() => setLoading(false))
}, [dependencies])
```

## Next.js API Proxy

Next.js rewrites in `next.config.js` proxy `/api/*` requests to the Go backend:

```js
rewrites: async () => [{
    source: '/api/:path*',
    destination: 'http://localhost:8080/api/:path*',
}]
```

This allows the frontend to call `/api/products` without hardcoding the backend URL, enabling seamless deployment where the backend URL changes between environments.
