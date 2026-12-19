export class ApiError extends Error {
  code?: string;
  status?: number;

  constructor(message: string, code?: string, status?: number) {
    super(message);
    this.name = 'ApiError';
    this.code = code;
    this.status = status;
  }
}

export function getApiBaseUrl(): string {
  if (typeof window !== 'undefined') {
    // Browser requests use the same-origin /api/* path which next.config.js
    // rewrites to the backend. HttpOnly cookies are forwarded automatically.
    return '/api';
  }

  const backendBase = process.env.BACKEND_URL || process.env.INTERNAL_API_URL || 'http://127.0.0.1:8080';
  return `${backendBase.replace(/\/$/, '')}/api`;
}

export function resolveApiUrl(endpoint: string): string {
  const base = getApiBaseUrl();
  const cleanEndpoint = endpoint.startsWith('/') ? endpoint : `/${endpoint}`;
  // Prevent duplicate /api/api if caller already passed an endpoint starting with /api/
  if (base.endsWith('/api') && cleanEndpoint.startsWith('/api/')) {
    return `${base}${cleanEndpoint.slice(4)}`;
  }
  return `${base}${cleanEndpoint}`;
}

export const API_URL = getApiBaseUrl();

// Guard against multiple concurrent 401 redirects causing a redirect loop.
let lastRedirect = 0;

function clearCachedAuthAndNotifyTabs() {
  try {
    localStorage.removeItem('huntiq_token');
    localStorage.removeItem('huntiq_user');
    localStorage.setItem('huntiq_logged_out', 'true');
    localStorage.setItem('huntiq_auth_event', String(Date.now()));
    sessionStorage.clear();
  } catch {}
  try {
    const channel = new BroadcastChannel('huntiq-auth');
    channel.postMessage({ type: 'session-revoked' });
    channel.close();
  } catch {}
}

// Parse a JWT payload without verifying the signature (client-side only).
function parseJWTPayload(token: string): { exp?: number } | null {
  try {
    const parts = token.split('.');
    if (parts.length !== 3) return null;
    return JSON.parse(atob(parts[1].replace(/-/g, '+').replace(/_/g, '/')));
  } catch { return null; }
}

function isTokenExpired(token: string): boolean {
  const payload = parseJWTPayload(token);
  if (!payload?.exp) return false;
  // 10s grace period after expiry to account for clock skew.
  // Backend isActiveCache TTL is also set to 10s — keep these in sync.
  return payload.exp * 1000 < Date.now() - 10_000;
}

// Extract the double-submit Anti-CSRF token from its same-origin cookie.
export function getCSRFToken(): string | null {
  if (typeof document === 'undefined') return null;
  const match = document.cookie.match(/(?:^|;\s*)huntiq_csrf=([^;]+)/);
  if (match) return decodeURIComponent(match[1]);
  // Generate on-the-fly double submit token if missing
  try {
    if (typeof window !== 'undefined' && window.crypto) {
      const array = new Uint8Array(16);
      window.crypto.getRandomValues(array);
      const token = Array.from(array, byte => byte.toString(16).padStart(2, '0')).join('');
      const secure = window.isSecureContext ? '; Secure' : '';
      document.cookie = `huntiq_csrf=${encodeURIComponent(token)}; path=/; SameSite=Lax${secure}`;
      return token;
    }
  } catch {}
  return null;
}

// Global refresh mutex to prevent duplicate concurrent refresh requests
let isRefreshing = false;
let refreshPromise: Promise<boolean> | null = null;

export async function tryRefreshToken(): Promise<boolean> {
  if (isRefreshing && refreshPromise) {
    return refreshPromise;
  }
  isRefreshing = true;
  refreshPromise = (async () => {
    try {
      const refresh = async (): Promise<boolean> => {
        const csrf = getCSRFToken();
        const headers: Record<string, string> = { 'Content-Type': 'application/json' };
        if (csrf) headers['X-CSRF-Token'] = csrf;
        const res = await fetch(resolveApiUrl('/auth/refresh'), {
          method: 'POST',
          credentials: 'include',
          headers,
        });
        return res.ok;
      };

      const lockManager = (typeof navigator !== 'undefined'
        ? (navigator as Navigator & { locks?: { request: <T>(name: string, callback: () => Promise<T>) => Promise<T> } }).locks
        : undefined);
      if (lockManager) {
        return await lockManager.request('huntiq-auth-refresh', async () => {
          // Another tab may already have rotated the shared HttpOnly cookie.
          const current = await fetch(resolveApiUrl('/auth/me'), {
            credentials: 'include',
            cache: 'no-store',
          }).catch(() => null);
          if (current?.ok) return true;
          return refresh();
        });
      }
      return await refresh();
    } catch {
      return false;
    } finally {
      isRefreshing = false;
      refreshPromise = null;
    }
  })();
  return refreshPromise;
}

// Check if online
function isOnline(): boolean {
  if (typeof window === 'undefined') return true;
  return typeof navigator !== 'undefined' && typeof navigator.onLine === 'boolean' ? navigator.onLine : true;
}

// Sleep utility for retry delays
const sleep = (ms: number) => new Promise(resolve => setTimeout(resolve, ms));

// Retry configuration
const RETRY_CONFIG = {
  maxRetries: 2,
  retryDelay: 1000,
  retryableStatuses: [408, 429, 500, 502, 503, 504],
};

export async function fetchAPIWithMeta<T, M = any>(endpoint: string, options?: RequestInit): Promise<{ data: T; meta?: M }> {
  // Check network before starting
  if (!isOnline()) {
    throw new ApiError('No internet connection', 'NETWORK_OFFLINE', 0);
  }

  const method = (options?.method || 'GET').toUpperCase();
  const headers: Record<string, string> = {
    'Content-Type': 'application/json',
    ...(options?.headers as Record<string, string>),
  };

  // Automatically attach Anti-CSRF token for state-mutating browser requests
  if (typeof window !== 'undefined' && ['POST', 'PUT', 'PATCH', 'DELETE'].includes(method)) {
    if (!headers['X-CSRF-Token']) {
      const csrf = getCSRFToken();
      if (csrf) {
        headers['X-CSRF-Token'] = csrf;
      }
    }
  }

  const authHeader = headers['Authorization'];
  if (authHeader?.startsWith('Bearer ')) {
    const token = authHeader.slice(7);
    if (isTokenExpired(token) && typeof window !== 'undefined' && Date.now() - lastRedirect > 5000) {
      lastRedirect = Date.now();
      try {
        localStorage.removeItem('huntiq_token');
        localStorage.removeItem('huntiq_user');
      } catch {}
      await fetch('/api/auth/session', { method: 'DELETE' }).catch(() => {});
      const path = window.location.pathname;
      if (path.startsWith('/admin')) window.location.replace('/admin/login');
      else if (path.startsWith('/seller')) window.location.replace('/auth?intent=sell');
      else if (path.startsWith('/buyer')) window.location.replace('/auth?as=buyer');
      else window.location.replace('/auth');
      throw new ApiError('Session expired — please log in again', 'AUTH_SESSION_EXPIRED', 401);
    }
  }

  const fetchOptions: RequestInit = {
    credentials: 'include',
    ...options,
    headers,
  };

  let lastError: Error | null = null;
  
  // Retry loop
  const requestUrl = resolveApiUrl(endpoint);
  for (let attempt = 0; attempt <= RETRY_CONFIG.maxRetries; attempt++) {
    try {
      const res = await fetch(requestUrl, fetchOptions);
      
      if (!res.ok) {
        // Handle 401 - unauthorized (attempt session rotation once before redirecting)
        if (res.status === 401) {
          const isAuthRoute = endpoint.includes('/auth/login') ||
                              endpoint.includes('/auth/refresh') ||
                              endpoint.includes('/auth/logout') ||
                              endpoint.includes('/seller/login') ||
                              endpoint.includes('/buyer/login') ||
                              endpoint.includes('/admin/login');

          if (!isAuthRoute && typeof window !== 'undefined' && attempt === 0) {
            const refreshed = await tryRefreshToken();
            if (refreshed) {
              // Rotation succeeded: refresh CSRF header and replay request
              const newCsrf = getCSRFToken();
              if (newCsrf && ['POST', 'PUT', 'PATCH', 'DELETE'].includes(method)) {
                headers['X-CSRF-Token'] = newCsrf;
              }
              const retryRes = await fetch(requestUrl, {
                ...fetchOptions,
                headers,
              });
              if (retryRes.ok) {
                const json = await retryRes.json();
                const result = ('data' in json) ? json.data : json;
                return {
                  data: (result ?? null) as T,
                  meta: json.meta as M | undefined,
                };
              }
            }
          }

          if (typeof window !== 'undefined' && Date.now() - lastRedirect > 5000) {
            lastRedirect = Date.now();
            clearCachedAuthAndNotifyTabs();
            await fetch('/api/auth/session', { method: 'DELETE' }).catch(() => {});
            const path = window.location.pathname;
            if (path.startsWith('/admin')) window.location.replace('/admin/login');
            else if (path.startsWith('/seller')) window.location.replace('/auth?as=seller');
            else if (path.startsWith('/buyer')) window.location.replace('/auth?as=buyer');
            else window.location.replace('/auth');
          }
        }
        
        // Handle 503 - maintenance mode
        if (res.status === 503 && typeof window !== 'undefined' && window.location.pathname !== '/maintenance') {
          window.location.replace('/maintenance');
          throw new ApiError('Maintenance mode', 'MAINTENANCE', 503);
        }
        
        // Parse error response
        let body: any = {};
        const text = await res.text().catch(() => '');
        try {
          body = JSON.parse(text);
        } catch {
          body = { error: text ? `API error: ${res.status} — ${text.slice(0, 100).replace(/\s+/g, ' ')}` : `API error: ${res.status}` };
        }
        
        const error = new ApiError(
          body.error || `API error: ${res.status}`,
          body.code,
          res.status
        );
        
        // Retry on retryable status codes
        if (RETRY_CONFIG.retryableStatuses.includes(res.status) && attempt < RETRY_CONFIG.maxRetries) {
          await sleep(RETRY_CONFIG.retryDelay * (attempt + 1));
          continue;
        }
        
        throw error;
      }
      
      // Success - parse and return
      const json = await res.json();
      const result = ('data' in json) ? json.data : json;
      return {
        data: (result ?? null) as T,
        meta: json.meta as M | undefined,
      };
      
    } catch (error: any) {
      if (error?.name === 'AbortError') {
        throw error;
      }
      lastError = error;
      
      // Network errors - retry if online
      if (error instanceof TypeError && error.message.includes('fetch')) {
        if (!isOnline()) {
          throw new ApiError('Lost internet connection', 'NETWORK_OFFLINE', 0);
        }
        if (attempt < RETRY_CONFIG.maxRetries) {
          await sleep(RETRY_CONFIG.retryDelay * (attempt + 1));
          continue;
        }
        throw new ApiError('Network request failed', 'NETWORK_ERROR', 0);
      }
      
      // ApiError - don't retry unless it's a retryable status
      if (error instanceof ApiError) {
        if (error.status && RETRY_CONFIG.retryableStatuses.includes(error.status) && attempt < RETRY_CONFIG.maxRetries) {
          await sleep(RETRY_CONFIG.retryDelay * (attempt + 1));
          continue;
        }
        throw error;
      }
      
      // Other errors - retry
      if (attempt < RETRY_CONFIG.maxRetries) {
        await sleep(RETRY_CONFIG.retryDelay * (attempt + 1));
        continue;
      }
      
      throw error;
    }
  }
  
  // If we exhausted all retries
  throw lastError || new ApiError('Request failed after retries', 'REQUEST_FAILED', 0);
}

export async function fetchAPI<T>(endpoint: string, options?: RequestInit): Promise<T> {
  const res = await fetchAPIWithMeta<T>(endpoint, options);
  return res.data;
}

export function authHeaders(token?: string): Record<string, string> {
  if (!token || (typeof window !== 'undefined' && token === COOKIE_SESSION_TOKEN)) return {};
  return { Authorization: `Bearer ${token}` };
}

export const COOKIE_SESSION_TOKEN = '__httponly_cookie_session__';
