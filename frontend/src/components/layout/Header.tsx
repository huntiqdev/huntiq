'use client';

import Link from 'next/link';
import { useState, useEffect, Suspense } from 'react';
import { usePathname, useSearchParams } from 'next/navigation';
import { useLocale } from '@/hooks/useLocale';
import { useAuth } from '@/context/AuthContext';
import { useTheme } from '@/context/ThemeContext';
import { SearchBar } from '@/components/public/SearchBar';
import { UserAccountMenu } from '@/components/layout/UserAccountMenu';
import {
  Globe,
  Moon,
  Sun,
  ShoppingBag,
  ChevronDown,
  HelpCircle,
  X,
  ChevronRight,
  Shield,
  Zap,
  ImageIcon,
  MapPin,
  Layers,
  Home,
} from 'lucide-react';
import { HuntiqLogo } from '@/components/ui/HuntiqLogo';

// ── Help panel modal ─────────────────────────────────────────────────────────
function HelpPanel({ onClose }: { onClose: () => void }) {
  const { t } = useLocale();
  const h = t.sellerHelp ?? {};
  const [openFaq, setOpenFaq] = useState<number | null>(null);

  const steps = [
    { icon: ShoppingBag, title: h.step1Title ?? 'Register & Login',  desc: h.step1Desc  ?? 'Create your account and log in.' },
    { icon: ImageIcon,   title: h.step2Title ?? 'Add Images',        desc: h.step2Desc  ?? 'Upload 2–4 clear photos.' },
    { icon: MapPin,      title: h.step3Title ?? 'Set Location',      desc: h.step3Desc  ?? 'Select your region and area.' },
    { icon: Zap,         title: h.step4Title ?? 'Wait for Approval', desc: h.step4Desc  ?? 'Admin reviews and publishes.' },
  ];

  const faqs = [
    { q: h.faq1q, a: h.faq1a },
    { q: h.faq2q, a: h.faq2a },
    { q: h.faq3q, a: h.faq3a },
    { q: h.faq4q, a: h.faq4a },
    { q: h.faq5q, a: h.faq5a },
  ].filter(f => f.q);

  return (
    <div className="fixed inset-0 z-[60] flex items-end sm:items-center justify-center p-0 sm:p-4 animate-fade-in">
      <div className="absolute inset-0 bg-slate-950/60 backdrop-blur-sm" onClick={onClose} />
      <div className="relative z-10 w-full sm:max-w-md bg-white dark:bg-[#0E1B33] rounded-t-3xl sm:rounded-3xl shadow-2xl border border-slate-200 dark:border-slate-800 max-h-[88vh] flex flex-col">

        {/* Header */}
        <div className="flex items-center justify-between px-5 py-4 border-b border-slate-100 dark:border-slate-800 shrink-0">
          <div className="flex items-center gap-2.5">
            <div className="w-8 h-8 rounded-xl bg-[#1769E0]/10 flex items-center justify-center">
              <HelpCircle size={16} className="text-[#1769E0]" />
            </div>
            <div>
              <p className="font-black text-sm text-slate-900 dark:text-white">{h.title ?? 'Help Center'}</p>
              <p className="text-[10px] text-slate-500 dark:text-slate-400">{h.subtitle ?? 'How to use HUNTIQ'}</p>
            </div>
          </div>
          <button
            onClick={onClose}
            className="p-2 rounded-xl text-slate-400 hover:text-slate-600 dark:hover:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-800 transition-colors"
          >
            <X size={16} />
          </button>
        </div>

        <div className="overflow-y-auto flex-1 px-5 py-4 space-y-5 admin-scrollbar">

          {/* How it works */}
          <div>
            <p className="text-[10px] font-black uppercase tracking-widest text-slate-400 dark:text-slate-500 mb-3">
              {h.howItWorks ?? 'How It Works'}
            </p>
            <div className="grid grid-cols-2 gap-2">
              {steps.map(({ icon: Icon, title, desc }, i) => (
                <div key={i} className="bg-slate-50 dark:bg-slate-800/60 rounded-2xl p-3 space-y-1.5 border border-slate-100 dark:border-slate-800">
                  <div className="flex items-center gap-2">
                    <div className="w-6 h-6 rounded-lg bg-[#EAF3FF] dark:bg-[#1769E0]/20 flex items-center justify-center">
                      <Icon size={12} className="text-[#1769E0]" />
                    </div>
                    <span className="text-[10px] font-black text-[#1769E0]">0{i + 1}</span>
                  </div>
                  <p className="text-xs font-bold text-slate-800 dark:text-slate-200 leading-tight">{title}</p>
                  <p className="text-[10px] text-slate-500 dark:text-slate-400 leading-relaxed">{desc}</p>
                </div>
              ))}
            </div>
          </div>

          {/* Image rules */}
          <div className="bg-[#EAF3FF] dark:bg-[#1769E0]/15 border border-[#1769E0]/30 rounded-2xl p-3.5 space-y-3">
            <div>
              <div className="flex items-center gap-2 mb-2">
                <ImageIcon size={13} className="text-[#1769E0]" />
                <p className="text-[10px] font-black uppercase tracking-widest text-[#1055BD] dark:text-[#38A5FF]">
                  {h.imageRules ?? 'Image Rules'}
                </p>
              </div>
              <ul className="space-y-1">
                {[
                  h.imageRule1 ?? 'Min 2 images required, max 4.',
                  h.imageRule2 ?? 'Use clear, well-lit photos.',
                  h.imageRule3 ?? 'Products need 2+ images to be approved.',
                ].map((r, i) => (
                  <li key={i} className="flex items-start gap-2 text-xs text-slate-800 dark:text-slate-200">
                    <Shield size={11} className="text-[#1769E0] mt-0.5 shrink-0" />
                    {r}
                  </li>
                ))}
              </ul>
            </div>

            {/* Pro Tips */}
            {h.tip1 && (
              <div className="pt-2 border-t border-[#1769E0]/20">
                <p className="text-[10px] font-black uppercase tracking-widest text-[#1055BD] dark:text-[#38A5FF] mb-1.5">
                  {h.tips ?? 'Pro Tips'}
                </p>
                <ul className="space-y-1">
                  {[h.tip1, h.tip2, h.tip3, h.tip4].filter(Boolean).map((tip, i) => (
                    <li key={i} className="flex items-start gap-2 text-xs text-slate-700 dark:text-slate-300">
                      <span className="text-[#1769E0] text-[10px] font-bold mt-0.5">•</span>
                      {tip}
                    </li>
                  ))}
                </ul>
              </div>
            )}
          </div>

          {/* FAQ */}
          {faqs.length > 0 && (
            <div>
              <p className="text-[10px] font-black uppercase tracking-widest text-slate-400 dark:text-slate-500 mb-3">
                {h.faq ?? 'FAQ'}
              </p>
              <div className="space-y-1.5">
                {faqs.map((faq, i) => (
                  <div key={i} className="border border-slate-200 dark:border-slate-800 rounded-xl overflow-hidden">
                    <button
                      onClick={() => setOpenFaq(openFaq === i ? null : i)}
                      className="w-full flex items-center justify-between px-3.5 py-2.5 text-left hover:bg-slate-50 dark:hover:bg-slate-800/50 transition-colors"
                    >
                      <span className="text-xs font-semibold text-slate-800 dark:text-slate-200 pr-2">{faq.q}</span>
                      <ChevronRight size={13} className={`text-slate-400 shrink-0 transition-transform ${openFaq === i ? 'rotate-90' : ''}`} />
                    </button>
                    {openFaq === i && (
                      <div className="px-3.5 pb-3 pt-2 text-xs text-slate-600 dark:text-slate-400 border-t border-slate-100 dark:border-slate-800">
                        {faq.a}
                      </div>
                    )}
                  </div>
                ))}
              </div>
            </div>
          )}
        </div>
      </div>
    </div>
  );
}

// ── Compact locale codes & full labels are loaded from i18n JSON (languages_short / languages).
//    Never hard-coded: single source of truth is src/lib/language/*.json ─────────

// ── Header ───────────────────────────────────────────────────────────────────
export function Header() {
  const { t, locale, setLocale, locales, localeLabels } = useLocale();
  const { resolvedTheme, toggleTheme } = useTheme();
  const [langOpen, setLangOpen] = useState(false);
  const [helpOpen, setHelpOpen] = useState(false);

  // i18n-driven compact codes (EN / አማ / ORO / ትግ) — from languages_short in the JSON files
  const shortLabel = (l: string) =>
    ((t as any)?.languages_short as Record<string, string>)?.[l] ?? l.toUpperCase().slice(0, 3);
  const changeLanguageLabel = ((t.nav as any)?.change_language as string) ?? 'Change Language';
  const [mounted, setMounted] = useState(false);

  useEffect(() => {
    setMounted(true);
  }, []);

  // Close lang dropdown on outside click
  useEffect(() => {
    if (!langOpen) return;
    const id = setTimeout(() => {
      const close = () => setLangOpen(false);
      document.addEventListener('click', close, { once: true });
    }, 0);
    return () => clearTimeout(id);
  }, [langOpen]);

  const isDark = mounted && resolvedTheme === 'dark';
  const homeLabel = (t.nav as any)?.home ?? t.footer?.home ?? 'Home';

  return (
    <>
      {helpOpen && <HelpPanel onClose={() => setHelpOpen(false)} />}

      <header className="hq-site-header fixed top-0 left-0 right-0 z-50 w-full border-b backdrop-blur-xl border-[var(--color-border)] shadow-sm transition-colors">
        
        {/* ── MOBILE FIXED MULTI-LAYER HEADER (md:hidden) ────────────────── */}
        <div className="md:hidden flex flex-col">
          {/* Layer 1: Logo, Home, Login/Profile, Language Toggle, Theme Toggle */}
          <div className="hq-site-header-sub px-3 min-h-[52px] py-1 flex items-center justify-between gap-1.5 border-b border-[var(--color-border)]">
            {/* Left: Logo & Home */}
            <div className="flex items-center gap-1.5 shrink-0">
              <HuntiqLogo
                size="header"
                showText
                subtitle={(t.nav as any)?.marketplace ?? 'Marketplace'}
                href="/"
                priority
              />
              <Link
                href="/"
                className="p-1 px-2 rounded-lg text-slate-800 dark:text-slate-100 hover:text-[#1769E0] dark:hover:text-[#38A5FF] bg-white/90 dark:bg-slate-800/90 hover:bg-white dark:hover:bg-slate-700 border border-slate-300/80 dark:border-slate-700/80 shadow-2xs transition-colors flex items-center gap-1 font-bold text-xs shrink-0"
                aria-label={homeLabel}
              >
                <Home size={15} className="text-[#1769E0] dark:text-[#38A5FF]" />
                <span className="text-[10px] font-extrabold uppercase tracking-wider">{homeLabel}</span>
              </Link>
            </div>

            {/* Right: Login/Profile, Language, Theme */}
            <div className="flex items-center gap-1 shrink-0">
              <UserAccountMenu />

              {/* Language Selector — compact 2-3 char code from i18n (EN / አማ / ORO / ትግ) */}
              <div className="relative">
                <button
                  type="button"
                  onClick={() => setLangOpen(v => !v)}
                  className="flex items-center gap-1 text-slate-800 dark:text-slate-100 hover:text-[#1769E0] dark:hover:text-[#38A5FF] font-black uppercase text-[10px] py-1 px-2 rounded-lg bg-white/90 dark:bg-slate-800/90 hover:bg-white dark:hover:bg-slate-700 border border-slate-300/80 dark:border-slate-700/80 shadow-2xs cursor-pointer shrink-0 transition-colors"
                  aria-label={changeLanguageLabel}
                >
                  <Globe size={12} className="text-[#1769E0] dark:text-[#38A5FF] shrink-0" />
                  <span className="font-extrabold">{shortLabel(locale)}</span>
                  <ChevronDown size={8} className={`transition-transform duration-200 shrink-0 ${langOpen ? 'rotate-180' : ''}`} />
                </button>
                {langOpen && (
                  <div className="absolute right-0 mt-1 w-40 rounded-xl border shadow-2xl z-50 overflow-hidden bg-white dark:bg-[#0E1B33] border-slate-200 dark:border-slate-800">
                    <div className="px-3 py-1.5 border-b border-zinc-100 dark:border-zinc-800/80">
                      <p className="text-[9px] font-black uppercase tracking-widest text-zinc-400">{changeLanguageLabel}</p>
                    </div>
                    {locales.map((l: string) => (
                      <button
                        key={l}
                        onClick={() => { setLocale(l); setLangOpen(false); }}
                        className={`w-full text-left px-3 py-1.5 text-xs font-bold hover:bg-[#1769E0] hover:text-white transition-colors flex items-center justify-between cursor-pointer ${
                          locale === l ? 'text-[#1769E0] dark:text-[#38A5FF]' : 'text-slate-700 dark:text-slate-300'
                        }`}
                      >
                        <span className="flex items-center gap-1.5">
                          <span className="font-mono text-[9px] font-black text-zinc-400 uppercase">{shortLabel(l)}</span>
                          {localeLabels[l] ?? l}
                        </span>
                        {locale === l && <span className="w-1.5 h-1.5 rounded-full bg-[#1769E0] inline-block" />}
                      </button>
                    ))}
                  </div>
                )}
              </div>

              {/* Theme Toggle (Sun / Moon) */}
              <button
                type="button"
                onClick={toggleTheme}
                className="p-1.5 rounded-lg text-slate-800 dark:text-slate-100 hover:text-[#1769E0] dark:hover:text-[#38A5FF] bg-white/90 dark:bg-slate-800/90 hover:bg-white dark:hover:bg-slate-700 border border-slate-300/80 dark:border-slate-700/80 shadow-2xs transition-colors flex items-center justify-center cursor-pointer shrink-0"
                aria-label="Toggle dark mode"
              >
                {mounted ? (isDark ? <Sun size={13} className="text-amber-400" /> : <Moon size={13} className="text-slate-600" />) : <span className="w-3.5 h-3.5 block" />}
              </button>
            </div>
          </div>

          {/* Layer 2: Full-Width Search Bar */}
          <div className="px-3 pt-1.5 pb-2 bg-transparent border-t border-[var(--color-border)]">
            <SearchBar />
          </div>
        </div>

        {/* ── DESKTOP HEADER (hidden md:block — preserves large screen UX) ── */}
        <div className="hidden md:block">
          {/* Top Utility Row */}
          <div className="hq-site-header-sub border-b border-[var(--color-border)] text-[11px] text-[var(--color-text-secondary)]">
            <div className="max-w-[1520px] mx-auto px-6 lg:px-8 h-7 flex items-center justify-between">
              <div className="flex items-center gap-1.5 text-[11px] font-semibold text-emerald-600 dark:text-emerald-400 truncate">
                <Shield size={11} className="text-[#16A36A] shrink-0" />
                <span className="truncate">{(t.nav as any)?.verified_ethiopian_listings ?? 'Verified Marketplace • 100% Ethiopian Listings'}</span>
              </div>

              <div className="flex items-center gap-2.5 shrink-0 ml-2">
                {/* Language Selector */}
                <div className="relative">
                  <button
                    type="button"
                    onClick={() => setLangOpen(v => !v)}
                    className="flex items-center gap-1 hover:text-[#1769E0] transition-colors font-bold uppercase tracking-wider text-[10px] py-0.5 px-2 rounded-md bg-white/90 dark:bg-slate-800/90 border border-slate-300/80 dark:border-slate-700/80 shadow-2xs cursor-pointer"
                    aria-label={changeLanguageLabel}
                  >
                    <Globe size={11} className="text-[#1769E0]" />
                    <span>{shortLabel(locale)}</span>
                    <ChevronDown size={9} className={`transition-transform ${langOpen ? 'rotate-180' : ''}`} />
                  </button>
                  {langOpen && (
                    <div className="absolute right-0 mt-1 w-40 rounded-xl border shadow-2xl z-50 overflow-hidden bg-white dark:bg-[#0E1B33] border-slate-200 dark:border-slate-800">
                      <div className="px-3 py-1.5 border-b border-zinc-100 dark:border-zinc-800/80">
                        <p className="text-[9px] font-black uppercase tracking-widest text-zinc-400">{changeLanguageLabel}</p>
                      </div>
                      {locales.map((l: string) => (
                        <button
                          key={l}
                          onClick={() => { setLocale(l); setLangOpen(false); }}
                          className={`w-full text-left px-3 py-1.5 text-xs font-bold hover:bg-[#1769E0] hover:text-white transition-colors flex items-center justify-between cursor-pointer ${
                            locale === l ? 'text-[#1769E0] dark:text-[#38A5FF]' : 'text-slate-700 dark:text-slate-300'
                          }`}
                        >
                          <span className="flex items-center gap-1.5">
                            <span className="font-mono text-[9px] font-black text-zinc-400 uppercase">{shortLabel(l)}</span>
                            {localeLabels[l] ?? l}
                          </span>
                          {locale === l && <span className="w-1.5 h-1.5 rounded-full bg-[#1769E0] inline-block" />}
                        </button>
                      ))}
                    </div>
                  )}
                </div>

                {/* Theme Changer */}
                <button
                  type="button"
                  onClick={toggleTheme}
                  className="p-1 rounded-md hover:text-[#1769E0] transition-colors flex items-center justify-center text-slate-500 hover:bg-slate-200/50 dark:hover:bg-slate-800/50 cursor-pointer"
                  aria-label="Toggle dark mode"
                >
                  {mounted ? (isDark ? <Sun size={12} className="text-amber-400" /> : <Moon size={12} className="text-slate-600" />) : <span className="w-3 h-3 block" />}
                </button>
              </div>
            </div>
          </div>

          {/* Main Header Row */}
          <div className="max-w-[1520px] mx-auto px-6 lg:px-8 min-h-[60px] py-2 flex items-center gap-4 bg-transparent">
            {/* Logo */}
            <HuntiqLogo
              size="header"
              showText
              subtitle={(t.nav as any)?.marketplace ?? 'Marketplace'}
              href="/"
              priority
            />

            {/* Desktop Home Link */}
            <Link
              href="/"
              className="hidden lg:flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-slate-800 dark:text-slate-100 hover:text-[#1769E0] dark:hover:text-[#38A5FF] bg-white/90 dark:bg-slate-800/90 hover:bg-white dark:hover:bg-slate-700 border border-slate-300/80 dark:border-slate-700/80 shadow-2xs transition-colors font-bold text-xs shrink-0"
              aria-label={homeLabel}
            >
              <Home size={14} className="text-[#1769E0] dark:text-[#38A5FF]" />
              <span className="text-xs font-bold">{homeLabel}</span>
            </Link>

            {/* Global Search Bar */}
            <div className="flex-1 min-w-0 max-w-lg lg:max-w-xl mx-6">
              <SearchBar />
            </div>

            {/* Right Controls */}
            <div className="flex items-center gap-2 ml-auto shrink-0">
              <UserAccountMenu />
            </div>
          </div>
        </div>
      </header>
    </>
  );
}
