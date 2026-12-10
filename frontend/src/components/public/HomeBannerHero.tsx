'use client';

/**
 * HomeBannerHero
 * ──────────────
 * Full-width cinematic banner driven entirely by DB records from GET /api/banners?type=seller.
 * Falls back to a branded gradient when no active banners exist.
 *
 * Centre of every slide shows the location-first slogan and CTA to /find.
 * Admin can upload any image/video, set title/subtitle/link at any time — no code deploy needed.
 *
 * Auto-rotates through slides every 6 s. Fade transition.
 * On mobile the slogan stacks vertically and fills the full banner width.
 */

import { useEffect, useRef, useState, useCallback } from 'react';
import Link from 'next/link';
import { MapPin, ArrowRight, ChevronLeft, ChevronRight, Store } from 'lucide-react';
import { api } from '@/lib/api';
import { useLocale } from '@/hooks/useLocale';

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

// Fallback shown when no DB banners are configured yet
const FALLBACK_BANNER: Banner = {
  id: 0,
  banner_type: 'seller',
  media_type: 'image',
  media_url: 'https://images.unsplash.com/photo-1556742031-c6961e8560b0?w=1600&q=85',
  title: '',
  subtitle: '',
  link_url: '',
  promotion_text: '',
  is_active: true,
  sort_order: 0,
};

const ACCENT   = '#1769E0';
const SLIDE_MS = 6000;

// ── Helpers ───────────────────────────────────────────────────────────────────

function BannerMedia({ banner }: { banner: Banner }) {
  if (banner.media_type === 'video' && banner.media_url) {
    return (
      <video
        key={banner.media_url}
        src={banner.media_url}
        autoPlay muted loop playsInline
        className="absolute inset-0 w-full h-full object-cover"
      />
    );
  }
  if (banner.media_url) {
    return (
      // eslint-disable-next-line @next/next/no-img-element
      <img
        key={banner.media_url}
        src={banner.media_url}
        alt={banner.title}
        className="absolute inset-0 w-full h-full object-cover"
        loading="eager"
        onError={e => { (e.currentTarget as HTMLElement).style.display = 'none'; }}
      />
    );
  }
  return null;
}

// ── Main component ────────────────────────────────────────────────────────────

export function HomeBannerHero() {
  const { t, locale } = useLocale();
  const ui  = (t as any).ui  ?? {};
  const nav = (t as any).nav ?? {};

  const [banners,  setBanners]  = useState<Banner[]>([]);
  const [loading,  setLoading]  = useState(true);
  const [active,   setActive]   = useState(0);
  const [fading,   setFading]   = useState(false);
  const timerRef = useRef<ReturnType<typeof setTimeout> | null>(null);

  // Fetch active seller banners from DB
  useEffect(() => {
    let alive = true;
    api.getBanners('seller')
      .then((data: Banner[]) => { if (alive) setBanners(Array.isArray(data) && data.length > 0 ? data : [FALLBACK_BANNER]); })
      .catch(() => { if (alive) setBanners([FALLBACK_BANNER]); })
      .finally(() => { if (alive) setLoading(false); });
    return () => { alive = false; };
  }, []);

  const slides = banners.length > 0 ? banners : [FALLBACK_BANNER];
  const total  = slides.length;

  const goTo = useCallback((next: number) => {
    if (fading || total <= 1) return;
    setFading(true);
    setTimeout(() => {
      setActive(next);
      setFading(false);
    }, 400);
  }, [fading, total]);

  // Auto-rotate
  useEffect(() => {
    if (total <= 1) return;
    timerRef.current = setTimeout(() => goTo((active + 1) % total), SLIDE_MS);
    return () => { if (timerRef.current) clearTimeout(timerRef.current); };
  }, [active, total, goTo]);

  const current = slides[active] ?? FALLBACK_BANNER;

  return (
    <div
      className="relative w-full overflow-hidden bg-zinc-900"
      style={{ aspectRatio: '21/8', minHeight: '260px', maxHeight: '540px' }}
      aria-label={ui.hero_banner_region ?? 'Hero banner'}
    >
      {/* ── Background media ── */}
      <div
        className="absolute inset-0 z-0 transition-opacity duration-500"
        style={{ opacity: fading ? 0 : 1 }}
      >
        <BannerMedia banner={current} />
        {/* Dark overlays for text legibility — works in both light & dark themes */}
        <div className="absolute inset-0 bg-gradient-to-r from-black/80 via-black/45 to-black/25 dark:from-black/85 dark:via-black/55 dark:to-black/30" />
        <div className="absolute inset-0 bg-gradient-to-t from-black/65 via-transparent to-black/10" />
      </div>

      {/* ── Preload next slide image for smooth transitions ── */}
      {total > 1 && slides[(active + 1) % total].media_type === 'image' && slides[(active + 1) % total].media_url && (
        // eslint-disable-next-line @next/next/no-img-element
        <img src={slides[(active + 1) % total].media_url} alt="" className="hidden" aria-hidden="true" />
      )}

      {/* ── Centre slogan — location-first ── */}
      <div className="absolute inset-0 z-10 flex flex-col items-center justify-center text-center px-4 py-5 sm:px-8 sm:py-6">
        {/* Eyebrow */}
        <div className="flex items-center gap-1.5 mb-2 sm:mb-4">
          <MapPin size={13} className="text-blue-300 shrink-0" />
          <span className="text-[9px] sm:text-xs font-black uppercase tracking-[0.18em] sm:tracking-[0.2em] text-blue-300">
            {ui.hero_eyebrow ?? 'Pick your place. Find your deal.'}
          </span>
        </div>

        {/* Main slogan — scales down on small screens, wraps between the two lines */}
        <h1
          className="text-xl sm:text-4xl lg:text-5xl xl:text-6xl font-black text-white leading-tight tracking-tight drop-shadow-xl"
          style={{ textShadow: '0 2px 24px rgba(0,0,0,0.7)' }}
        >
          <span className="block xs:inline">{ui.hero_slogan_line1 ?? 'Your location.'}</span>{' '}
          <span className="block xs:inline" style={{ color: '#38A5FF' }}>{ui.hero_slogan_line2 ?? 'Your market.'}</span>
        </h1>

        {/* Sub — listing types; clamp lines on very small screens */}
        <p
          className="mt-1.5 sm:mt-3 text-[11px] sm:text-base text-white/85 max-w-md sm:max-w-lg leading-snug sm:leading-relaxed drop-shadow line-clamp-2 sm:line-clamp-none"
          style={{ textShadow: '0 1px 10px rgba(0,0,0,0.8)' }}
        >
          {ui.hero_sub ?? 'Buy · Sell · Rent · Services · Jobs · Properties — all in one place.'}
        </p>

        {/* CTA row — stacks full-width on tiny screens, side-by-side ≥ sm */}
        <div className="mt-3 sm:mt-6 flex flex-col xs:flex-row items-stretch xs:items-center justify-center gap-1.5 xs:gap-3 w-full xs:w-auto max-w-xs xs:max-w-none">
          {/* Primary: find listings */}
          <Link
            href="/find"
            className="inline-flex items-center justify-center gap-2 px-5 py-2.5 sm:px-7 sm:py-3 rounded-xl font-black text-xs sm:text-base text-white shadow-xl transition-all hover:-translate-y-0.5 active:translate-y-0 min-h-[44px]"
            style={{ background: ACCENT, boxShadow: `0 8px 32px ${ACCENT}66` }}
          >
            <MapPin size={15} className="shrink-0" />
            <span className="truncate">{ui.hero_cta_find ?? 'Find listings near you'}</span>
            <ArrowRight size={15} className="shrink-0" />
          </Link>

          {/* Secondary: start listing — ghost style, theme-agnostic */}
          <Link
            href="/seller/product/new"
            className="inline-flex items-center justify-center gap-2 px-4 py-2.5 sm:px-6 sm:py-3 rounded-xl font-black text-xs sm:text-base text-white/90 transition-all hover:bg-white/25 min-h-[44px]"
            style={{ background: 'rgba(255,255,255,0.14)', backdropFilter: 'blur(8px)', border: '1.5px solid rgba(255,255,255,0.25)' }}
          >
            <Store size={14} className="shrink-0" />
            <span className="truncate">{ui.hero_cta_sell ?? 'Start listing'}</span>
          </Link>
        </div>

        {/* Custom title/subtitle from admin-configured banner, if set */}
        {current.title && (
          <div className="mt-2 sm:mt-4 px-3 py-1.5 rounded-full bg-black/45 dark:bg-black/55 backdrop-blur-sm border border-white/20 max-w-full">
            <p className="text-[10px] sm:text-xs font-bold text-white/90 tracking-wide truncate">
              {current.title}
              {current.subtitle ? ` · ${current.subtitle}` : ''}
            </p>
          </div>
        )}

        {/* Promotion text overlay from banner */}
        {current.promotion_text && (
          <div className="mt-1.5 sm:mt-2 inline-flex items-center gap-1.5 px-3 py-1 rounded-full text-[9px] sm:text-xs font-black uppercase tracking-wider max-w-full"
            style={{ background: '#ea580c', color: '#fff', boxShadow: '0 2px 12px rgba(234,88,12,0.5)' }}>
            <span className="truncate">🎁 {current.promotion_text}</span>
          </div>
        )}
      </div>

      {/* ── Progress bar (bottom) ── */}
      {total > 1 && (
        <div className="absolute bottom-0 left-0 right-0 z-20 h-0.5 bg-white/10">
          <div
            key={active}
            className="h-full"
            style={{ background: ACCENT, animation: `bannerProgress ${SLIDE_MS}ms linear forwards` }}
          />
        </div>
      )}

      {/* ── Prev / Next arrows ── */}
      {total > 1 && (
        <>
          <button
            type="button"
            onClick={() => goTo((active - 1 + total) % total)}
            className="absolute left-2 sm:left-3 top-1/2 -translate-y-1/2 z-20 w-8 h-8 sm:w-9 sm:h-9 rounded-full flex items-center justify-center transition-all hover:scale-110"
            style={{ background: 'rgba(255,255,255,0.15)', backdropFilter: 'blur(8px)', border: '1px solid rgba(255,255,255,0.2)' }}
            aria-label="Previous"
          >
            <ChevronLeft size={18} className="text-white" />
          </button>
          <button
            type="button"
            onClick={() => goTo((active + 1) % total)}
            className="absolute right-2 sm:right-3 top-1/2 -translate-y-1/2 z-20 w-8 h-8 sm:w-9 sm:h-9 rounded-full flex items-center justify-center transition-all hover:scale-110"
            style={{ background: 'rgba(255,255,255,0.15)', backdropFilter: 'blur(8px)', border: '1px solid rgba(255,255,255,0.2)' }}
            aria-label="Next"
          >
            <ChevronRight size={18} className="text-white" />
          </button>
        </>
      )}

      {/* ── Dot indicators ── */}
      {total > 1 && (
        <div className="absolute bottom-3 right-4 z-20 flex items-center gap-1.5">
          {slides.map((_, i) => (
            <button
              key={i}
              type="button"
              onClick={() => goTo(i)}
              className="rounded-full transition-all duration-300"
              style={{ width: i === active ? '18px' : '6px', height: '6px', background: i === active ? ACCENT : 'rgba(255,255,255,0.4)' }}
              aria-label={`Slide ${i + 1}`}
            />
          ))}
        </div>
      )}

      {/* ── Loading skeleton ── */}
      {loading && (
        <div className="absolute inset-0 z-30 flex items-center justify-center bg-zinc-900">
          <div className="w-8 h-8 rounded-full border-2 border-blue-500 border-t-transparent animate-spin" />
        </div>
      )}

      <style>{`
        @keyframes bannerProgress { from { width: 0% } to { width: 100% } }
      `}</style>
    </div>
  );
}
