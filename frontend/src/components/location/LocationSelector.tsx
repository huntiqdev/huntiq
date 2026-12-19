'use client';

/**
 * LocationSelector
 * ────────────────
 * Smart location picker with three entry paths:
 *
 *  1. GPS auto-detect  — 1-tap, calls /api/locations/reverse-geocode,
 *                        fills region/subcity/woreda from matched_location.
 *  2. Text search      — type any place name (Addis Ababa, Bole, Oromia…),
 *                        uses /api/locations/search-hierarchy which supports
 *                        fuzzy matching and returns id + breadcrumbs at any
 *                        level.  Applying a result fills the right fields
 *                        from breadcrumbs — no forced drill-down required.
 *  3. Manual dropdowns — region → zone → subcity → woreda cascade.
 *
 * All three are non-restrictive: selecting "Oromia" at region level is valid;
 * the caller decides what to do with the partial specificity.
 *
 * Zero hard-coded locale strings — all from t.ui.* i18n keys.
 */

import { useState, useEffect, useCallback } from 'react';
import { api } from '@/lib/api';
import { useLocale } from '@/hooks/useLocale';
import type { I18nLocation } from '@/types';
import { locName, locPath, formatLocationParts } from '@/lib/location';
import { Search, X, MapPin, Navigation, Loader2, CheckCircle2, AlertCircle } from 'lucide-react';

export interface LocationValue {
  region?: string;
  zone?: string;
  subcity?: string;
  woreda?: string;
  kebele?: string;
  specific_area?: string;
  latitude?: number;
  longitude?: number;
  location_hierarchy_id?: number;
}

interface Props {
  onChange: (v: LocationValue) => void;
  searchable?: boolean;
  showPrecise?: boolean;
  showCoords?: boolean;
  enableGpsAutofill?: boolean;
  defaultValue?: LocationValue;
}

const SEL = 'w-full border border-zinc-200 dark:border-zinc-700 rounded-xl px-3 py-2 text-base sm:text-sm min-h-[44px] bg-zinc-50 dark:bg-zinc-800 outline-none focus:ring-2 focus:ring-[#1769E0] focus:border-[#1769E0] transition-all';
const INP = 'w-full border border-zinc-200 dark:border-zinc-700 rounded-xl px-3 py-2 text-base sm:text-sm min-h-[44px] bg-zinc-50 dark:bg-zinc-800 outline-none focus:ring-2 focus:ring-[#1769E0] focus:border-[#1769E0] transition-all';

// ── Helper: extract region/zone/subcity/woreda from search-hierarchy breadcrumbs ──
function levelsFromBreadcrumbs(node: any): {
  region: string; zone: string; subcity: string; woreda: string; city: string;
} {
  const out = { region: '', zone: '', subcity: '', woreda: '', city: '' };
  const breadcrumbs: any[] = node.breadcrumbs ?? [];
  for (const bc of breadcrumbs) {
    switch (bc.location_type) {
      case 'region': out.region = bc.name; break;
      case 'zone':   out.zone   = bc.name; break;
      case 'city':
        // city acts as region in Addis Ababa / Dire Dawa
        if (!out.region) out.region = bc.name;
        out.city = bc.name;
        break;
      case 'subcity': out.subcity = bc.name; break;
      case 'woreda':  out.woreda  = bc.name; break;
    }
  }
  // Also include the node itself if it's a level we track
  switch (node.location_type) {
    case 'region': if (!out.region)  out.region  = node.name_en ?? node.name ?? ''; break;
    case 'zone':   if (!out.zone)    out.zone    = node.name_en ?? node.name ?? ''; break;
    case 'city':
      if (!out.region) out.region = node.name_en ?? node.name ?? '';
      if (!out.city)   out.city   = node.name_en ?? node.name ?? '';
      break;
    case 'subcity': if (!out.subcity) out.subcity = node.name_en ?? node.name ?? ''; break;
    case 'woreda':  if (!out.woreda)  out.woreda  = node.name_en ?? node.name ?? ''; break;
  }
  return out;
}

export function LocationSelector({
  onChange,
  searchable = true,
  showPrecise = true,
  showCoords = true,
  enableGpsAutofill = true,
  defaultValue = {},
}: Props) {
  const { t, locale } = useLocale();
  const ui = t.ui as any;

  // ── State ───────────────────────────────────────────────────────────────────
  const [regions,   setRegions]   = useState<I18nLocation[]>([]);
  const [zones,     setZones]     = useState<I18nLocation[]>([]);
  const [subcities, setSubcities] = useState<I18nLocation[]>([]);
  const [woredas,   setWoredas]   = useState<I18nLocation[]>([]);

  const [region,       setRegion]       = useState(defaultValue.region       ?? '');
  const [zone,         setZone]         = useState(defaultValue.zone         ?? '');
  const [subcity,      setSubcity]      = useState(defaultValue.subcity      ?? '');
  const [woreda,       setWoreda]       = useState(defaultValue.woreda       ?? '');
  const [kebele,       setKebele]       = useState(defaultValue.kebele       ?? '');
  const [specificArea, setSpecificArea] = useState(defaultValue.specific_area ?? '');
  const [lat,          setLat]          = useState(defaultValue.latitude?.toString()  ?? '');
  const [lng,          setLng]          = useState(defaultValue.longitude?.toString() ?? '');
  const [hierarchyId,  setHierarchyId]  = useState<number | undefined>(defaultValue.location_hierarchy_id);

  const [gpsLoading,  setGpsLoading]  = useState(false);
  const [gpsFeedback, setGpsFeedback] = useState<{
    type: 'success' | 'error'; message: string; matchedName?: string; confidence?: number;
  } | null>(null);

  const [search,        setSearch]        = useState('');
  const [searchResults, setSearchResults] = useState<any[]>([]);
  const [searchOpen,    setSearchOpen]    = useState(false);
  const [searchLoading, setSearchLoading] = useState(false);
  const [cityQuery, setCityQuery] = useState(defaultValue.region ?? '');
  const [cityResults, setCityResults] = useState<any[]>([]);
  const [cityLoading, setCityLoading] = useState(false);
  const [selectedCity, setSelectedCity] = useState<any | null>(null);
  const [suggestedCities, setSuggestedCities] = useState<any[]>([]);

  useEffect(() => {
    const query = cityQuery.trim();
    if (selectedCity || query.length < 2) {
      setCityResults([]);
      return;
    }
    const controller = new AbortController();
    const timer = setTimeout(() => {
      setCityLoading(true);
      api.searchCities(query, locale, 12, controller.signal)
        .then(results => setCityResults(results ?? []))
        .catch(() => { if (!controller.signal.aborted) setCityResults([]); })
        .finally(() => { if (!controller.signal.aborted) setCityLoading(false); });
    }, 220);
    return () => { clearTimeout(timer); controller.abort(); };
  }, [cityQuery, locale, selectedCity]);

  // ── Load regions on mount ───────────────────────────────────────────────────
  useEffect(() => {
    api.getRegions().then(r => setRegions((r ?? []) as I18nLocation[])).catch(() => {});
  }, []);

  useEffect(() => {
    api.searchCities('', locale, 6)
      .then(results => setSuggestedCities(results ?? []))
      .catch(() => setSuggestedCities([]));
  }, [locale]);

  // ── Cascade: zones + subcities when region changes ──────────────────────────
  useEffect(() => {
    if (!region) {
      setZone(''); setSubcity(''); setWoreda('');
      setZones([]); setSubcities([]); setWoredas([]);
      return;
    }
    let alive = true;
    api.getZones(region).then(z => { if (alive) setZones((z ?? []) as I18nLocation[]); }).catch(() => {});
    api.getSubcities(region).then(s => { if (alive) setSubcities((s ?? []) as I18nLocation[]); }).catch(() => {});
    return () => { alive = false; };
  }, [region]);

  useEffect(() => {
    if (!region) return;
    api.getSubcities(region, zone || undefined)
      .then(s => setSubcities((s ?? []) as I18nLocation[]))
      .catch(() => {});
  }, [zone, region]);

  useEffect(() => {
    if (!region || !subcity) return;
    api.getWoredas(region, subcity, zone || undefined)
      .then(w => setWoredas((w ?? []) as I18nLocation[]))
      .catch(() => {});
  }, [subcity, region, zone]);

  useEffect(() => {
    if (subcity || !region || !zone) return;
    api.getWoredas(region, '', zone)
      .then(w => { if ((w ?? []).length > 0) setWoredas(w as I18nLocation[]); })
      .catch(() => {});
  }, [zone, region, subcity]);

  // ── Emit value upstream ─────────────────────────────────────────────────────
  const emit = useCallback((
    r: string, z: string, s: string, w: string,
    k: string, area: string, la: string, lo: string, hid?: number
  ) => {
    const v: LocationValue = {};
    if (r)   v.region   = r;
    if (z)   v.zone     = z;
    if (s)   v.subcity  = s;
    if (w)   v.woreda   = w;
    if (k)   v.kebele   = k;
    if (area) v.specific_area = area;
    if (hid)  v.location_hierarchy_id = hid;
    const latN = parseFloat(la), lngN = parseFloat(lo);
    if (!isNaN(latN)) v.latitude  = latN;
    if (!isNaN(lngN)) v.longitude = lngN;
    onChange(v);
  }, [onChange]);

  useEffect(() => {
    emit(region, zone, subcity, woreda, kebele, specificArea, lat, lng, hierarchyId);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [region, zone, subcity, woreda, hierarchyId, emit]);

  useEffect(() => {
    const timer = setTimeout(() =>
      emit(region, zone, subcity, woreda, kebele, specificArea, lat, lng, hierarchyId), 400);
    return () => clearTimeout(timer);
  }, [kebele, specificArea, lat, lng, emit, region, zone, subcity, woreda, hierarchyId]);

  // ── Debounced hierarchy search (supports any level + fuzzy) ────────────────
  useEffect(() => {
    const q = search.trim();
    if (!q) {
      setSearchResults([]); setSearchOpen(false); return;
    }
    setSearchLoading(true);
    const timer = setTimeout(() => {
      api.searchLocationHierarchy(q, locale)
        .then(r => { setSearchResults(r ?? []); setSearchOpen(true); })
        .catch(() => { setSearchResults([]); })
        .finally(() => setSearchLoading(false));
    }, 260);
    return () => clearTimeout(timer);
  }, [search, locale]);

  // ── Apply a search-hierarchy result at any specificity level ────────────────
  const applyHierarchyResult = (node: any) => {
    const levels = levelsFromBreadcrumbs(node);
    setRegion(levels.region || levels.city);
    setZone(levels.zone);
    setSubcity(levels.subcity);
    setWoreda(levels.woreda);
    const id = Number(node.id);
    setHierarchyId(Number.isInteger(id) && id > 0 ? id : undefined);
    setSearch(''); setSearchResults([]); setSearchOpen(false);
  };

  // ── Clear everything ─────────────────────────────────────────────────────────
  const clearAll = () => {
    setRegion(''); setZone(''); setSubcity(''); setWoreda('');
    setKebele(''); setSpecificArea(''); setLat(''); setLng('');
    setHierarchyId(undefined);
    setCityQuery(''); setSelectedCity(null); setCityResults([]);
    setSearch(''); setSearchResults([]); setSearchOpen(false);
    setGpsFeedback(null);
  };

  const selectCity = (city: any) => {
    const displayName = locale === 'am' ? (city.name_am || city.name_en)
      : locale === 'or' ? (city.name_om || city.name_en)
      : locale === 'ti' ? (city.name_ti || city.name_en)
      : city.name_en;
    setSelectedCity(city);
    setCityQuery(displayName);
    setRegion(city.name_en);
    setZone(''); setSubcity(''); setWoreda(''); setKebele('');
    setHierarchyId(Number(city.id));
  };

  const clearCity = () => {
    setSelectedCity(null);
    setCityQuery('');
    setCityResults([]);
    setRegion(''); setZone(''); setSubcity(''); setWoreda('');
    setHierarchyId(undefined);
  };

  // ── GPS auto-detect ──────────────────────────────────────────────────────────
  const handleUseCurrentLocation = () => {
    if (typeof window === 'undefined' || !navigator.geolocation) {
      setGpsFeedback({ type: 'error', message: ui.gps_no_support ?? 'GPS not supported by this browser.' });
      return;
    }
    if (window.isSecureContext === false &&
        window.location.hostname !== 'localhost' &&
        window.location.hostname !== '127.0.0.1') {
      setGpsFeedback({ type: 'error', message: ui.gps_needs_https ?? 'GPS requires HTTPS. Please select your location manually.' });
      return;
    }

    setGpsLoading(true);
    setGpsFeedback(null);

    navigator.geolocation.getCurrentPosition(
      async (pos) => {
        const userLat = pos.coords.latitude;
        const userLng = pos.coords.longitude;
        setLat(userLat.toFixed(6));
        setLng(userLng.toFixed(6));

        try {
          const res = await api.reverseGeocode(userLat, userLng, locale || 'en');
          // Backend returns: { data: { matched_location: { region, city, subcity, woreda, location_id, confidence, ... } } }
          const payload = (res as any)?.data ?? (res as any);
          const m = payload?.matched_location ?? payload;

          if (m && (m.region || m.city || m.subcity)) {
            const cityName = m.city || m.name || m.region || '';
            const cityMatches = cityName ? await api.searchCities(cityName, locale, 10).catch(() => []) : [];
            const city = cityMatches.find((candidate: any) =>
              String(candidate.name_en || '').toLocaleLowerCase() === String(cityName).toLocaleLowerCase()
            ) ?? cityMatches[0];
            if (city) {
              selectCity(city);
            } else {
              setRegion(m.region || m.city || '');
              setZone(m.zone || '');
              setSubcity(m.subcity || '');
              setWoreda(m.woreda || '');
              const lid = Number(m.location_id);
              if (Number.isInteger(lid) && lid > 0) setHierarchyId(lid);
            }

            setGpsFeedback({
              type: 'success',
              message: ui.gps_identified ?? 'Location identified.',
              matchedName: m.name ?? m.raw_address,
              confidence: Math.round((m.confidence || 0) * 100),
            });
          } else {
            setGpsFeedback({
              type: 'success',
              message: ui.gps_coords_saved ?? 'GPS coordinates saved.',
            });
          }
        } catch {
          setGpsFeedback({
            type: 'success',
            message: ui.gps_coords_saved ?? 'GPS coordinates saved.',
          });
        } finally {
          setGpsLoading(false);
        }
      },
      (err) => {
        setGpsLoading(false);
        const msg = err.code === err.PERMISSION_DENIED
          ? (ui.gps_permission_denied ?? 'Location permission denied. Please select manually.')
          : err.code === err.TIMEOUT
            ? (ui.gps_timeout ?? 'Location request timed out. Try again or select manually.')
            : (ui.gps_failed   ?? 'Failed to detect location.');
        setGpsFeedback({ type: 'error', message: msg });
      },
      { timeout: 12000, enableHighAccuracy: true }
    );
  };

  const hasSelection = region || zone || subcity || woreda;
  const breadcrumbParts = formatLocationParts({ region, zone, subcity, woreda, kebele }, locale);

  const applyRegion = (r: I18nLocation) => {
    setRegion(r.en); setZone(''); setSubcity(''); setWoreda('');
    setKebele(''); setSearch(''); setHierarchyId(undefined);
  };

  // ── Render ───────────────────────────────────────────────────────────────────
  return (
    <div className="flex flex-col gap-2.5">

      {/* City is the primary user-facing location; canonical ID is submitted. */}
      <div className="relative">
        <label className="block text-xs font-bold text-zinc-600 dark:text-zinc-300 mb-1">
          {ui.city_label ?? 'City'}
        </label>
        <div className="relative">
          <MapPin size={14} className="absolute left-3 top-1/2 -translate-y-1/2 text-zinc-400 pointer-events-none" />
          <input
            type="search"
            role="combobox"
            aria-autocomplete="list"
            aria-expanded={cityResults.length > 0}
            value={cityQuery}
            onChange={event => {
              setCityQuery(event.target.value);
              if (selectedCity) {
                setSelectedCity(null);
                setRegion(''); setZone(''); setSubcity(''); setWoreda(''); setHierarchyId(undefined);
              }
            }}
            placeholder={ui.city_search_placeholder ?? 'Search for a city'}
            className={`${INP} pl-9 pr-10`}
          />
          {cityLoading && <Loader2 size={14} className="absolute right-3 top-1/2 -translate-y-1/2 text-zinc-400 animate-spin" />}
          {cityQuery && !cityLoading && (
            <button type="button" aria-label={ui.clear_location ?? 'Clear city'} onClick={clearCity}
              className="absolute right-3 top-1/2 -translate-y-1/2 text-zinc-400 hover:text-zinc-700">
              <X size={14} />
            </button>
          )}
        </div>
        {cityResults.length > 0 && !selectedCity && (
          <ul role="listbox" className="absolute z-40 w-full mt-1 max-h-56 overflow-y-auto rounded-xl border border-zinc-200 dark:border-zinc-700 bg-white dark:bg-zinc-900 shadow-xl">
            {cityResults.map(city => {
              const name = locale === 'am' ? (city.name_am || city.name_en)
                : locale === 'or' ? (city.name_om || city.name_en)
                : locale === 'ti' ? (city.name_ti || city.name_en)
                : city.name_en;
              return <li key={city.id} role="option" aria-selected="false">
                <button type="button" onClick={() => selectCity(city)} className="w-full min-h-[44px] px-3 py-2 text-left hover:bg-blue-50 dark:hover:bg-blue-950/40">
                  <span className="block text-sm font-semibold text-zinc-900 dark:text-zinc-100">{name}</span>
                  <span className="block text-[11px] text-zinc-500">{city.name_en}{city.admin_code ? ` · ${city.admin_code}` : ''}</span>
                </button>
              </li>;
            })}
          </ul>
        )}
        {cityQuery.trim().length >= 2 && !cityLoading && !selectedCity && cityResults.length === 0 && (
          <p className="mt-1 px-1 text-[11px] text-zinc-500">{ui.city_no_results ?? 'No cities found. Try another spelling.'}</p>
        )}
      </div>

      {/* ── GPS button ── */}
      {enableGpsAutofill && (
        <button
          type="button"
          onClick={handleUseCurrentLocation}
          disabled={gpsLoading}
          className="w-full flex items-center justify-center gap-2 py-2 px-3 bg-gradient-to-r from-[#1769E0]/10 via-[#38A5FF]/10 to-[#1769E0]/10 hover:from-[#1769E0]/20 hover:to-[#38A5FF]/20 text-[#1769E0] dark:text-[#38A5FF] border border-[#1769E0]/30 rounded-xl text-xs font-bold transition-all shadow-sm group min-h-[44px]"
        >
          {gpsLoading
            ? <Loader2 size={14} className="animate-spin shrink-0" />
            : <Navigation size={14} className="group-hover:scale-110 transition-transform shrink-0" />}
          <span>{gpsLoading
            ? (ui.gps_detecting ?? 'Detecting location…')
            : (ui.gps_use_location ?? '📍 Use My Current Location')}
          </span>
        </button>
      )}

      {/* ── GPS feedback ── */}
      {gpsFeedback && (
        <div className={`p-2.5 rounded-xl text-xs flex items-start gap-2 border ${
          gpsFeedback.type === 'success'
            ? 'bg-emerald-50 dark:bg-emerald-950/40 text-emerald-800 dark:text-emerald-300 border-emerald-300 dark:border-emerald-800/60'
            : 'bg-amber-50 dark:bg-amber-950/40 text-amber-800 dark:text-amber-300 border-amber-300 dark:border-amber-800/60'
        }`}>
          {gpsFeedback.type === 'success'
            ? <CheckCircle2 size={15} className="text-emerald-600 dark:text-emerald-400 shrink-0 mt-0.5" />
            : <AlertCircle  size={15} className="text-amber-600 dark:text-amber-400 shrink-0 mt-0.5" />}
          <div className="flex-1">
            <p className="font-semibold leading-tight">{gpsFeedback.message}</p>
            {gpsFeedback.matchedName && (
              <p className="text-[11px] mt-0.5 opacity-90">
                {ui.gps_matched ?? 'Matched:'} <strong>{gpsFeedback.matchedName}</strong>
                {gpsFeedback.confidence !== undefined && gpsFeedback.confidence > 0
                  ? ` (${gpsFeedback.confidence}% ${ui.gps_confidence ?? 'confidence'})` : ''}
              </p>
            )}
          </div>
          <button type="button" onClick={() => setGpsFeedback(null)} className="text-zinc-400 hover:text-zinc-600 dark:hover:text-zinc-200 shrink-0">
            <X size={13} />
          </button>
        </div>
      )}

      {/* ── Selected breadcrumb ── */}
      {breadcrumbParts.length > 0 && (
        <div className="flex items-center gap-1.5 px-3 py-1.5 bg-zinc-100 dark:bg-zinc-800/80 rounded-xl text-xs text-zinc-600 dark:text-zinc-300 border border-zinc-200 dark:border-zinc-700/60">
          <MapPin size={12} className="text-[#1769E0] shrink-0" />
          <span className="font-bold text-zinc-700 dark:text-zinc-200 truncate">
            {breadcrumbParts.join(' › ')}
          </span>
        </div>
      )}

      {/* ── Smart text search (any level, any name) ── */}
      {searchable && (
        <div className="relative">
          <div className="relative">
            <Search size={13} className="absolute left-3 top-1/2 -translate-y-1/2 text-zinc-400 pointer-events-none" />
            <input
              type="text"
              value={search}
              onChange={e => setSearch(e.target.value)}
              onFocus={() => searchResults.length > 0 && setSearchOpen(true)}
              placeholder={ui.loc_search_placeholder ?? 'Type a place name — Addis Ababa, Bole, Oromia…'}
              className={`${SEL} pl-9 pr-8`}
            />
            {searchLoading && (
              <Loader2 size={12} className="absolute right-7 top-1/2 -translate-y-1/2 text-zinc-400 animate-spin" />
            )}
            {search && !searchLoading && (
              <button type="button" onClick={() => { setSearch(''); setSearchResults([]); setSearchOpen(false); }}
                className="absolute right-2.5 top-1/2 -translate-y-1/2 text-zinc-400 hover:text-zinc-600">
                <X size={13} />
              </button>
            )}
          </div>

          {/* hint text */}
          {!search && (
            <p className="text-[10px] text-zinc-400 dark:text-zinc-500 px-1 mt-0.5">
              {ui.loc_search_hint ?? 'Any level works — region, city, subcity, or woreda'}
            </p>
          )}

          {/* search results dropdown */}
          {searchOpen && (
            <div className="absolute z-30 w-full mt-1 bg-white dark:bg-zinc-900 border border-zinc-200 dark:border-zinc-700 rounded-xl shadow-2xl overflow-hidden max-h-64 overflow-y-auto">
              {searchResults.length === 0 && !searchLoading ? (
                <p className="px-3 py-3 text-xs text-zinc-400 text-center">
                  {ui.loc_no_results ?? 'No places found. Try another name.'}
                </p>
              ) : searchResults.map((node, i) => {
                const levels = levelsFromBreadcrumbs(node);
                const displayName = locale === 'am' ? (node.name_am || node.name_en)
                  : locale === 'or' ? (node.name_om || node.name_en)
                  : locale === 'ti' ? (node.name_ti || node.name_en)
                  : node.name_en;
                const path = [levels.region || levels.city, levels.zone, levels.subcity, levels.woreda]
                  .filter(Boolean).filter((v, idx, arr) => v !== arr[idx - 1]);
                return (
                  <button key={node.id ?? i} type="button"
                    onClick={() => applyHierarchyResult(node)}
                    className="w-full text-left px-3 py-2.5 hover:bg-[#1769E0]/8 dark:hover:bg-[#1769E0]/20 transition-colors border-b border-zinc-100 dark:border-zinc-800 last:border-0 flex items-center gap-2 min-h-[44px]">
                    <MapPin size={12} className="text-[#1769E0] shrink-0" />
                    <div className="min-w-0 flex-1">
                      <p className="text-sm font-bold text-zinc-900 dark:text-zinc-100 truncate">{displayName}</p>
                      <p className="text-[10px] text-zinc-400 truncate">{path.join(' › ')}</p>
                    </div>
                    <span className="shrink-0 text-[9px] font-black uppercase px-1.5 py-0.5 rounded bg-zinc-100 dark:bg-zinc-800 text-zinc-500 dark:text-zinc-400">
                      {node.location_type}
                    </span>
                  </button>
                );
              })}
            </div>
          )}
        </div>
      )}

      {/* ── Popular hubs quick-pick ── */}
      {!hasSelection && suggestedCities.length > 0 && (
        <div className="flex flex-col gap-1">
          <p className="text-[10px] font-black uppercase tracking-wider text-zinc-400">
            {ui.city_suggestions ?? 'Suggested cities'}
          </p>
          <div className="flex flex-wrap gap-1">
            {suggestedCities.map(city => {
              const name = locale === 'am' ? (city.name_am || city.name_en)
                : locale === 'or' ? (city.name_om || city.name_en)
                : locale === 'ti' ? (city.name_ti || city.name_en)
                : city.name_en;
              return <button key={city.id} type="button" onClick={() => selectCity(city)}
                className="text-[11px] font-bold px-2.5 py-1 rounded-lg bg-zinc-100 dark:bg-zinc-800 text-zinc-600 dark:text-zinc-300 hover:bg-[#1769E0]/10 hover:text-[#1769E0] dark:hover:text-[#38A5FF] transition-all border border-zinc-200/60 dark:border-zinc-700/60 min-h-[36px] flex items-center">
                {name}
              </button>;
            })}
          </div>
        </div>
      )}

      {/* ── Optional narrow-down hint + dropdowns ── */}
      {hasSelection && selectedCity && (
        <input
          type="text"
          value={specificArea}
          onChange={event => setSpecificArea(event.target.value)}
          placeholder={ui.locality_placeholder ?? 'Neighborhood or locality (optional)'}
          className={INP}
        />
      )}

      {hasSelection && !selectedCity && (
        <details className="group">
          <summary className="text-[10px] font-black uppercase tracking-wider text-zinc-400 cursor-pointer select-none list-none flex items-center gap-1 hover:text-[#1769E0] transition-colors">
            <span className="group-open:rotate-90 inline-block transition-transform">▶</span>
            {ui.loc_narrow_down ?? 'Additional area details (optional)'}
          </summary>
          <div className="flex flex-col gap-2 mt-2">
            {/* Region */}
            <select className={SEL} value={region} onChange={e => {
              setRegion(e.target.value); setZone(''); setSubcity(''); setWoreda(''); setHierarchyId(undefined);
            }}>
              <option value="">{ui.all_regions ?? 'All Regions'}</option>
              {regions.map(r => <option key={r.en} value={r.en}>{locName(r, locale)}</option>)}
            </select>
            {/* Zone */}
            {zones.length > 0 && (
              <select className={SEL} value={zone} onChange={e => {
                setZone(e.target.value); setSubcity(''); setWoreda(''); setHierarchyId(undefined);
              }}>
                <option value="">{ui.all_zones ?? 'All Zones'}</option>
                {zones.map(z => <option key={z.en} value={z.en}>{locName(z, locale)}</option>)}
              </select>
            )}
            {/* Subcity */}
            {subcities.length > 0 && (
              <select className={SEL} value={subcity} onChange={e => {
                setSubcity(e.target.value); setWoreda(''); setHierarchyId(undefined);
              }}>
                <option value="">{ui.all_subcities ?? 'All Subcities'}</option>
                {subcities.map(s => <option key={s.en} value={s.en}>{locName(s, locale)}</option>)}
              </select>
            )}
            {/* Woreda */}
            {woredas.length > 0 && (
              <select className={SEL} value={woreda} onChange={e => {
                setWoreda(e.target.value); setHierarchyId(undefined);
              }}>
                <option value="">{ui.all_woredas ?? 'All Woredas'}</option>
                {woredas.map(w => <option key={w.en} value={w.en}>{locName(w, locale)}</option>)}
              </select>
            )}
            {/* Kebele */}
            {showPrecise && (subcity || woreda) && (
              <input type="text" value={kebele} onChange={e => setKebele(e.target.value)}
                placeholder={ui.kebele_placeholder ?? 'Kebele (optional, e.g. Kebele 01)'}
                className={INP} />
            )}
            {/* Specific area */}
            {showPrecise && region && (
              <input type="text" value={specificArea} onChange={e => setSpecificArea(e.target.value)}
                placeholder={ui.specific_area_placeholder ?? 'Specific area / landmark (optional)'}
                className={INP} />
            )}
          </div>
        </details>
      )}

      {/* ── GPS coordinates (optional) ── */}
      {showCoords && (
        <details>
          <summary className="text-[10px] font-black uppercase tracking-wider text-zinc-400 cursor-pointer select-none list-none flex items-center gap-1 hover:text-[#1769E0] transition-colors">
            <span>▶</span> {ui.gps_label ?? 'GPS Coordinates (optional)'}
          </summary>
          <div className="flex flex-col sm:flex-row gap-2 mt-2">
            <input type="number" step="0.0000001" value={lat} onChange={e => setLat(e.target.value)}
              placeholder={ui.latitude_placeholder  ?? 'Latitude (e.g. 9.0320)'}
              className={`${INP} flex-1`} />
            <input type="number" step="0.0000001" value={lng} onChange={e => setLng(e.target.value)}
              placeholder={ui.longitude_placeholder ?? 'Longitude (e.g. 38.7469)'}
              className={`${INP} flex-1`} />
          </div>
        </details>
      )}

      {/* ── Clear ── */}
      {hasSelection && (
        <button type="button" onClick={clearAll}
          className="flex items-center gap-1.5 text-xs text-zinc-400 hover:text-red-500 transition-colors self-start">
          <X size={11} /> {ui.clear_location ?? 'Clear location'}
        </button>
      )}
    </div>
  );
}
