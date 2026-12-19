import { fetchAPI, fetchAPIWithMeta, authHeaders, API_URL, ApiError } from './core';

export interface SearchMeta {
  total_matching?: number;
  returned_count?: number;
  page?: number;
  limit?: number;
}

export interface PublicPaymentSettings {
  telebirr_merchant_phone: string;
  gold_upgrade_price: string;
  premium_upgrade_price: string;
  buyer_gold_upgrade_price: string;
  buyer_premium_upgrade_price: string;
  min_referral_withdrawal: string;
  max_referral_withdrawal: string;
  referral_commission_rate: string;
  broker_fee_rate: string;
  normal_startup_fee: string;
  gold_startup_fee: string;
  premium_startup_fee: string;
  normal_weekly_increment: string;
  gold_weekly_increment: string;
  premium_weekly_increment: string;
  company_phone: string;
  company_email: string;
  company_location: string;
  gold_threshold: string;
  premium_threshold: string;
  otp_gateway: string;
}

export interface CategoryChildChip {
  id: number;
  parent_id?: number;
  name: string;
  name_en: string;
  name_am?: string;
  slug: string;
  level: number;
  is_leaf: boolean;
  icon?: string;
  product_count?: number;
}

export interface CategoryIntentCandidate {
  id: number;
  name: string;
  name_en: string;
  name_am?: string;
  slug: string;
  level: number;
  path: string;
  hierarchy: string;
  breadcrumbs: Array<{ id: number; name: string; slug: string; level: number }>;
  score: number;
  match_source: string;
}

export interface IntentQuickFilters {
  modes: string[];
  locations: string[];
  popular_tags: string[];
}

export interface CategoryIntentData {
  has_intent: boolean;
  is_ambiguous: boolean;
  query: string;
  input_role?: string;
  is_brand_only?: boolean;
  detected_brand?: string;
  detected_model?: string;
  detected_condition?: string;
  prefilled_attributes?: Record<string, any>;
  classification_hint?: string;
  clarification_prompt?: string;
  suggested_correction?: string;
  confidence_tier?: string;
  category?: {
    id: number;
    parent_id?: number;
    name_en: string;
    name_am?: string;
    slug: string;
    level: number;
    path: string;
    icon?: string;
    breadcrumbs?: Array<{ id: number; name: string; slug: string; level: number }>;
  };
  breadcrumbs?: Array<{ id: number; name: string; slug: string; level: number }>;
  children: CategoryChildChip[];
  alternatives: CategoryIntentCandidate[];
  quick_filters: IntentQuickFilters;
}

export const publicApi = {
  getProductsWithMeta: (params?: Record<string, any>) => {
    // Clean undefined values and map filter keys to backend format
    const cleanParams: Record<string, string> = {};
    if (params) {
      Object.entries(params).forEach(([k, v]) => {
        if (v !== undefined && v !== null && v !== '') {
          cleanParams[k] = String(v);
        }
      });
    }
    const query = Object.keys(cleanParams).length > 0 ? '?' + new URLSearchParams(cleanParams).toString() : '';
    return fetchAPIWithMeta<any[], SearchMeta>(`/products${query}`).then(r => ({
      products: r.data ?? [],
      meta: r.meta,
    }));
  },
  getProducts: (params?: Record<string, any>) => {
    return publicApi.getProductsWithMeta(params).then(r => r.products);
  },
  getProduct: (id: number) => fetchAPI<any>(`/products/${id}`),
  getProductAttributes: (id: number) => fetchAPI<any[]>(`/products/${id}/attributes`).then(r => r ?? []),
  getRootCategories: (lang = 'en', systemCode = '') => {
    const params = new URLSearchParams({ lang });
    if (systemCode) params.set('system_code', systemCode);
    return fetchAPI<any[]>(`/categories/roots?${params.toString()}`).then(r => r ?? []);
  },
  getCategoryTree: (lang = 'en', depth = 6, systemCode = '') => {
    const params = new URLSearchParams({ lang, depth: String(depth) });
    if (systemCode) params.set('system_code', systemCode);
    return fetchAPI<any[]>(`/categories/tree?${params.toString()}`).then(r => r ?? []);
  },
  searchCategories: (q: string, lang = 'en', limit = 20, signal?: AbortSignal, systemCode = '') => {
    const params = new URLSearchParams({ q, lang, limit: String(limit) });
    if (systemCode) params.set('system_code', systemCode);
    return fetchAPI<any[]>(`/categories/search?${params.toString()}`, signal ? { signal } : undefined).then(r => r ?? []);
  },
  browseCategoryCatalog: (params: { q?: string; letter?: string; lang?: string; page?: number; limit?: number; level?: number; leafOnly?: boolean; systemCode?: string }) => {
    const sp = new URLSearchParams();
    if (params.q) sp.set('q', params.q);
    if (params.letter) sp.set('letter', params.letter);
    if (params.lang) sp.set('lang', params.lang);
    if (params.page) sp.set('page', String(params.page));
    if (params.limit) sp.set('limit', String(params.limit));
    if (params.level !== undefined) sp.set('level', String(params.level));
    if (params.leafOnly) sp.set('leaf_only', 'true');
    if (params.systemCode) sp.set('system_code', params.systemCode);
    return fetchAPI<{ items: any[]; total: number; page: number; limit: number; total_pages: number; letter?: string; lang?: string }>(`/categories/catalog?${sp.toString()}`);
  },
  getCategoryAliases: (id: number) =>
    fetchAPI<any[]>(`/categories/${id}/aliases`).then(r => r ?? []),
  resolveCategoryIntent: (q: string, lang = 'en', signal?: AbortSignal, activity = 'sale', systemCode = '') => {
    const params = new URLSearchParams({ q, lang, activity });
    if (systemCode) params.set('system_code', systemCode);
    return fetchAPI<CategoryIntentData>(`/categories/intent?${params.toString()}`, signal ? { signal } : undefined);
  },
  getCategoryChildren: (id: number, lang = 'en', systemCode = '') => {
    const params = new URLSearchParams({ lang });
    if (systemCode) params.set('system_code', systemCode);
    return fetchAPI<any[]>(`/categories/${id}/children?${params.toString()}`).then(r => r ?? []);
  },
  getCategoryRelated: (id: number, lang = 'en') => fetchAPI<any[]>(`/categories/${id}/related?lang=${encodeURIComponent(lang)}`).then(r => r ?? []),
  getCategoryBySlug: (slug: string, lang = 'en') => fetchAPI<any>(`/categories/slug/${encodeURIComponent(slug)}?lang=${encodeURIComponent(lang)}`),
  getCategoryById: (id: number, lang = 'en') => fetchAPI<any>(`/categories/${id}?lang=${encodeURIComponent(lang)}`),
  checkCategorySlug: (slug: string, excludeId?: number) =>
    fetchAPI<{ available: boolean; slug: string }>(`/categories/check-slug?slug=${encodeURIComponent(slug)}${excludeId ? `&exclude_id=${excludeId}` : ''}`),
  getCategoryBreadcrumbs: (id: number, lang = 'en') => fetchAPI<any[]>(`/categories/${id}/ancestors?lang=${encodeURIComponent(lang)}`).then(r => r ?? []),
  getCategoryAttributes: (id: number) => fetchAPI<any[]>(`/categories/${id}/attributes`).then(r => r ?? []),
  getCategories: (params?: { lang?: string; isActive?: boolean; isLeaf?: boolean; needsReview?: boolean; systemCode?: string; page?: number; limit?: number }) => {
    const sp = new URLSearchParams();
    if (params?.lang) sp.set('lang', params.lang);
    if (params?.isActive !== undefined) sp.set('is_active', String(params.isActive));
    if (params?.isLeaf !== undefined) sp.set('is_leaf', String(params.isLeaf));
    if (params?.needsReview !== undefined) sp.set('needs_review', String(params.needsReview));
    if (params?.systemCode) sp.set('system_code', params.systemCode);
    if (params?.page) sp.set('page', String(params.page));
    if (params?.limit) sp.set('limit', String(params.limit));
    const queryString = sp.toString();
    const query = queryString ? `?${queryString}` : '';
    return fetchAPI<any[]>(`/categories${query}`).then(r => r ?? []);
  },
  getPopularCategories: (days = 7, limit = 8) =>
    fetchAPI<any[]>(`/categories/popular?days=${days}&limit=${limit}`).then(r => r ?? []),
  getRegions: () => fetchAPI<Array<{en:string;am?:string;or?:string;ti?:string}>>('/locations/regions').then(r => r ?? []),
  getZones: (region: string) => fetchAPI<Array<{en:string;am?:string;or?:string;ti?:string}>>(`/locations/zones?region=${encodeURIComponent(region)}`).then(r => r ?? []),
  getSubcities: (region: string, zone?: string) => {
    const q = zone ? `region=${encodeURIComponent(region)}&zone=${encodeURIComponent(zone)}` : `region=${encodeURIComponent(region)}`;
    return fetchAPI<Array<{en:string;am?:string;or?:string;ti?:string}>>(`/locations/subcities?${q}`).then(r => r ?? []);
  },
  getWoredas: (region: string, subcity: string, zone?: string) => {
    const parts: string[] = [`region=${encodeURIComponent(region)}`];
    if (zone) parts.push(`zone=${encodeURIComponent(zone)}`);
    if (subcity) parts.push(`subcity=${encodeURIComponent(subcity)}`);
    return fetchAPI<Array<{en:string;am?:string;or?:string;ti?:string}>>(`/locations/woredas?${parts.join('&')}`).then(r => r ?? []);
  },
  searchLocations: (q: string, signal?: AbortSignal) =>
    fetchAPI<any[]>(`/locations/search?q=${encodeURIComponent(q)}`, signal ? { signal } : undefined).then(r => r ?? []),
  createOrderRequest: (data: any, token?: string) =>
    fetchAPI<any>('/orders', { method: 'POST', body: JSON.stringify(data), headers: token ? authHeaders(token) : undefined }),
  getPublicPaymentSettings: () =>
    fetchAPI<PublicPaymentSettings>('/public/payment-settings'),
  /** 
   * Fetch ALL public platform settings (fees, limits, thresholds, etc.)
   * Used by SettingsProvider for frontend configuration
   */
  getPublicSettings: () =>
    fetchAPI<Record<string, string>>('/public/settings'),
  submitContactMessage: (data: { name: string; email: string; message: string }) =>
    fetchAPI<{ success: boolean; message: string }>('/contact', {
      method: 'POST',
      body: JSON.stringify(data),
    }),
  getBanners: (type: 'buyer' | 'seller') =>
    fetchAPI<any[]>(`/banners?type=${type}`).then(r => r ?? []),
  reverseGeocode: (latitude: number, longitude: number, language = 'en') =>
    fetchAPI<any>('/locations/reverse-geocode', {
      method: 'POST',
      body: JSON.stringify({ latitude, longitude, language }),
    }),
  getLocationTree: (lang = 'en') =>
    fetchAPI<any[]>(`/locations/tree?lang=${encodeURIComponent(lang)}`).then(r => r ?? []),
  getLocationChildren: (parentId?: number, lang = 'en') => {
    const q = parentId !== undefined ? `?parent_id=${parentId}&lang=${encodeURIComponent(lang)}` : `?lang=${encodeURIComponent(lang)}`;
    return fetchAPI<any[]>(`/locations/children${q}`).then(r => r ?? []);
  },
  searchCities: (query = '', lang = 'en', limit = 12, signal?: AbortSignal) => {
    const params = new URLSearchParams({ q: query, lang, limit: String(limit) });
    return fetchAPI<any[]>(`/locations/cities?${params.toString()}`, signal ? { signal } : undefined).then(r => r ?? []);
  },
  searchLocationHierarchy: (query: string, lang = 'en') =>
    fetchAPI<any[]>(`/locations/search-hierarchy?q=${encodeURIComponent(query)}&lang=${encodeURIComponent(lang)}`).then(r => r ?? []),
};

