'use client';
import { createContext, useContext, useState, useEffect, useRef, useCallback, useMemo, ReactNode } from 'react';
import { API_URL, api, COOKIE_SESSION_TOKEN } from '@/lib/api';
import type { AccountEntitlements } from '@/lib/api/membership';

export interface AuthUser {
  id: number;
  name?: string;
  displayName?: string;
  legalName?: string | null;
  identityVerificationStatus?: string;
  phone?: string;
  role: string;
  adminRole: string; // normal | super (admins only)
  buyerTier: string;
  membershipTier: string;
  showMembershipBadge?: boolean;
  tier?: string;
  sellerPreference?: string; // sale | rent | both
  capabilities: string[];
  avatarURL?: string;
  token: string;
}

export interface AuthContextValue {
  user: AuthUser | null;
  loading: boolean;
  entitlements: AccountEntitlements | null;
  refreshEntitlements: () => Promise<void>;
  login: (token: string, profile?: { name?: string; phone?: string; [key: string]: any }) => Promise<void>;
  logout: () => Promise<void>;
  updateUserProfile: (data: Partial<AuthUser>) => void;
  isAdmin: boolean;
  isSuperAdmin: boolean;
  isPlatformOwner: boolean;
  isPlatformAdmin: boolean;
  isSecurityAdmin: boolean;
  isOperationsAdmin: boolean;
  isModerator: boolean;
  isSupportAgent: boolean;
  adminRole: string;
  isSeller: boolean;
  isBuyer: boolean;
  isLandlord: boolean;
  isRenter: boolean;
  capabilities: string[];
  hasCapability: (cap: string) => boolean;
  activateCapability: (capability: string, businessName?: string, preference?: string) => Promise<{ success: boolean; error?: string }>;
  buyerTier: string;
  membershipTier: string;
  displayName: string;
  sellerPreference: string;
  canViewGoldImages: boolean;
  canViewPremiumImages: boolean;
  canAccessUltra: boolean;
  adminPermissions: string[];
  requiresPasskeyEnrollment: boolean;
  hasAdminPermission: (perm: string) => boolean;
  refreshAdminPermissions: () => Promise<void>;
}

const AuthContext = createContext<AuthContextValue>({
  user: null, loading: true, entitlements: null, refreshEntitlements: async () => {},
  login: async () => {}, logout: async () => {}, updateUserProfile: () => {},
  isAdmin: false, isSuperAdmin: false,
  isPlatformOwner: false, isPlatformAdmin: false, isSecurityAdmin: false,
  isOperationsAdmin: false, isModerator: false, isSupportAgent: false,
  adminRole: '',
  isSeller: false, isBuyer: false, isLandlord: false, isRenter: false,
  capabilities: [], hasCapability: () => false, activateCapability: async () => ({ success: false }),
  buyerTier: 'normal', membershipTier: 'normal', displayName: '', sellerPreference: 'sale',
  canViewGoldImages: false, canViewPremiumImages: false, canAccessUltra: false,
  adminPermissions: [], requiresPasskeyEnrollment: false, hasAdminPermission: () => false, refreshAdminPermissions: async () => {},
});

type AuthClaims = {
  user_id: number;
  name?: string;
  display_name?: string;
  phone?: string;
  role: string;
  admin_role?: string;
  buyer_tier?: string;
  membership_tier?: string;
  seller_preference?: string;
  capabilities?: string[];
  avatar_url?: string;
  exp?: number;
};

function parseJWT(token: string): AuthClaims | null {
  try {
    const parts = token.split('.');
    if (parts.length !== 3) return null;
    return JSON.parse(atob(parts[1].replace(/-/g, '+').replace(/_/g, '/')));
  }
  catch { return null; }
}

function userFromToken(token: string, fallbackProfile?: Partial<AuthUser>): AuthUser | null {
  const p = parseJWT(token);
  if (!p) return null;
  if (p.exp && p.exp * 1000 < Date.now() - 10_000) return null;
  return userFromClaims(p, fallbackProfile);
}

function userFromClaims(p: AuthClaims, fallbackProfile?: Partial<AuthUser>): AuthUser | null {
  if (!p.user_id || !p.role) return null;
  // Derive additive capabilities: Seller and Landlord are unified on the same merchant account
  let caps: string[] = Array.isArray(p.capabilities) && p.capabilities.length > 0 ? [...p.capabilities] : [];
  if (caps.length === 0) {
    caps = ['buyer', 'renter'];
    if (p.role === 'seller') {
      caps.push('seller', 'landlord');
    }
  } else {
    if (!caps.includes('renter')) caps.push('renter');
    if (caps.includes('seller') && !caps.includes('landlord')) caps.push('landlord');
    if (caps.includes('landlord') && !caps.includes('seller')) caps.push('seller');
  }

  return {
    id: p.user_id,
    name: (p as any).display_name || p.name || fallbackProfile?.name || '',
    displayName: (p as any).display_name || p.name || fallbackProfile?.displayName || fallbackProfile?.name || '',
    phone: p.phone || fallbackProfile?.phone || '',
    role: p.role,
    adminRole: p.admin_role ?? '',
    buyerTier: (p as any).membership_tier ?? p.buyer_tier ?? 'normal',
    membershipTier: (p as any).membership_tier ?? p.buyer_tier ?? 'normal',
    tier: (p as any).membership_tier ?? p.buyer_tier ?? 'normal',
    sellerPreference: p.seller_preference,
    capabilities: caps,
    avatarURL: (p as any).avatar_url || (fallbackProfile as any)?.avatar_url || fallbackProfile?.avatarURL,
    token: COOKIE_SESSION_TOKEN,
  };
}

const USER_STORAGE_KEY = 'huntiq_user';
const LOGGED_OUT_KEY = 'huntiq_logged_out';

function getSavedUser(): Partial<AuthUser> | null {
  if (typeof window === 'undefined') return null;
  try {
    if (localStorage.getItem(LOGGED_OUT_KEY) === 'true') return null;
    const str = localStorage.getItem(USER_STORAGE_KEY);
    if (!str) return null;
    const cached: Partial<AuthUser> = JSON.parse(str);
    delete cached.token;
    return cached;
  } catch {
    return null;
  }
}

function persistUserProfile(user: AuthUser) {
  if (typeof window === 'undefined') return;
  const profile: Partial<AuthUser> = { ...user };
  delete profile.token;
  try {
    localStorage.removeItem('huntiq_token');
    localStorage.setItem(USER_STORAGE_KEY, JSON.stringify(profile));
  } catch {}
}

export function AuthProvider({ children }: { children: ReactNode }) {
  // Keep access tokens out of browser storage; the browser uses HttpOnly cookies through the BFF.
  const [user, setUser] = useState<AuthUser | null>(null);
  const [loading, setLoading] = useState(true);

  const [adminPermissions, setAdminPermissions] = useState<string[]>([]);
  const [requiresPasskeyEnrollment, setRequiresPasskeyEnrollment] = useState(false);
  const [isSuperAdmin, setIsSuperAdmin] = useState(false);
  const [entitlements, setEntitlements] = useState<AccountEntitlements | null>(null);

  const loadEntitlements = useCallback(async (tok?: string, role?: string) => {
    if (!tok || role === 'admin') {
      setEntitlements(null);
      return;
    }
    try {
      const ent = await api.getMyEntitlements(tok);
      setEntitlements(ent);
    } catch {
      // Keep cached entitlements if temporary network failure
    }
  }, []);

  const refreshEntitlements = useCallback(async () => {
    await loadEntitlements(user?.token, user?.role);
  }, [loadEntitlements, user?.token, user?.role]);

  const fetchPermissions = useCallback(async (u: AuthUser): Promise<void> => {
    if (u.role !== 'admin') {
      setAdminPermissions([]);
      setIsSuperAdmin(false);
      setRequiresPasskeyEnrollment(false);
      return;
    }
    try {
      const res = await api.adminGetMyPermissions(u.token);
      const enrollmentRequired = !!res?.requires_passkey_enrollment;
      setRequiresPasskeyEnrollment(enrollmentRequired);
      setAdminPermissions(enrollmentRequired ? [] : (res?.permissions ?? []));
      setIsSuperAdmin(!!res?.is_super);
    } catch (err: any) {
      if (err?.status === 401 || err?.status === 403) {
        if (typeof window !== 'undefined') {
          try {
            localStorage.removeItem(USER_STORAGE_KEY);
          } catch {}
        }
        await fetch('/api/auth/session', { method: 'DELETE' });
        setUser(null);
        setAdminPermissions([]);
        setIsSuperAdmin(false);
        setRequiresPasskeyEnrollment(false);
      }
      // On network errors, keep cached permissions
    }
  }, []);

  useEffect(() => {
    let isCancelled = false;

    const initAuth = async () => {
      // 1. If explicitly logged out, keep logged out
      const explicitlyLoggedOut = typeof window !== 'undefined' && localStorage.getItem(LOGGED_OUT_KEY) === 'true';
      if (explicitlyLoggedOut) {
        setUser(null);
        setLoading(false);
        return;
      }

      // Discard legacy bearer tokens and keep only a non-secret profile cache.
      try { localStorage.removeItem('huntiq_token'); } catch {}
      const cachedProfile = getSavedUser();
      let activeUser: AuthUser | null = null;
      if (cachedProfile?.id && cachedProfile.role) {
        activeUser = { ...cachedProfile, token: COOKIE_SESSION_TOKEN } as AuthUser;
        if (!isCancelled) setUser(activeUser);
      }

      // Read public claims from the HttpOnly session cookie, then validate the session at the API.
      try {
        const sessionRes = await fetch('/api/auth/session', { credentials: 'same-origin', cache: 'no-store' }).catch(() => null);
        const sessionData = sessionRes && sessionRes.ok ? await sessionRes.json().catch(() => null) : null;
        if (isCancelled) return;

        const claims = sessionData?.profile;
        if (claims) {
          const u = userFromClaims(claims, cachedProfile || undefined);
          if (u) {
            // Enrich with /auth/me to verify the signature/session and get current profile data.
            try {
              const res = await fetch(`${API_URL}/auth/me`, {
                credentials: 'include',
                cache: 'no-store',
              });
              if (res.ok) {
                const payload = await res.json();
                const me = payload?.data ?? payload;
                if (me?.name) u.name = me.name;
                if (me?.phone) u.phone = me.phone;
                if (typeof window !== 'undefined') {
                  try {
                    localStorage.removeItem(LOGGED_OUT_KEY);
                  } catch {}
                }
                if (!isCancelled) {
                  if (me?.display_name) u.displayName = me.display_name;
                  if (me?.legal_name !== undefined) u.legalName = me.legal_name;
                  if (me?.identity_verification_status) u.identityVerificationStatus = me.identity_verification_status;
                  if (me?.membership_tier) {
                    u.membershipTier = me.membership_tier;
                    u.buyerTier = me.membership_tier;
                    u.tier = me.membership_tier;
                  }
                  if (typeof me?.show_membership_badge === 'boolean') u.showMembershipBadge = me.show_membership_badge;
                  persistUserProfile(u);
                  setUser(u);
                  await fetchPermissions(u);
                  await loadEntitlements(u.token, u.role);
                }
                return;
              } else if (res.status === 401 || res.status === 403) {
                // Token revoked on server
                if (typeof window !== 'undefined') {
                  try {
                    localStorage.removeItem(USER_STORAGE_KEY);
                  } catch {}
                }
                await fetch('/api/auth/session', { method: 'DELETE' }).catch(() => {});
                if (!isCancelled) setUser(null);
                return;
              }
            } catch {
              // Network offline: retain activeUser from browser cache
              if (activeUser && !isCancelled) {
                setUser(activeUser);
                return;
              }
            }
          }
        }

        // No usable server session.
        if (!activeUser && !isCancelled) {
          setUser(null);
        } else if (activeUser && !isCancelled) {
          // Keep cached presentation data while the network is unavailable. Protected API calls still require cookies.
          setUser(activeUser);
        }
      } catch {
        if (!activeUser && !isCancelled) {
          setUser(null);
        }
      } finally {
        if (!isCancelled) setLoading(false);
      }
    };

    initAuth();

    return () => {
      isCancelled = true;
    };
  }, [fetchPermissions, loadEntitlements]);

  const userRef = useRef<AuthUser | null>(null);

  useEffect(() => {
    userRef.current = user;
  }, [user]);

  useEffect(() => {
    const clearLocalSession = () => {
      try {
        localStorage.setItem(LOGGED_OUT_KEY, 'true');
        localStorage.removeItem(USER_STORAGE_KEY);
        localStorage.removeItem('huntiq_token');
        sessionStorage.clear();
      } catch {}
      void fetch('/api/auth/session', { method: 'DELETE' }).catch(() => {});
      setUser(null);
      setAdminPermissions([]);
      setIsSuperAdmin(false);
      setEntitlements(null);
    };

    let channel: BroadcastChannel | null = null;
    try {
      channel = new BroadcastChannel('huntiq-auth');
      channel.onmessage = event => {
        if (event.data?.type === 'session-revoked' || event.data?.type === 'logout') clearLocalSession();
      };
    } catch {}
    const onStorage = (event: StorageEvent) => {
      if (event.key === 'huntiq_auth_event') clearLocalSession();
    };
    window.addEventListener('storage', onStorage);
    return () => {
      channel?.close();
      window.removeEventListener('storage', onStorage);
    };
  }, []);

  useEffect(() => {
    if (!user || user.role !== 'admin') return;
    let cancelled = false;
    const poll = () => {
      if (!cancelled && userRef.current) fetchPermissions(userRef.current);
    };
    const interval = setInterval(poll, 30_000);
    const onFocus = () => {
      if (!cancelled && userRef.current) fetchPermissions(userRef.current);
    };
    window.addEventListener('focus', onFocus);
    return () => {
      cancelled = true;
      clearInterval(interval);
      window.removeEventListener('focus', onFocus);
    };
  }, [user, fetchPermissions]);

  const login = async (token: string, profile?: { name?: string; phone?: string; [key: string]: any }) => {
    // Establish an HttpOnly browser session; never persist the bearer token in JavaScript storage.
    if (typeof window !== 'undefined') {
      try {
        localStorage.removeItem(LOGGED_OUT_KEY);
        localStorage.removeItem('huntiq_token');
      } catch {}
    }

    const sessionRes = await fetch('/api/auth/session', {
      method: 'POST',
      credentials: 'same-origin',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ token }),
    });
    if (!sessionRes.ok) throw new Error('Could not establish a secure browser session. Please sign in again.');

    // Keep the access token only in the current React state as a non-secret cookie-session marker.
    const u = userFromToken(token, profile);
    if (u) {
      if (profile?.name) u.name = profile.name;
      if (profile?.phone) u.phone = profile.phone;
      if (profile?.avatar_url || profile?.avatarURL) u.avatarURL = profile.avatar_url || profile.avatarURL;
      persistUserProfile(u);
      setUser(u);
      setLoading(false);
      await fetchPermissions(u);
      await loadEntitlements(u.token, u.role);
    }
  };

  const updateUserProfile = useCallback((data: Partial<AuthUser>) => {
    setUser(prev => {
      if (!prev) return null;
      const updated = { ...prev, ...data };
      persistUserProfile(updated);
      return updated;
    });
  }, []);

  const logout = async () => {
    // 1. Mark explicit logout & purge browser cache
    if (typeof window !== 'undefined') {
      try {
        localStorage.setItem(LOGGED_OUT_KEY, 'true');
        localStorage.removeItem('huntiq_token');
        localStorage.removeItem(USER_STORAGE_KEY);
        sessionStorage.clear();
      } catch {}
      try {
        const channel = new BroadcastChannel('huntiq-auth');
        channel.postMessage({ type: 'logout' });
        channel.close();
        localStorage.setItem('huntiq_auth_event', String(Date.now()));
      } catch {}
    }

    // 2. Invalidate backend session
    try {
      const csrf = typeof document !== 'undefined' ? (document.cookie.match(/(?:^|;\s*)huntiq_csrf=([^;]+)/)?.[1] || '') : '';
      await fetch(`${API_URL}/auth/logout`, {
        method: 'POST',
        credentials: 'include',
        headers: {
          'Content-Type': 'application/json',
          ...(csrf ? { 'X-CSRF-Token': decodeURIComponent(csrf) } : {}),
        },
      }).catch(() => {});
    } catch {}

    // 3. Clear cookie session
    await fetch('/api/auth/session', { method: 'DELETE' }).catch(() => {});

    // 4. Reset React state
    setUser(null);
    setAdminPermissions([]);
    setIsSuperAdmin(false);
    setRequiresPasskeyEnrollment(false);
  };

  const refreshAdminPermissions = async () => {
    if (user) await fetchPermissions(user);
  };

  const membershipTier = entitlements?.membership_tier ?? user?.membershipTier ?? user?.buyerTier ?? 'normal';
  const buyerTier = membershipTier;
  const displayName = entitlements?.display_name || user?.displayName || user?.name || '';
  const sellerPreference = user?.sellerPreference ?? 'sale';
  const capabilities = useMemo(() => entitlements?.capabilities ?? user?.capabilities ?? [], [entitlements?.capabilities, user?.capabilities]);
  const adminRole = user?.adminRole ?? '';

  const canViewGoldImages = entitlements?.features?.can_view_gold_listings ?? (membershipTier === 'gold' || membershipTier === 'premium' || membershipTier === 'ultra');
  const canViewPremiumImages = entitlements?.features?.can_view_premium_listings ?? (membershipTier === 'premium' || membershipTier === 'ultra');
  const canAccessUltra = entitlements?.features?.ultra_workspace_enabled ?? (membershipTier === 'ultra');

  const isPlatformOwner = adminRole === 'platform_owner' || adminRole === 'super';
  const isPlatformAdmin = adminRole === 'platform_admin' || isPlatformOwner;
  const isSecurityAdmin = adminRole === 'security_admin' || adminRole === 'ciso' || adminRole === 'soc_analyst' || adminRole === 'fraud_investigator' || adminRole === 'compliance_auditor' || isPlatformOwner;
  const isOperationsAdmin = adminRole === 'operations_admin' || adminRole === 'kyc_verification_officer' || adminRole === 'product_inspection_officer' || adminRole === 'dispute_refund_officer' || adminRole === 'appeals_officer' || isPlatformOwner;
  const isModerator = adminRole === 'moderator' || adminRole === 'content_moderator' || isPlatformOwner;
  const isSupportAgent = adminRole === 'support_agent' || adminRole === 'customer_support_lead' || isPlatformOwner;

  const hasCapability = useCallback((cap: string): boolean => {
    if (!user) return false;
    if (capabilities.includes(cap)) return true;
    if (cap === 'buyer' || cap === 'renter') return true; // all authenticated marketplace users can buy and rent
    if ((cap === 'seller' || cap === 'landlord') && (user.role === 'seller' || user.role === 'admin')) return true;
    return false;
  }, [user, capabilities]);

  const isSeller = hasCapability('seller');
  const isBuyer = hasCapability('buyer');
  const isLandlord = hasCapability('landlord');
  const isRenter = hasCapability('renter') || isBuyer;

  const activateCapability = async (capability: string, businessName?: string, preference?: string) => {
    if (!user) return { success: false, error: 'Not authenticated' };
    try {
      const data = await api.activateCapability(capability, businessName, preference);
      if (data?.token) {
        await login(data.token);
      }
      return { success: true };
    } catch (err: any) {
      return { success: false, error: err.message || 'Network error' };
    }
  };

  const hasAdminPermission = (perm: string) => {
    return adminPermissions.includes(perm);
  };

  return (
    <AuthContext.Provider value={{
      user, loading, entitlements, refreshEntitlements, login, logout, updateUserProfile,
      isAdmin:  user?.role === 'admin',
      isSuperAdmin: isPlatformOwner || isSuperAdmin,
      isPlatformOwner,
      isPlatformAdmin,
      isSecurityAdmin,
      isOperationsAdmin,
      isModerator,
      isSupportAgent,
      adminRole,
      isSeller,
      isBuyer,
      isLandlord,
      isRenter,
      capabilities,
      hasCapability,
      activateCapability,
      buyerTier,
      membershipTier,
      displayName,
      sellerPreference,
      canViewGoldImages,
      canViewPremiumImages,
      canAccessUltra,
      adminPermissions,
      requiresPasskeyEnrollment,
      hasAdminPermission,
      refreshAdminPermissions,
    }}>
      {children}
    </AuthContext.Provider>
  );
}

export const useAuth = () => useContext(AuthContext);
