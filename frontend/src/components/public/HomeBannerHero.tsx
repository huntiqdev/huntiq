'use client';

/**
 * HomeBannerHero
 * ──────────────
 * Full-bleed banner (admin-controlled image/video from DB) with:
 *   • Centre: location-first slogan (i18n, all 4 languages)
 *   • Bottom: docked discovery bar — location search + "Show listings"
 *             submits directly to /products, one step from home to listings
 *
 * Layout:
 *   [        BANNER IMAGE (admin-uploaded)           ]
 *   [   Your location. Your market.   (slogan)       ]
 *   [  Buy · Sell · Rent · Services…  (sub)          ]
 *   [                                                 ]
 *   [  🔍 [Type a place…]  [Show listings →]         ] ← docked bar
 */

import { useEffect, useRef, useState, useCallback } from 'react';
import { useRouter } from 'next/navigation';
import { MapPin, ArrowRight, ChevronLeft, ChevronRight, Store, X, Loader2 } from 'lucide-react';
import { api } from '@/lib/api';
import { useLocale } from '@/hooks/useLocale';
import { buildDiscoverySearchURL } from '@/lib/discovery-search.mjs';
import type { LocationValue } from '@/components/location/LocationSelector';

// ── Types ─────────────────────────────────────────────────────────────────────

interface Banner {
  id: number;
  banner_type: string;
  media_type: 'image' | 'video';
  media_url: string;
  title: string;
  subtitle: string;
  link_url: string;
  promotion_text: string;
  is_active: boolean;
  sort_order: number;
}

const FALLBACK: Banner = {
  id: 0, banner_type: 'seller', media_type: 'image',
  media_url: 'https://images.unsplash.com/photo-1556742031-c6961e8560b0?w=1600&q=85',
  title: '', subtitle: '', link_url: '', promotion_text: '', is_active: true, sort_order: 0,
};

const ACCENT   = '#1769E0';
const SLIDE_MS = 6000;

// ── Banner media ─────────────────────────────────────────────────────────────

function BannerMedia({ banner }: { banner: Banner }) {
  if (banner.media_type === 'video' && banner.media_url) {
    return <video key={banner.media_url} src={banner.media_url} autoPlay muted loop playsInline className="absolute inset-0 w-full h-full object-cover" />;
  }
  if (banner.media_url) {
    return (
      // eslint-disable-next-line @next/next/no-img-element
      <img key={banner.media_url} src={banner.media_url} alt={banner.title}
        className="absolute inset-0 w-full h-full object-cover" loading="eager"
        onError={e => { (e.currentTarget as HTMLElement).style.display = 'none'; }} />
    );
  }
  return null;
}

// ── Docked 2-step discovery bar ──────────────────────────────────────────────
// Step 1: Type / GPS-detect location → confirm
// Step 2: Choose intent (Buy/Rent | Sell | Services | Browse all) → /products

const INTENTS = [
  { value: 'all',      icon: '🔍', labelKey: 'intent_browse_all' },
  { value: 'sale',     icon: '🛍️', labelKey: 'intent_buy_rent'   },
  { value: 'rent',     icon: '🏠', labelKey: 'intent_sell'        },
  { value: 'announce', icon: '💼', labelKey: 'intent_service'     },
] as const;

function DiscoveryBar() {
  const { t, locale } = useLocale();
  const ui = t.ui as any;
  const router = useRouter();

  // step 1 = location, step 2 = intent
  const [step,         setStep]         = useState<1 | 2>(1);
  const [query,        setQuery]        = useState('');
  const [location,     setLocation]     = useState<LocationValue>({});
  const [locationLabel, setLocationLabel] = useState('');
  const [results,      setResults]      = useState<any[]>([]);
  const [open,         setOpen]         = useState(false);
  const [loading,      setLoading]      = useState(false);
  const [gpsLoading,   setGpsLoading]   = useState(false);

  const hasLocation = !!(location.region || location.location_hierarchy_id);

  // Debounced hierarchy search
  useEffect(() => {
    const q = query.trim();
    if (!q || step === 2) { setResults([]); setOpen(false); return; }
    setLoading(true);
    const timer = setTimeout(() => {
      api.searchLocationHierarchy(q, locale)
        .then(r => { setResults(r ?? []); setOpen((r ?? []).length > 0); })
        .catch(() => setResults([]))
        .finally(() => setLoading(false));
    }, 240);
    return () => clearTimeout(timer);
  }, [query, locale, step]);

  const extractLevels = (node: any): LocationValue => {
    const lv: LocationValue = {};
    for (const bc of node.breadcrumbs ?? []) {
      if (bc.location_type === 'region' || bc.location_type === 'city') lv.region = bc.name;
      if (bc.location_type === 'zone')    lv.zone    = bc.name;
      if (bc.location_type === 'subcity') lv.subcity = bc.name;
      if (bc.location_type === 'woreda')  lv.woreda  = bc.name;
    }
    if (node.location_type === 'region' || node.location_type === 'city')
      lv.region = node.name_en ?? node.name;
    if (node.id) lv.location_hierarchy_id = node.id;
    return lv;
  };

  const applyNode = (node: any) => {
    const lv = extractLevels(node);
    setLocation(lv);
    const display = [lv.subcity, lv.region].filter(Boolean).join(', ');
    setLocationLabel(display);
    setQuery(display);
    setOpen(false);
    setResults([]);
    // Auto-advance to step 2
    setTimeout(() => setStep(2), 150);
  };

  const handleGps = () => {
    if (!navigator.geolocation) return;
    setGpsLoading(true);
    navigator.geolocation.getCurrentPosition(
      async pos => {
        try {
          const res = await api.reverseGeocode(pos.coords.latitude, pos.coords.longitude, locale);
          const m = (res as any)?.data?.matched_location ?? (res as any)?.matched_location ?? {};
          if (m.region || m.city) {
            const lv: LocationValue = {
              region:   m.region || m.city,
              subcity:  m.subcity || '',
              woreda:   m.woreda  || '',
              location_hierarchy_id: m.location_id,
            };
            setLocation(lv);
            const label = [m.subcity, m.region || m.city].filter(Boolean).join(', ');
            setLocationLabel(label);
            setQuery(label);
            setStep(2);
          }
        } catch {}
        setGpsLoading(false);
      },
      () => setGpsLoading(false),
      { timeout: 10000, enableHighAccuracy: true }
    );
  };

  const handleIntentClick = (intentValue: string) => {
    const url = buildDiscoverySearchURL({
      query: '',
      location,
      categoryId: undefined,
      listingType: intentValue as any,
    });
    router.push(url);
  };

  const handleStep1Submit = (e: React.FormEvent) => {
    e.preventDefault();
    if (hasLocation) setStep(2);
  };

  const inLabel = locationLabel || query;

  return (
    <div className="relative z-20">

      {/* ── STEP 1: Location ── */}
      {step === 1 && (
        <form onSubmit={handleStep1Submit} className="flex flex-col xs:flex-row items-stretch gap-1.5 xs:gap-2">
          <div className="flex flex-1 items-center gap-1 bg-white dark:bg-zinc-800 rounded-xl shadow-lg min-h-[48px] border border-white/30 overflow-visible">
            {/* GPS */}
            <button type="button" onClick={handleGps} disabled={gpsLoading}
              className="flex items-center justify-center w-10 h-10 ml-1 rounded-lg text-[#1769E0] hover:bg-blue-50 dark:hover:bg-zinc-700 transition-all shrink-0"
              title={ui.gps_use_location ?? 'Use current location'}>
              {gpsLoading
                ? <Loader2 size={16} className="animate-spin" />
                : <MapPin size={16} />}
            </button>
            {/* Text input */}
            <div className="flex-1 relative">
              <input
                type="text"
                autoComplete="off"
                value={query}
                onChange={e => { setQuery(e.target.value); setLocation({}); }}
                onFocus={() => results.length > 0 && setOpen(true)}
                placeholder={ui.loc_search_placeholder ?? 'Type a place — Addis Ababa, Bole, Oromia…'}
                className="w-full bg-transparent text-zinc-900 dark:text-zinc-100 text-sm font-medium placeholder-zinc-400 outline-none py-3 pr-8"
              />
              {query && (
                <button type="button"
                  onClick={() => { setQuery(''); setLocation({}); setResults([]); setOpen(false); }}
                  className="absolute right-2 top-1/2 -translate-y-1/2 text-zinc-400 hover:text-zinc-600">
                  <X size={13} />
                </button>
              )}
            </div>
            {loading && <Loader2 size={12} className="text-zinc-400 animate-spin mr-2 shrink-0" />}
          </div>

          {/* Confirm button */}
          <button type="submit" disabled={!hasLocation && !query.trim()}
            className="flex items-center justify-center gap-2 px-5 py-3 rounded-xl font-black text-sm text-white min-h-[48px] min-w-[120px] transition-all shadow-lg disabled:opacity-50 shrink-0"
            style={{ background: ACCENT, boxShadow: `0 6px 24px ${ACCENT}55` }}>
            <ArrowRight size={16} className="shrink-0" />
            <span className="truncate">{ui.confirm_location ?? 'Next'}</span>
          </button>

          {/* Search dropdown */}
          {open && results.length > 0 && (
            <div className="absolute top-full left-0 right-0 mt-1 bg-white dark:bg-zinc-900 border border-zinc-200 dark:border-zinc-700 rounded-xl shadow-2xl z-50 max-h-56 overflow-y-auto">
              {results.slice(0, 7).map((node, i) => {
                const name = locale === 'am' ? (node.name_am || node.name_en)
                  : locale === 'or' ? (node.name_om || node.name_en)
                  : locale === 'ti' ? (node.name_ti || node.name_en)
                  : node.name_en;
                const path = (node.breadcrumbs ?? [])
                  .filter((b: any) => b.location_type !== 'country')
                  .map((b: any) => b.name).join(' › ');
                return (
                  <button key={node.id ?? i} type="button" onClick={() => applyNode(node)}
                    className="w-full text-left px-4 py-2.5 hover:bg-blue-50 dark:hover:bg-zinc-800 transition-colors border-b border-zinc-100 dark:border-zinc-800 last:border-0 flex items-center gap-2 min-h-[44px]">
                    <MapPin size={12} className="text-[#1769E0] shrink-0" />
                    <div className="min-w-0 flex-1">
                      <p className="text-sm font-bold text-zinc-900 dark:text-zinc-100 truncate">{name}</p>
                      <p className="text-[10px] text-zinc-400 truncate">{path}</p>
                    </div>
                    <span className="ml-auto text-[9px] font-black uppercase px-1.5 py-0.5 rounded bg-zinc-100 dark:bg-zinc-800 text-zinc-500 shrink-0">
                      {node.location_type}
                    </span>
                  </button>
                );
              })}
            </div>
          )}
        </form>
      )}

      {/* ── STEP 2: Intent ── */}
      {step === 2 && (
        <div className="flex flex-col gap-2.5">
          {/* Location confirmed header */}
          <div className="flex items-center gap-2 justify-between">
            <div className="flex items-center gap-1.5 px-3 py-1.5 rounded-lg bg-emerald-500/20 border border-emerald-400/40 backdrop-blur-sm">
              <MapPin size={12} className="text-emerald-300 shrink-0" />
              <span className="text-xs font-bold text-white truncate max-w-[200px] xs:max-w-xs">
                {inLabel}
              </span>
            </div>
            <button type="button" onClick={() => { setStep(1); setLocation({}); }}
              className="text-xs text-white/70 hover:text-white flex items-center gap-1 transition-colors px-2 py-1 rounded-lg hover:bg-white/10">
              <X size={12} /> {ui.clear_location ?? 'Change'}
            </button>
          </div>

          {/* Intent heading */}
          <p className="text-[11px] font-black uppercase tracking-widest text-white/80">
            {ui.intent_heading ?? 'What are you looking for?'}
            {inLabel && (
              <span className="normal-case font-semibold text-white/60">
                {' '}{ui.intent_in_location ?? 'in'} {inLabel}
              </span>
            )}
          </p>

          {/* Intent grid */}
          <div className="grid grid-cols-2 xs:grid-cols-4 gap-2">
            {INTENTS.map(({ value, icon, labelKey }) => (
              <button key={value} type="button"
                onClick={() => handleIntentClick(value)}
                className="flex flex-col xs:flex-row items-center justify-center gap-1.5 px-3 py-3 xs:py-2.5 rounded-xl font-black text-xs text-white transition-all hover:scale-[1.03] active:scale-95 min-h-[52px] xs:min-h-[44px]"
                style={{
                  background: value === 'all'
                    ? 'rgba(255,255,255,0.14)'
                    : value === 'sale'
                      ? 'rgba(234,88,12,0.75)'
                      : value === 'rent'
                        ? 'rgba(23,105,224,0.75)'
                        : 'rgba(16,163,106,0.75)',
                  backdropFilter: 'blur(8px)',
                  border: '1.5px solid rgba(255,255,255,0.22)',
                  boxShadow: '0 4px 16px rgba(0,0,0,0.25)',
                }}>
                <span className="text-base xs:text-sm leading-none">{icon}</span>
                <span className="text-center xs:text-left leading-tight">
                  {ui[labelKey] ?? labelKey}
                </span>
              </button>
            ))}
          </div>
        </div>
      )}

    </div>
  );
}

// ── Main component ────────────────────────────────────────────────────────────

export function HomeBannerHero() {
  const { t } = useLocale();
  const ui = t.ui as any;

  const [banners,  setBanners]  = useState<Banner[]>([]);
  const [loading,  setLoading]  = useState(true);
  const [active,   setActive]   = useState(0);
  const [fading,   setFading]   = useState(false);
  const timerRef = useRef<ReturnType<typeof setTimeout> | null>(null);

  useEffect(() => {
    let alive = true;
    api.getBanners('seller')
      .then((data: Banner[]) => { if (alive) setBanners(Array.isArray(data) && data.length > 0 ? data : [FALLBACK]); })
      .catch(() => { if (alive) setBanners([FALLBACK]); })
      .finally(() => { if (alive) setLoading(false); });
    return () => { alive = false; };
  }, []);

  const slides = banners.length > 0 ? banners : [FALLBACK];
  const total  = slides.length;

  const goTo = useCallback((next: number) => {
    if (fading || total <= 1) return;
    setFading(true);
    setTimeout(() => { setActive(next); setFading(false); }, 400);
  }, [fading, total]);

  useEffect(() => {
    if (total <= 1) return;
    timerRef.current = setTimeout(() => goTo((active + 1) % total), SLIDE_MS);
    return () => { if (timerRef.current) clearTimeout(timerRef.current); };
  }, [active, total, goTo]);

  const current = slides[active] ?? FALLBACK;

  return (
    <div
      className="relative w-full overflow-visible bg-zinc-900"
      style={{ minHeight: '400px', maxHeight: '620px' }}
      aria-label={ui.hero_banner_region ?? 'Hero banner'}
    >
      {/* Background */}
      <div className="absolute inset-0 transition-opacity duration-500 overflow-hidden" style={{ opacity: fading ? 0 : 1 }}>
        <BannerMedia banner={current} />
        <div className="absolute inset-0 bg-gradient-to-b from-black/50 via-black/35 to-black/80" />
        <div className="absolute inset-0 bg-gradient-to-r from-black/40 via-transparent to-transparent" />
      </div>

      {/* Preload next */}
      {total > 1 && slides[(active + 1) % total].media_type === 'image' && (
        // eslint-disable-next-line @next/next/no-img-element
        <img src={slides[(active + 1) % total].media_url} alt="" className="hidden" aria-hidden="true" />
      )}

      {/* Loading skeleton */}
      {loading && <div className="absolute inset-0 z-30 bg-zinc-900 flex items-center justify-center"><div className="w-7 h-7 rounded-full border-2 border-blue-500 border-t-transparent animate-spin" /></div>}

      {/* Content layer */}
      <div className="absolute inset-0 z-10 flex flex-col justify-between px-4 py-5 sm:px-8 sm:py-7 lg:px-14 lg:py-10">

        {/* Top: sell shortcut */}
        <div>
          <a href="/seller/product/new"
            className="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-full text-[11px] sm:text-xs font-black uppercase tracking-wider text-white/90 transition-all hover:bg-white/20"
            style={{ background: 'rgba(255,255,255,0.14)', backdropFilter: 'blur(8px)', border: '1.5px solid rgba(255,255,255,0.22)' }}>
            <Store size={13} />
            {ui.hero_cta_sell ?? 'Start listing'}
          </a>
          {current.promotion_text && (
            <span className="ml-2 inline-flex items-center gap-1 px-2.5 py-1 rounded-full text-[9px] sm:text-[10px] font-black uppercase tracking-wider text-white"
              style={{ background: '#ea580c', boxShadow: '0 2px 10px rgba(234,88,12,0.5)' }}>
              🎁 {current.promotion_text}
            </span>
          )}
        </div>

        {/* Centre: slogan */}
        <div className="text-center space-y-1 sm:space-y-2">
          <div className="flex items-center justify-center gap-1.5">
            <MapPin size={12} className="text-blue-300 shrink-0" />
            <span className="text-[9px] sm:text-[11px] font-black uppercase tracking-[0.18em] text-blue-300">
              {ui.hero_eyebrow ?? 'Pick your place. Find your deal.'}
            </span>
          </div>
          <h1 className="text-2xl xs:text-3xl sm:text-4xl lg:text-5xl xl:text-6xl font-black text-white leading-tight tracking-tight drop-shadow-xl"
            style={{ textShadow: '0 2px 20px rgba(0,0,0,0.6)' }}>
            {ui.hero_slogan_line1 ?? 'Your location.'}{' '}
            <span style={{ color: '#38A5FF' }}>{ui.hero_slogan_line2 ?? 'Your market.'}</span>
          </h1>
          <p className="text-[11px] sm:text-sm text-white/80 drop-shadow line-clamp-2"
            style={{ textShadow: '0 1px 8px rgba(0,0,0,0.8)' }}>
            {ui.hero_sub ?? 'Buy · Sell · Rent · Services · Jobs · Properties — all in one place.'}
          </p>
          {current.title && (
            <div className="inline-block px-3 py-1 rounded-full bg-black/40 backdrop-blur-sm border border-white/20 max-w-full">
              <p className="text-[10px] sm:text-xs font-bold text-white/90 tracking-wide truncate">
                {current.title}{current.subtitle ? ` · ${current.subtitle}` : ''}
              </p>
            </div>
          )}
        </div>

        {/* Bottom: docked discovery bar */}
        <div className="relative">
          <DiscoveryBar />
        </div>
      </div>

      {/* Slide controls */}
      {total > 1 && (
        <>
          <button type="button" onClick={() => goTo((active - 1 + total) % total)} aria-label="Previous"
            className="absolute left-2 top-1/2 -translate-y-1/2 z-20 w-8 h-8 rounded-full flex items-center justify-center hover:scale-110 transition-all"
            style={{ background: 'rgba(255,255,255,0.15)', backdropFilter: 'blur(8px)', border: '1px solid rgba(255,255,255,0.2)' }}>
            <ChevronLeft size={16} className="text-white" />
          </button>
          <button type="button" onClick={() => goTo((active + 1) % total)} aria-label="Next"
            className="absolute right-2 top-1/2 -translate-y-1/2 z-20 w-8 h-8 rounded-full flex items-center justify-center hover:scale-110 transition-all"
            style={{ background: 'rgba(255,255,255,0.15)', backdropFilter: 'blur(8px)', border: '1px solid rgba(255,255,255,0.2)' }}>
            <ChevronRight size={16} className="text-white" />
          </button>
          <div className="absolute bottom-16 sm:bottom-20 right-4 z-20 flex items-center gap-1.5">
            {slides.map((_, i) => (
              <button key={i} type="button" onClick={() => goTo(i)} aria-label={`Slide ${i + 1}`}
                className="rounded-full transition-all"
                style={{ width: i === active ? '16px' : '5px', height: '5px', background: i === active ? ACCENT : 'rgba(255,255,255,0.4)' }} />
            ))}
          </div>
          <div className="absolute bottom-14 sm:bottom-18 left-0 right-0 h-0.5 bg-white/10">
            <div key={active} className="h-full" style={{ background: ACCENT, animation: `bannerProgress ${SLIDE_MS}ms linear forwards` }} />
          </div>
        </>
      )}

      <style>{`
        @keyframes bannerProgress { from { width: 0% } to { width: 100% } }
      `}</style>
    </div>
  );
}
