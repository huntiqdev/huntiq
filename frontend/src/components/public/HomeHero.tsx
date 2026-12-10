'use client';

/**
 * HomeHero — the full home page body
 * ────────────────────────────────────
 * Layout (top → bottom):
 *   1. HomeBannerHero  — full-bleed banner + docked location search bar
 *                        → submits directly to /products (one step)
 *   2. Trust strip     — 5 quality-signal badges
 *   3. How it works    — 3-step explainer (new, was missing)
 *   4. Tier cards      — collapsed by default, expandable
 *   5. Referral promo  — invite & earn (at bottom, for returning users)
 */

import { useState } from 'react';
import Link from 'next/link';
import {
  ShoppingBag, Store, Shield, Zap, Globe, Trophy, Package,
  ArrowRight, Gift, Users, Wallet, CheckCircle2, ChevronDown,
  MapPin, Search, Handshake,
} from 'lucide-react';
import { useLocale } from '@/hooks/useLocale';
import { usePaymentSettings } from '@/hooks/usePaymentSettings';
import { fmtTpl } from '@/lib/i18n';
import { HomeBannerHero } from '@/components/public/HomeBannerHero';

export function HomeHero() {
  const { t } = useLocale();
  const { settings } = usePaymentSettings();
  const ui = t.ui as any;

  const [tierOpen, setTierOpen] = useState(false);

  return (
    <div className="relative w-full overflow-hidden">

      {/* 1 ── Banner + docked discovery bar (location → listings in one step) */}
      <HomeBannerHero />

      <div className="relative z-10 w-full max-w-7xl mx-auto px-3 sm:px-6 lg:px-8 pt-8 sm:pt-10 pb-12 flex flex-col gap-10 lg:gap-12">

        {/* 2 ── Trust strip */}
        <div className="flex flex-wrap items-center justify-center gap-2 sm:gap-3 text-xs sm:text-sm text-[var(--color-text-secondary)]">
          {[
            { icon: <Package   size={14} className="text-[#1769E0] dark:text-[#38A5FF]" />, label: ui.taxonomy_concepts_badge ?? '20k+ Categories' },
            { icon: <Shield    size={14} className="text-emerald-500" />,                   label: t.ui.secure_platform_short },
            { icon: <Globe     size={14} className="text-[#1769E0] dark:text-[#38A5FF]" />, label: t.ui.four_languages },
            { icon: <Zap       size={14} className="text-cyan-500" />,                      label: t.ui.fast_and_free },
            { icon: <Trophy    size={14} className="text-amber-500" />,                     label: t.ui.tier_rewards ?? 'Tier Rewards' },
          ].map(({ icon, label }) => (
            <span key={String(label)} className="flex items-center gap-1.5 px-3 py-1.5 rounded-full hq-surface-subtle font-semibold shadow-xs">
              {icon}<span>{label}</span>
            </span>
          ))}
        </div>

        {/* 3 ── How it works */}
        <div className="w-full pt-8 border-t border-zinc-200/60 dark:border-zinc-800">
          <h2 className="text-xl sm:text-2xl font-black text-center mb-6 text-zinc-900 dark:text-white">
            {ui.how_it_works_title ?? 'How it works'}
          </h2>
          <div className="grid grid-cols-1 sm:grid-cols-3 gap-4 lg:gap-6">
            {[
              {
                step: '1',
                icon: <MapPin size={22} className="text-[#1769E0]" />,
                title: ui.hiw_step1_title ?? 'Pick your location',
                desc:  ui.hiw_step1_desc  ?? 'Type a city, region, or subcity. GPS detects your location instantly.',
              },
              {
                step: '2',
                icon: <Search size={22} className="text-emerald-500" />,
                title: ui.hiw_step2_title ?? 'Browse listings',
                desc:  ui.hiw_step2_desc  ?? 'See everything for sale, rent, or service in that area — no account needed.',
              },
              {
                step: '3',
                icon: <Handshake size={22} className="text-amber-500" />,
                title: ui.hiw_step3_title ?? 'Contact & deal',
                desc:  ui.hiw_step3_desc  ?? 'Contact sellers directly. No middlemen, no hidden fees.',
              },
            ].map(({ step, icon, title, desc }) => (
              <div key={step} className="relative flex flex-col items-center text-center p-5 rounded-2xl border border-zinc-200/70 dark:border-zinc-800 bg-white dark:bg-zinc-900 shadow-sm">
                <div className="w-11 h-11 rounded-2xl flex items-center justify-center mb-3 bg-zinc-50 dark:bg-zinc-800 shadow-sm">
                  {icon}
                </div>
                <span className="absolute top-3 right-4 text-[10px] font-black text-zinc-300 dark:text-zinc-700">
                  {step}/3
                </span>
                <h3 className="font-black text-sm text-zinc-900 dark:text-white mb-1">{title}</h3>
                <p className="text-xs text-zinc-500 dark:text-zinc-400 leading-relaxed">{desc}</p>
              </div>
            ))}
          </div>
        </div>

        {/* 4 ── Tier cards — collapsed by default */}
        <div className="w-full pt-8 border-t border-yellow-200/60 dark:border-zinc-800">
          <button
            type="button"
            onClick={() => setTierOpen(o => !o)}
            className="w-full flex items-center justify-between gap-3 group"
          >
            <div className="flex items-center gap-2.5">
              <div className="inline-flex items-center gap-1.5 px-3 py-1 rounded-full text-[10px] sm:text-xs font-black uppercase tracking-widest border"
                style={{ background: 'linear-gradient(90deg,#fef08a,#e9d5ff)', borderColor: '#d8b4fe', color: '#7c3aed' }}>
                <Trophy size={12} /> {ui.tier_section_title ?? 'Seller & Buyer plans'}
              </div>
              <span className="text-sm font-bold text-zinc-500 dark:text-zinc-400 group-hover:text-[#1769E0] transition-colors hidden sm:inline">
                {ui.tier_section_toggle ?? 'See how tiers work'}
              </span>
            </div>
            <ChevronDown size={18} className={`text-zinc-400 transition-transform duration-200 ${tierOpen ? 'rotate-180' : ''}`} />
          </button>

          {tierOpen && (
            <div className="mt-5 grid grid-cols-1 md:grid-cols-2 gap-4 lg:gap-6">

              {/* Publisher tiers */}
              <div className="relative surface-dots-soft border border-[var(--color-border)] dark:border-zinc-800 rounded-2xl sm:rounded-3xl p-4 sm:p-6 shadow-md overflow-hidden flex flex-col justify-between">
                <div className="absolute top-0 left-0 right-0 h-1.5 rounded-t-2xl sm:rounded-t-3xl" style={{ background: 'linear-gradient(90deg,#eab308,#f97316,#ea580c)' }} />
                <div>
                  <div className="flex items-center gap-3 mb-4">
                    <div className="w-10 h-10 rounded-xl flex items-center justify-center shadow-md shrink-0" style={{ background: 'linear-gradient(135deg,#eab308,#ea580c)' }}>
                      <Store className="w-5 h-5 text-white" />
                    </div>
                    <div className="min-w-0">
                      <h3 className="font-black text-base text-zinc-900 dark:text-white truncate">{t.ui.seller_tiers ?? 'Publisher Tiers'}</h3>
                      <p className="text-xs text-zinc-400 truncate">{t.ui.list_and_earn ?? 'Lower fees & extra listing slots'}</p>
                    </div>
                  </div>
                  <div className="space-y-2.5">
                    {([
                      { tier: ui.tier_normal ?? 'Normal',  icon: '🥉', req: ui.any_publisher ?? 'Any publisher',           fee: fmtTpl(ui.fee_startup_weekly_tpl ?? '{startup}% startup + {weekly}%/week', { startup: settings.normal_startup_fee,  weekly: settings.normal_weekly_increment  }), color: 'from-zinc-100 to-zinc-50 dark:from-zinc-800 dark:to-zinc-800/50 border-zinc-200 dark:border-zinc-700',          badge: 'bg-zinc-200 dark:bg-zinc-700 text-zinc-600 dark:text-zinc-300' },
                      { tier: ui.tier_gold    ?? 'Gold',   icon: '🥇', req: ui.nid_verified_plan ?? 'National ID + Plan',  fee: fmtTpl(ui.fee_startup_weekly_tpl ?? '{startup}% startup + {weekly}%/week', { startup: settings.gold_startup_fee,    weekly: settings.gold_weekly_increment    }), color: 'from-yellow-50 to-amber-50 dark:from-yellow-900/20 dark:to-amber-900/10 border-yellow-200 dark:border-yellow-800/50',  badge: 'bg-yellow-100 dark:bg-yellow-900/40 text-yellow-700 dark:text-yellow-400' },
                      { tier: ui.tier_premium ?? 'Premium',icon: '👑', req: ui.progressive_gold_plan ?? 'Gold → Premium', fee: fmtTpl(ui.fee_startup_weekly_tpl ?? '{startup}% startup + {weekly}%/week', { startup: settings.premium_startup_fee,  weekly: settings.premium_weekly_increment }), color: 'from-purple-50 to-violet-50 dark:from-purple-900/20 dark:to-violet-900/10 border-purple-200 dark:border-purple-800/50', badge: 'bg-purple-100 dark:bg-purple-900/40 text-purple-700 dark:text-purple-400' },
                    ] as const).map(({ tier, icon, req, fee, color, badge }) => (
                      <div key={tier} className={`flex items-center gap-3 p-3 bg-gradient-to-r ${color} rounded-xl border`}>
                        <span className="text-lg shrink-0">{icon}</span>
                        <div className="min-w-0 flex-1">
                          <div className="flex items-center gap-2 flex-wrap">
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
                  {ui.open_provider_studio ?? 'Open Provider Studio'} <ArrowRight size={13} />
                </Link>
              </div>

              {/* Buyer tiers */}
              <div className="relative surface-dots-soft border border-[var(--color-border)] dark:border-zinc-800 rounded-2xl sm:rounded-3xl p-4 sm:p-6 shadow-md overflow-hidden flex flex-col justify-between">
                <div className="absolute top-0 left-0 right-0 h-1.5 rounded-t-2xl sm:rounded-t-3xl" style={{ background: 'linear-gradient(90deg,#a855f7,#6366f1,#3b82f6)' }} />
                <div>
                  <div className="flex items-center gap-3 mb-4">
                    <div className="w-10 h-10 rounded-xl flex items-center justify-center shadow-md shrink-0" style={{ background: 'linear-gradient(135deg,#a855f7,#6366f1)' }}>
                      <ShoppingBag className="w-5 h-5 text-white" />
                    </div>
                    <div className="min-w-0">
                      <h3 className="font-black text-base text-zinc-900 dark:text-white truncate">{ui.buyer_tiers ?? 'Buyer & Renter Tiers'}</h3>
                      <p className="text-xs text-zinc-400 truncate">{ui.unlock_access ?? 'Unlock premium listings'}</p>
                    </div>
                  </div>
                  <div className="space-y-2.5">
                    {([
                      { tier: ui.tier_normal  ?? 'Normal',  icon: '🥉', cost: ui.price_free ?? 'Free',                                       access: ui.tier_buyer_normal_access  ?? 'Browse public listings',       color: 'from-zinc-100 to-zinc-50 dark:from-zinc-800 dark:to-zinc-800/50 border-zinc-200 dark:border-zinc-700',          badge: 'bg-zinc-200 dark:bg-zinc-700 text-zinc-600 dark:text-zinc-300' },
                      { tier: ui.tier_gold    ?? 'Gold',    icon: '🥇', cost: `ETB ${settings.buyer_gold_upgrade_price.toLocaleString()}`,    access: ui.tier_buyer_gold_access    ?? 'Unlock Gold listings',         color: 'from-yellow-50 to-amber-50 dark:from-yellow-900/20 dark:to-amber-900/10 border-yellow-200 dark:border-yellow-800/50',  badge: 'bg-yellow-100 dark:bg-yellow-900/40 text-yellow-700 dark:text-yellow-400' },
                      { tier: ui.tier_premium ?? 'Premium', icon: '👑', cost: `ETB ${settings.buyer_premium_upgrade_price.toLocaleString()}`, access: ui.tier_buyer_premium_access ?? 'Full access to all listings',   color: 'from-purple-50 to-violet-50 dark:from-purple-900/20 dark:to-violet-900/10 border-purple-200 dark:border-purple-800/50', badge: 'bg-purple-100 dark:bg-purple-900/40 text-purple-700 dark:text-purple-400' },
                    ] as const).map(({ tier, icon, cost, access, color, badge }) => (
                      <div key={tier} className={`flex items-center gap-3 p-3 bg-gradient-to-r ${color} rounded-xl border`}>
                        <span className="text-lg shrink-0">{icon}</span>
                        <div className="min-w-0 flex-1">
                          <div className="flex items-center gap-2 flex-wrap">
                            <span className={`text-[10px] font-black px-2 py-0.5 rounded-full uppercase ${badge}`}>{tier}</span>
                            <span className="text-xs font-black text-zinc-700 dark:text-zinc-200">{cost}</span>
                          </div>
                          <p className="text-[11px] text-zinc-600 dark:text-zinc-300 mt-0.5">{access}</p>
                        </div>
                      </div>
                    ))}
                  </div>
                </div>
                <Link href="/products" className="mt-4 inline-flex items-center justify-center gap-1.5 px-4 py-2.5 rounded-xl text-xs font-black bg-purple-600 hover:bg-purple-700 text-white transition-all">
                  {ui.home_discovery_hero_cta ?? 'Find nearby'} <ArrowRight size={13} />
                </Link>
              </div>

            </div>
          )}
        </div>

        {/* 5 ── Referral promo */}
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
                    <Users size={15} /> {ui.create_single_account ?? 'Create Account'}
                  </Link>
                  <Link href="/seller/dashboard" className="inline-flex items-center gap-2 bg-white dark:bg-zinc-800 text-zinc-700 dark:text-zinc-200 font-bold text-xs sm:text-sm px-5 py-2.5 rounded-xl border border-zinc-200 dark:border-zinc-700">
                    {ui.referral_cta_dashboard ?? 'View My Referrals'} <ArrowRight size={13} />
                  </Link>
                </div>
              </div>
              <div className="shrink-0 grid grid-cols-2 gap-2.5 w-full max-w-xs">
                {([
                  { icon: <Wallet size={18} />, value: `${settings.referral_commission_rate}%`, label: ui.stat_commission ?? 'Commission', color: 'text-orange-600' },
                  { icon: <Users  size={18} />, value: '∞',                                     label: ui.stat_invites    ?? 'Invites',     color: 'text-blue-600'   },
                  { icon: <Gift   size={18} />, value: `ETB ${settings.min_referral_withdrawal}+`, label: ui.stat_min_payout ?? 'Min. Payout', color: 'text-green-600' },
                  { icon: <CheckCircle2 size={18} />, value: '1×',                               label: ui.stat_unified_account ?? 'Unified Account', color: 'text-purple-600' },
                ] as const).map(({ icon, value, label, color }) => (
                  <div key={String(label)} className="flex flex-col items-center gap-1 p-3.5 rounded-2xl border border-zinc-200/80 dark:border-zinc-800 bg-white/80 dark:bg-zinc-900/80 text-center">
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
