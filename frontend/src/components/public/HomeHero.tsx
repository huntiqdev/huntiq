'use client';
import { useEffect, useState, useRef, useCallback } from 'react';
import Link from 'next/link';
import {
  ShoppingBag, Store, Shield, Zap, Globe,
  Trophy, Package, ArrowRight,
  Gift, Users, Wallet, CheckCircle2, ChevronLeft, ChevronRight,
} from 'lucide-react';
import { useLocale } from '@/hooks/useLocale';
import { usePaymentSettings } from '@/hooks/usePaymentSettings';
import { fmtTpl } from '@/lib/i18n';
import { HomeDiscovery } from '@/components/public/HomeDiscovery';

interface SlideMode {
  key: 'sell' | 'buy';
  emoji: string;
  mediaSrc: string;
  mediaType: 'image' | 'video' | 'emoji';
  gradientFrom: string;
  gradientTo: string;
  accentBg: string;
  accentText: string;
  href: string;
  external?: boolean;
}

const SLIDE_MODES: SlideMode[] = [
  {
    key: 'sell',
    emoji: '🏪',
    mediaSrc: 'https://images.unsplash.com/photo-1556742031-c6961e8560b0?w=1600&q=85',
    mediaType: 'image',
    gradientFrom: '#1a0a00',
    gradientTo: '#7c2d12',
    accentBg: '#ea580c',
    accentText: '#ffffff',
    href: '/seller/product/new?type=sale',
  },
  {
    key: 'buy',
    emoji: '🛍️',
    mediaSrc: 'https://images.unsplash.com/photo-1542838132-92c53300491e?w=1600&q=85',
    mediaType: 'image',
    gradientFrom: '#00091a',
    gradientTo: '#1e3a5f',
    accentBg: '#2563eb',
    accentText: '#ffffff',
    href: '#home-discovery',
  },
];

function SlideBackground({ mode }: { mode: SlideMode }) {
  if (mode.mediaType === 'video') {
    return (
      <video
        src={mode.mediaSrc}
        autoPlay muted loop playsInline
        className="absolute inset-0 w-full h-full object-cover"
      />
    );
  }
  if (mode.mediaType === 'image' && mode.mediaSrc) {
    return (
      // eslint-disable-next-line @next/next/no-img-element
      <img
        src={mode.mediaSrc}
        alt=""
        className="absolute inset-0 w-full h-full object-cover transition-opacity duration-500"
        loading="eager"
        onError={(e) => {
          (e.currentTarget as HTMLElement).style.display = 'none';
        }}
      />
    );
  }
  return (
    <div
      className="absolute inset-0 flex items-center justify-center text-[20vw] select-none"
      style={{ background: `linear-gradient(135deg, ${mode.gradientFrom}, ${mode.gradientTo})` }}
    >
      {mode.emoji}
    </div>
  );
}

function HeroSlider() {
  const { t } = useLocale();
  const [active, setActive] = useState(0);
  const [prev, setPrev] = useState<number | null>(null);
  const [transitioning, setTransitioning] = useState(false);
  const timerRef = useRef<ReturnType<typeof setTimeout> | null>(null);

  const nav = t.nav as any;
  const ui = t.ui as any;

  const LABELS = [
    {
      title: nav.venn_sell_title ?? 'SELL / LANDLORD',
      sub: ui.hero_sell_sub ?? 'Sell products or rent properties as a landlord — reach thousands across Ethiopia.',
      btn: nav.venn_sell_btn ?? 'Start Listing →',
    },
    {
      title: nav.venn_buy_title ?? 'BUY / RENT',
      sub: ui.hero_buy_sub ?? 'Find available listings near you. Tell us what you need and where to look.',
      btn: ui.home_discovery_hero_cta ?? 'Find nearby →',
    },
  ];

  const goTo = useCallback((idx: number) => {
    if (idx === active || transitioning) return;
    setPrev(active);
    setActive(idx);
    setTransitioning(true);
    setTimeout(() => { setPrev(null); setTransitioning(false); }, 600);
  }, [active, transitioning]);

  useEffect(() => {
    timerRef.current = setTimeout(() => goTo((active + 1) % SLIDE_MODES.length), 5000);
    return () => { if (timerRef.current) clearTimeout(timerRef.current); };
  }, [active, goTo]);

  const mode = SLIDE_MODES[active];
  const pMode = prev !== null ? SLIDE_MODES[prev] : null;

  return (
    <div
      className="relative w-full overflow-hidden"
      style={{ aspectRatio: '16/7', minHeight: '280px', maxHeight: '600px' }}
    >
      {pMode && (
        <div
          key={`prev-${prev}`}
          className="absolute inset-0 z-0"
          style={{ animation: 'heroFadeOut 0.6s ease forwards' }}
        >
          <SlideBackground mode={pMode} />
        </div>
      )}
      <div
        key={`active-${active}`}
        className="absolute inset-0 z-0"
        style={{ animation: 'heroFadeIn 0.6s ease forwards' }}
      >
        <SlideBackground mode={mode} />
      </div>

      <div
        className="absolute inset-0 z-10 pointer-events-none"
        style={{ background: `linear-gradient(to right, ${mode.gradientFrom}ee 0%, ${mode.gradientFrom}99 40%, transparent 100%)` }}
      />
      <div
        className="absolute inset-0 z-10 pointer-events-none"
        style={{ background: 'linear-gradient(to top, rgba(0,0,0,0.55) 0%, transparent 50%)' }}
      />

      <div className="absolute inset-0 z-20 flex flex-col justify-between px-12 py-5 sm:px-16 sm:py-8 lg:px-20 lg:py-12">
        <div className="flex items-center gap-2 flex-wrap">
          {SLIDE_MODES.map((m, i) => {
            const label = i === 0 ? (nav.venn_sell_title ?? 'SELL / LANDLORD') : (nav.venn_buy_title ?? 'BUY / RENT');
            const isActive = i === active;
            const Tag = m.external ? 'a' : Link;
            const linkProps = m.external
              ? { href: m.href, target: '_blank', rel: 'noopener noreferrer' }
              : { href: m.href };
            return (
              <Tag
                key={m.key}
                {...(linkProps as any)}
                onClick={(e: React.MouseEvent) => {
                  if (!isActive) { e.preventDefault(); goTo(i); }
                }}
                className="relative flex items-center gap-1.5 px-3 sm:px-4 py-1.5 sm:py-2 rounded-full text-[11px] sm:text-sm font-black uppercase tracking-wider transition-all duration-300 select-none cursor-pointer whitespace-nowrap"
                style={{
                  background: isActive ? mode.accentBg : 'rgba(255,255,255,0.12)',
                  color: isActive ? mode.accentText : 'rgba(255,255,255,0.75)',
                  backdropFilter: 'blur(8px)',
                  border: isActive ? `2px solid ${mode.accentBg}` : '2px solid rgba(255,255,255,0.18)',
                  boxShadow: isActive ? `0 4px 20px ${mode.accentBg}55` : 'none',
                  transform: isActive ? 'scale(1.05)' : 'scale(1)',
                }}
              >
                <span>{SLIDE_MODES[i].emoji}</span>
                <span>{label}</span>
                {isActive && (
                  <span className="absolute -bottom-1 left-1/2 -translate-x-1/2 w-1 h-1 rounded-full bg-white" />
                )}
              </Tag>
            );
          })}
        </div>

        <div className="space-y-2.5 sm:space-y-4 max-w-lg">
          <h1
            className="text-2xl sm:text-4xl lg:text-5xl xl:text-6xl font-black text-white leading-none tracking-tight drop-shadow-lg"
            style={{ textShadow: '0 2px 20px rgba(0,0,0,0.6)' }}
          >
            {LABELS[active].title}
          </h1>
          <p
            className="text-xs sm:text-base text-white/85 leading-relaxed max-w-sm drop-shadow"
            style={{ textShadow: '0 1px 8px rgba(0,0,0,0.8)' }}
          >
            {LABELS[active].sub}
          </p>
          {mode.external ? (
            <a
              href={mode.href}
              target="_blank"
              rel="noopener noreferrer"
              className="inline-flex items-center gap-2 px-4 py-2 sm:px-6 sm:py-3 rounded-xl font-black text-xs sm:text-base transition-all hover:-translate-y-0.5 shadow-lg"
              style={{ background: mode.accentBg, color: mode.accentText, boxShadow: `0 8px 24px ${mode.accentBg}55` }}
            >
              {LABELS[active].btn.replace(/\s*→$/, '')} <ArrowRight size={16} />
            </a>
          ) : (
            <Link
              href={mode.href}
              className="inline-flex items-center gap-2 px-4 py-2 sm:px-6 sm:py-3 rounded-xl font-black text-xs sm:text-base transition-all hover:-translate-y-0.5 shadow-lg"
              style={{ background: mode.accentBg, color: mode.accentText, boxShadow: `0 8px 24px ${mode.accentBg}55` }}
            >
              {LABELS[active].btn.replace(/\s*→$/, '')} <ArrowRight size={16} />
            </Link>
          )}
        </div>
      </div>

      <button
        type="button"
        onClick={() => goTo((active - 1 + SLIDE_MODES.length) % SLIDE_MODES.length)}
        className="absolute left-2 sm:left-3 top-1/2 -translate-y-1/2 z-30 w-8 h-8 sm:w-9 sm:h-9 rounded-full flex items-center justify-center transition-all hover:scale-110 cursor-pointer"
        style={{ background: 'rgba(255,255,255,0.18)', backdropFilter: 'blur(8px)', border: '1px solid rgba(255,255,255,0.22)' }}
        aria-label="Previous slide"
      >
        <ChevronLeft size={18} className="text-white" />
      </button>
      <button
        type="button"
        onClick={() => goTo((active + 1) % SLIDE_MODES.length)}
        className="absolute right-2 sm:right-3 top-1/2 -translate-y-1/2 z-30 w-8 h-8 sm:w-9 sm:h-9 rounded-full flex items-center justify-center transition-all hover:scale-110 cursor-pointer"
        style={{ background: 'rgba(255,255,255,0.18)', backdropFilter: 'blur(8px)', border: '1px solid rgba(255,255,255,0.22)' }}
        aria-label="Next slide"
      >
        <ChevronRight size={18} className="text-white" />
      </button>

      <div className="absolute bottom-4 right-5 z-30 flex items-center gap-1.5">
        {SLIDE_MODES.map((_, i) => (
          <button
            key={i}
            type="button"
            onClick={() => goTo(i)}
            className="rounded-full transition-all duration-300 cursor-pointer"
            style={{
              width: i === active ? '20px' : '6px',
              height: '6px',
              background: i === active ? mode.accentBg : 'rgba(255,255,255,0.4)',
            }}
            aria-label={`Go to slide ${i + 1}`}
          />
        ))}
      </div>

      <div className="absolute bottom-0 left-0 right-0 z-30 h-0.5 bg-white/10">
        <div
          key={active}
          className="h-full rounded-full"
          style={{ background: mode.accentBg, animation: 'heroProgress 5s linear forwards' }}
        />
      </div>

      <style>{`
        @keyframes heroFadeIn  { from { opacity: 0; } to { opacity: 1; } }
        @keyframes heroFadeOut { from { opacity: 1; } to { opacity: 0; } }
        @keyframes heroProgress { from { width: 0%; } to { width: 100%; } }
      `}</style>
    </div>
  );
}

export function HomeHero() {
  const { t } = useLocale();
  const { settings } = usePaymentSettings();
  const ui = t.ui as any;

  return (
    <div className="relative w-full overflow-hidden">
      <div className="relative z-10 w-full max-w-7xl mx-auto px-3 sm:px-6 lg:px-8 pt-6 sm:pt-8">
        <div id="home-discovery" className="scroll-mt-24">
          <HomeDiscovery />
        </div>
      </div>

      {/* Supporting publisher introduction follows the location-first discovery step. */}
      <section className="w-full">
        <HeroSlider />
      </section>

      <div className="relative z-10 w-full max-w-7xl mx-auto px-3 sm:px-6 lg:px-8 pt-8 sm:pt-10 pb-12 flex flex-col gap-10 lg:gap-12">
        {/* ── Trust strip ── */}
        <div className="flex flex-wrap items-center justify-center gap-2 sm:gap-3 text-xs sm:text-sm text-[var(--color-text-secondary)]">
          <span className="flex items-center gap-1.5 px-3 py-1.5 rounded-full hq-surface-subtle font-semibold shadow-xs">
            <Package size={14} className="text-[#1769E0] dark:text-[#38A5FF] shrink-0" />
            <span>{ui.taxonomy_concepts_badge ?? '20k+ Taxonomy Concepts'}</span>
          </span>
          <span className="flex items-center gap-1.5 px-3 py-1.5 rounded-full hq-surface-subtle font-semibold shadow-xs">
            <Shield size={14} className="text-emerald-500 shrink-0" />
            <span>{t.ui.secure_platform_short}</span>
          </span>
          <span className="flex items-center gap-1.5 px-3 py-1.5 rounded-full hq-surface-subtle font-semibold shadow-xs">
            <Globe size={14} className="text-[#1769E0] dark:text-[#38A5FF] shrink-0" />
            <span>{t.ui.four_languages}</span>
          </span>
          <span className="flex items-center gap-1.5 px-3 py-1.5 rounded-full hq-surface-subtle font-semibold shadow-xs">
            <Zap size={14} className="text-cyan-500 shrink-0" />
            <span>{t.ui.fast_and_free}</span>
          </span>
          <span className="flex items-center gap-1.5 px-3 py-1.5 rounded-full hq-surface-subtle font-semibold shadow-xs">
            <Trophy size={14} className="text-amber-500 shrink-0" />
            <span>{t.ui.tier_rewards ?? 'Tier Rewards'}</span>
          </span>
        </div>

        {/* ── Tier System ── */}
        <div className="w-full pt-8 border-t border-yellow-200/60 dark:border-zinc-800">
          <div className="text-center mb-6 sm:mb-8">
            <div className="inline-flex items-center gap-1.5 px-3 py-1 sm:px-4 sm:py-1.5 rounded-full text-[10px] sm:text-xs font-black uppercase tracking-widest border mb-2"
              style={{ background: 'linear-gradient(90deg,#fef08a,#e9d5ff)', borderColor: '#d8b4fe', color: '#7c3aed' }}>
              <Trophy size={13} />{t.ui.dual_tier_system ?? 'Tier System'}
            </div>
            <h2 className="text-2xl sm:text-4xl font-black mb-1.5">
              <span className="tier-gradient-text">{t.ui.dual_tier_system ?? 'Dual Tier System'}</span>
            </h2>
            <p className="text-xs sm:text-base text-zinc-500 dark:text-zinc-400 max-w-xl mx-auto">
              {t.ui.dual_tier_sub ?? 'One account works across all pillars — upgrade publisher or buyer access independently.'}
            </p>
          </div>
          <div className="grid grid-cols-1 md:grid-cols-2 gap-4 lg:gap-6">
            {/* Publisher / Seller & Landlord tiers */}
            <div className="relative surface-dots-soft border border-[var(--color-border)] dark:border-zinc-800 rounded-2xl sm:rounded-3xl p-4 sm:p-6 shadow-md overflow-hidden flex flex-col justify-between">
              <div className="absolute top-0 left-0 right-0 h-1.5 rounded-t-2xl sm:rounded-t-3xl" style={{ background: 'linear-gradient(90deg,#eab308,#f97316,#ea580c)' }} />
              <div>
                <div className="flex items-center gap-3 mb-4">
                  <div className="w-10 h-10 rounded-xl flex items-center justify-center shadow-md shrink-0" style={{ background: 'linear-gradient(135deg,#eab308,#ea580c)' }}>
                    <Store className="w-5 h-5 text-white" />
                  </div>
                  <div className="min-w-0">
                    <h3 className="font-black text-base text-zinc-900 dark:text-white truncate">{t.ui.seller_tiers ?? 'Publisher Tiers (Seller / Landlord)'}</h3>
                    <p className="text-xs text-zinc-400 truncate">{t.ui.list_and_earn ?? 'Lower fees & extra listing slots'}</p>
                  </div>
                </div>
                <div className="space-y-2.5">
                  {[
                    {
                      tier: ui.tier_normal ?? 'Normal',
                      icon: '🥉',
                      req: ui.any_publisher ?? ui.tier_normal_req ?? 'Any publisher',
                      fee: fmtTpl(ui.fee_startup_weekly_tpl ?? '{startup}% startup + {weekly}%/week', {
                        startup: settings.normal_startup_fee,
                        weekly: settings.normal_weekly_increment,
                      }),
                      color: 'from-zinc-100 to-zinc-50 dark:from-zinc-800 dark:to-zinc-800/50 border-zinc-200 dark:border-zinc-700',
                      badge: 'bg-zinc-200 dark:bg-zinc-700 text-zinc-600 dark:text-zinc-300',
                    },
                    {
                      tier: ui.tier_gold ?? 'Gold',
                      icon: '🥇',
                      req: ui.nid_verified_plan ?? 'National ID Verified + Plan',
                      fee: fmtTpl(ui.fee_startup_weekly_tpl ?? '{startup}% startup + {weekly}%/week', {
                        startup: settings.gold_startup_fee,
                        weekly: settings.gold_weekly_increment,
                      }),
                      color: 'from-yellow-50 to-amber-50 dark:from-yellow-900/20 dark:to-amber-900/10 border-yellow-200 dark:border-yellow-800/50',
                      badge: 'bg-yellow-100 dark:bg-yellow-900/40 text-yellow-700 dark:text-yellow-400',
                    },
                    {
                      tier: ui.tier_premium ?? 'Premium',
                      icon: '👑',
                      req: ui.progressive_gold_plan ?? 'Gold → Premium Verified',
                      fee: fmtTpl(ui.fee_startup_weekly_tpl ?? '{startup}% startup + {weekly}%/week', {
                        startup: settings.premium_startup_fee,
                        weekly: settings.premium_weekly_increment,
                      }),
                      color: 'from-purple-50 to-violet-50 dark:from-purple-900/20 dark:to-violet-900/10 border-purple-200 dark:border-purple-800/50',
                      badge: 'bg-purple-100 dark:bg-purple-900/40 text-purple-700 dark:text-purple-400',
                    },
                  ].map(({ tier, icon, req, fee, color, badge }) => (
                    <div key={tier} className={`flex items-center gap-3 p-3 bg-gradient-to-r ${color} rounded-xl border`}>
                      <span className="text-lg shrink-0">{icon}</span>
                      <div className="min-w-0 flex-1">
                        <div className="flex items-center gap-2">
                          <span className={`text-[10px] font-black px-2 py-0.5 rounded-full uppercase ${badge}`}>{tier}</span>
                          <span className="text-xs font-bold text-zinc-700 dark:text-zinc-200 truncate">{req}</span>
                        </div>
                        <p className="text-[11px] text-zinc-500 dark:text-zinc-400 mt-0.5">{fee}</p>
                      </div>
                    </div>
                  ))}
                </div>
              </div>
              <Link href="/seller/product/new" className="mt-4 inline-flex items-center justify-center gap-1.5 px-4 py-2.5 rounded-xl text-xs font-black bg-[#1769E0] hover:bg-[#1055BD] text-white transition-all">
                <span>{ui.open_provider_studio ?? 'Open Provider Studio'}</span>
                <ArrowRight size={13} />
              </Link>
            </div>

            {/* Buyer & Renter access tiers */}
            <div className="relative surface-dots-soft border border-[var(--color-border)] dark:border-zinc-800 rounded-2xl sm:rounded-3xl p-4 sm:p-6 shadow-md overflow-hidden flex flex-col justify-between">
              <div className="absolute top-0 left-0 right-0 h-1.5 rounded-t-2xl sm:rounded-t-3xl" style={{ background: 'linear-gradient(90deg,#a855f7,#6366f1,#3b82f6)' }} />
              <div>
                <div className="flex items-center gap-3 mb-4">
                  <div className="w-10 h-10 rounded-xl flex items-center justify-center shadow-md shrink-0" style={{ background: 'linear-gradient(135deg,#a855f7,#6366f1)' }}>
                    <ShoppingBag className="w-5 h-5 text-white" />
                  </div>
                  <div className="min-w-0">
                    <h3 className="font-black text-base text-zinc-900 dark:text-white truncate">{ui.buyer_tiers ?? 'Buyer & Renter Tiers'}</h3>
                    <p className="text-xs text-zinc-400 truncate">{ui.unlock_access ?? 'Unlock premium listings & priority inquiries'}</p>
                  </div>
                </div>
                <div className="space-y-2.5">
                  {[
                    { tier: ui.tier_normal ?? 'Normal', icon: '🥉', cost: ui.price_free ?? ui.tier_buyer_normal_cost ?? 'Free', access: ui.tier_buyer_normal_access ?? 'Browse public listings & contact normal publishers', color: 'from-zinc-100 to-zinc-50 dark:from-zinc-800 dark:to-zinc-800/50 border-zinc-200 dark:border-zinc-700', badge: 'bg-zinc-200 dark:bg-zinc-700 text-zinc-600 dark:text-zinc-300' },
                    { tier: ui.tier_gold ?? 'Gold', icon: '🥇', cost: `ETB ${settings.buyer_gold_upgrade_price.toLocaleString()}`, access: ui.tier_buyer_gold_access ?? 'Unlock Gold seller listings & priority support', color: 'from-yellow-50 to-amber-50 dark:from-yellow-900/20 dark:to-amber-900/10 border-yellow-200 dark:border-yellow-800/50', badge: 'bg-yellow-100 dark:bg-yellow-900/40 text-yellow-700 dark:text-yellow-400' },
                    { tier: ui.tier_premium ?? 'Premium', icon: '👑', cost: `ETB ${settings.buyer_premium_upgrade_price.toLocaleString()}`, access: ui.tier_buyer_premium_access ?? 'Full access to all listings & specifications', color: 'from-purple-50 to-violet-50 dark:from-purple-900/20 dark:to-violet-900/10 border-purple-200 dark:border-purple-800/50', badge: 'bg-purple-100 dark:bg-purple-900/40 text-purple-700 dark:text-purple-400' },
                  ].map(({ tier, icon, cost, access, color, badge }) => (
                    <div key={tier} className={`flex items-center gap-3 p-3 bg-gradient-to-r ${color} rounded-xl border`}>
                      <span className="text-lg shrink-0">{icon}</span>
                      <div className="min-w-0 flex-1">
                        <div className="flex items-center gap-2">
                          <span className={`text-[10px] font-black px-2 py-0.5 rounded-full uppercase ${badge}`}>{tier}</span>
                          <span className="text-xs font-black text-zinc-700 dark:text-zinc-200">{cost}</span>
                        </div>
                        <p className="text-[11px] text-zinc-600 dark:text-zinc-300 mt-0.5">{access}</p>
                      </div>
                    </div>
                  ))}
                </div>
              </div>
              <Link href="#home-discovery" className="mt-4 inline-flex items-center justify-center gap-1.5 px-4 py-2.5 rounded-xl text-xs font-black bg-purple-600 hover:bg-purple-700 text-white transition-all">
                <span>{ui.home_discovery_hero_cta ?? 'Find nearby'}</span>
                <ArrowRight size={13} />
              </Link>
            </div>
          </div>
        </div>

        {/* ── Referral Promo ── */}
        <div className="w-full pt-8 border-t border-[var(--color-border)] dark:border-zinc-800">
          <div className="relative rounded-3xl overflow-hidden border border-[var(--color-border-strong)] dark:border-[#1769E0]/30 shadow-lg surface-dots-hero">
            <div className="absolute inset-0 bg-gradient-to-br from-[#fef6d8]/75 via-[#eef5ff]/75 to-[#f7ecfd]/75 dark:from-[#161028]/75 dark:via-[#0b1f3b]/75 dark:to-[#082428]/75" />
            <div className="relative z-10 px-6 py-8 lg:px-10 lg:py-10 flex flex-col lg:flex-row items-center gap-8">
              <div className="flex-1 text-center lg:text-left space-y-3">
                <div className="inline-flex items-center gap-2 px-3 py-1 rounded-full text-xs font-black uppercase tracking-widest bg-[#EAF3FF] dark:bg-[#1769E0]/20 text-[#1769E0] dark:text-[#38A5FF] border border-[#1769E0]/30">
                  <Gift size={12} /> {ui.referral_promo_badge ?? 'Invite & Earn'}
                </div>
                <h2 className="text-2xl lg:text-3xl font-black text-zinc-900 dark:text-white leading-tight">
                  {ui.referral_promo_title ?? 'Invite friends.'}{' '}
                  <span className="text-[#1769E0]">{fmtTpl(ui.referral_earn_forever_tpl ?? 'Earn {rate}% forever.', { rate: settings.referral_commission_rate })}</span>
                </h2>
                <p className="text-sm text-zinc-500 dark:text-zinc-400 max-w-lg mx-auto lg:mx-0">
                  {fmtTpl(ui.referral_desc_tpl ?? ui.referral_promo_desc, { rate: settings.referral_commission_rate })}
                </p>
                <div className="flex flex-wrap justify-center lg:justify-start gap-2.5 pt-1">
                  <Link href="/auth?tab=register" className="inline-flex items-center gap-2 bg-[#1769E0] hover:bg-[#1055BD] text-white font-black text-xs sm:text-sm px-5 py-2.5 rounded-xl transition-all shadow-md">
                    <Users size={15} /> {ui.create_single_account ?? 'Create Single HUNTIQ Account'}
                  </Link>
                  <Link href="/seller/dashboard" className="inline-flex items-center gap-2 bg-white dark:bg-zinc-800 text-zinc-700 dark:text-zinc-200 font-bold text-xs sm:text-sm px-5 py-2.5 rounded-xl border border-zinc-200 dark:border-zinc-700">
                    {ui.referral_cta_dashboard ?? 'View My Referrals'} <ArrowRight size={13} />
                  </Link>
                </div>
              </div>
              <div className="shrink-0 grid grid-cols-2 gap-2.5 w-full max-w-xs">
                {[
                  { icon: <Wallet size={18} />, value: `${settings.referral_commission_rate}%`, label: ui.stat_commission ?? 'Commission', color: 'text-orange-600' },
                  { icon: <Users size={18} />, value: '∞', label: ui.stat_invites ?? 'Invites', color: 'text-blue-600' },
                  { icon: <Gift size={18} />, value: `ETB ${settings.min_referral_withdrawal}+`, label: ui.stat_min_payout ?? 'Min. Payout', color: 'text-green-600' },
                  { icon: <CheckCircle2 size={18} />, value: '1×', label: ui.stat_unified_account ?? 'Unified Account', color: 'text-purple-600' },
                ].map(({ icon, value, label, color }) => (
                  <div key={label} className="flex flex-col items-center gap-1 p-3.5 rounded-2xl border border-zinc-200/80 dark:border-zinc-800 bg-white/80 dark:bg-zinc-900/80 text-center">
                    <span className={color}>{icon}</span>
                    <span className={`text-lg font-black leading-none ${color}`}>{value}</span>
                    <span className="text-[10px] font-bold text-zinc-400">{label}</span>
                  </div>
                ))}
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}
