# State Management

**Source:** `frontend/src/`

## State Management Approach

HUNTIQ does not use a global state management library (no Redux, Zustand, Jotai, or React Context providers beyond React's built-in). State is managed locally within components using React hooks.

## State Categories

### Server State (API Data)

Data fetched from the backend API. Managed with `useState` + `useEffect` + `fetch()`. No data-fetching library (no SWR, React Query, or Apollo).

Pattern:
```tsx
const [products, setProducts] = useState<Product[]>([])
const [loading, setLoading] = useState(true)

useEffect(() => {
    fetch('/api/products?...')
        .then(r => r.json())
        .then(data => {
            setProducts(data.items)
            setLoading(false)
        })
}, [filters])
```

### Authentication State

The current user's auth state (token, role, userID) is managed via:
- **localStorage or cookies** — JWT stored client-side
- **React context or props** — Auth state passed down from root layout
- **Server-side session** — Next.js cookies for SSR auth checking

### Form State

Forms use controlled components (`useState` for each field) or React's uncontrolled inputs where appropriate. The product form (`ProductForm.tsx`) uses local state for all form fields plus multi-step wizard state.

### UI State

Modal open/close, loading spinners, error messages, selected tabs — all local `useState` within the component.

### Language State

The selected language is stored in `localStorage` and read at app initialization. Changes are applied by re-rendering with the new locale.

**Previous bug (fixed):** Language state affected by `SHORT_LOCALE_LABELS` having wrong values ('LN' for English, 'ቋንቋ' for Amharic) in the language selector. Fixed in commit `dc3e51b`.

## AI Chat State

The AI chat widget maintains conversation history in local component state:
```tsx
const [history, setHistory] = useState<ChatMessage[]>([])
```

This is **not persisted** to localStorage or any backend. Closing/refreshing the page loses all chat history. This is by design (`retain_permanent_chat_transcripts: false`).

## No Global State Store

The deliberate absence of a global state store means:
- No prop drilling beyond 2–3 levels (components are small enough)
- Each page fetches its own data independently
- No cross-page state sharing (not needed for this use case)
- Simpler codebase and easier debugging

This tradeoff means repeated API calls for the same data on different pages (e.g., categories fetched on both browse and create-listing pages). For the current scale, this is acceptable.
