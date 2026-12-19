# State Management

**Pillar:** 10 — Application and API Architecture  
**Status:** IMPLEMENTED with React contexts and local component state; persistence and server authority differ by state type.  
**Sources:** `frontend/src/context/`, `frontend/src/hooks/`, `frontend/src/lib/api/core.ts`, `frontend/src/components/ai/AIAssistant.tsx`

## Shared State

The root layout composes authentication, locale, theme, and settings providers. Auth context exposes the current profile, capabilities, entitlements, and admin permission helpers. Locale context persists the selected locale in local storage and falls back to English values for missing translation keys. Theme state is managed by a separate context.

## Authentication State

Browser authentication uses HttpOnly session cookies. The API session route sets/clears cookies; the auth context stores a non-secret user profile in local storage and uses a sentinel value rather than storing the active cookie token there. The backend remains authoritative and the frontend attempts cookie-based refresh after eligible 401 responses. Some calls can still explicitly provide bearer headers.

## Page and API State

Pages/components also maintain local form, modal, loading, error, listing, and chat state through React hooks. The API modules centralize many requests, but some components use direct `fetch`. There is no Redux/Zustand/React Query dependency declared; the absence of such a library does not mean all state is isolated or that repeated requests are cached.

The AI assistant holds its visible messages in component state and sends a bounded history with requests. No browser persistence of that transcript was found in the component. Backend/provider retention is a separate privacy question and is not established by frontend state behavior.
