'use client';
import Link from 'next/link';
import { useLocale } from '@/hooks/useLocale';
import { Locale } from '@/lib/i18n';
import {
  Globe,
  Check,
  Shield,
  ShieldCheck,
  Store,
  ShoppingBag,
  HelpCircle,
  FileText,
} from 'lucide-react';
import { HuntiqLogo } from '@/components/ui/HuntiqLogo';

const LOCALES: Locale[] = ['en', 'am', 'or', 'ti'];
const LOCALE_NAMES: Record<Locale, string> = {
  en: 'English',
  am: 'አማርኛ',
  or: 'Afaan Oromoo',
  ti: 'ትግርኛ',
};

export function Footer() {
  const { t, locale, setLocale } = useLocale();

  return (
    <footer className="mt-12 sm:mt-16 border-t border-slate-200 dark:border-slate-800 bg-white dark:bg-[#060D1A] transition-colors">
      <div className="max-w-7xl mx-auto px-3 sm:px-6 pt-6 sm:pt-10 pb-20 md:pb-10">
        {/* Brand identity on top on mobile, column 1 on desktop */}
        <div className="flex flex-col md:flex-row md:items-start justify-between gap-4 pb-5 border-b border-slate-150 dark:border-slate-800/80">
          <div className="max-w-sm space-y-1.5">
            <HuntiqLogo
              size="md"
              showText
              subtitle="Universal Marketplace"
              href="/"
            />
            <p className="text-xs leading-relaxed text-slate-500 dark:text-slate-400">
              {t.footer.tagline ?? 'The premier universal marketplace for buying, selling, and renting across Ethiopia.'}
            </p>
          </div>
          <div className="flex flex-wrap items-center gap-2 sm:gap-3 shrink-0">
            <div className="inline-flex items-center gap-1.5 px-3 py-1 rounded-full bg-[#EAF3FF] dark:bg-[#1769E0]/15 text-[#1769E0] dark:text-[#38A5FF] text-[11px] font-bold">
              <ShieldCheck size={13} />
              <span>{t.footer?.verified_platform ?? 'Verified Platform'}</span>
            </div>
            <div className="inline-flex items-center gap-1.5 px-3 py-1 rounded-full bg-emerald-50 dark:bg-emerald-950/40 text-emerald-700 dark:text-emerald-300 text-[11px] font-bold border border-emerald-200/60 dark:border-emerald-800/60">
              <Shield size={12} className="text-[#16A36A]" />
              <span>{t.footer?.protected_transactions ?? 'Protected Transactions'}</span>
            </div>
          </div>
        </div>

        {/* 3-Column Navigation Grid on Mobile, 4 Columns on Tablet/Desktop */}
        <div className="grid grid-cols-3 sm:grid-cols-3 md:grid-cols-4 gap-2 sm:gap-6 py-5">
          {/* Col 1: Buying */}
          <div className="space-y-2 sm:space-y-3">
            <h4 className="text-[11px] sm:text-xs font-black uppercase tracking-wider text-slate-900 dark:text-white flex items-center gap-1">
              <ShoppingBag size={12} className="text-[#1769E0] shrink-0" />
              <span className="truncate">{t.footer?.buying ?? 'Buying'}</span>
            </h4>
            <nav className="flex flex-col gap-1 sm:gap-1.5">
              {[
                { href: '/products?type=sale', label: t.footer?.all_products_sale ?? 'All Products' },
                { href: '/products?condition=new', label: t.footer?.brand_new_items ?? 'Brand New' },
                { href: '/products?condition=used', label: t.footer?.pre_owned_items ?? 'Pre-Owned' },
                { href: '/products?cat=property', label: t.footer?.land_property ?? 'Property' },
                { href: '/help#buyer-protection', label: t.footer?.buyer_protection ?? 'Buyer Protection' },
              ].map(({ href, label }) => (
                <Link
                  key={href + label}
                  href={href}
                  className="text-[10px] sm:text-xs font-semibold text-slate-600 dark:text-slate-400 hover:text-[#1769E0] dark:hover:text-[#38A5FF] transition-colors py-0.5 truncate block"
                >
                  <span>{label}</span>
                </Link>
              ))}
            </nav>
          </div>

          {/* Col 2: Selling & Renting */}
          <div className="space-y-2 sm:space-y-3">
            <h4 className="text-[11px] sm:text-xs font-black uppercase tracking-wider text-slate-900 dark:text-white flex items-center gap-1">
              <Store size={12} className="text-[#1769E0] shrink-0" />
              <span className="truncate">{t.footer?.selling_renting ?? 'Selling & Renting'}</span>
            </h4>
            <nav className="flex flex-col gap-1 sm:gap-1.5">
              {[
                { href: '/seller/product/new?type=sale', label: t.footer?.start_selling ?? 'Start Selling' },
                { href: '/seller/product/new?type=rent', label: t.footer?.list_rental_property ?? 'List Rental' },
                { href: '/help#seller-guidelines', label: t.footer?.seller_guidelines ?? 'Requirements' },
                { href: '/seller/login', label: t.footer?.seller_dashboard ?? 'Dashboard' },
                { href: '/#tier-system', label: t.footer?.gold_premium_tiers ?? 'Tiers & Pricing' },
              ].map(({ href, label }) => (
                <Link
                  key={href + label}
                  href={href}
                  className="text-[10px] sm:text-xs font-semibold text-slate-600 dark:text-slate-400 hover:text-[#1769E0] dark:hover:text-[#38A5FF] transition-colors py-0.5 truncate block"
                >
                  <span>{label}</span>
                </Link>
              ))}
            </nav>
          </div>

          {/* Col 3: Support & Help (Shows top 5 essential links on mobile, customer support on desktop) */}
          <div className="space-y-2 sm:space-y-3">
            <h4 className="text-[11px] sm:text-xs font-black uppercase tracking-wider text-slate-900 dark:text-white flex items-center gap-1">
              <HelpCircle size={12} className="text-[#1769E0] shrink-0" />
              <span className="truncate">{t.footer?.customer_support ?? 'Support & Help'}</span>
            </h4>
            {/* Mobile View: Combined Support & Legal shortcuts */}
            <nav className="flex md:hidden flex-col gap-1">
              {[
                { href: '/help', label: t.footer?.help ?? 'Help Center' },
                { href: '/contact', label: t.footer?.contact ?? 'Contact Us' },
                { href: '/help#faq', label: t.footer?.faq_title ?? 'FAQs' },
                { href: '/terms', label: t.footer?.terms ?? 'Terms & Conditions' },
                { href: '/privacy', label: t.footer?.privacy ?? 'Privacy Policy' },
              ].map(({ href, label }) => (
                <Link
                  key={href + label}
                  href={href}
                  className="text-[10px] font-semibold text-slate-600 dark:text-slate-400 hover:text-[#1769E0] dark:hover:text-[#38A5FF] transition-colors py-0.5 truncate block"
                >
                  <span>{label}</span>
                </Link>
              ))}
            </nav>
            {/* Desktop View: Full Customer Support links */}
            <nav className="hidden md:flex flex-col gap-1.5">
              {[
                { href: '/help', label: t.footer?.help ?? 'Help Center' },
                { href: '/contact', label: t.footer?.contact ?? 'Contact Us' },
                { href: '/help#faq', label: t.footer?.faq_title ?? 'Frequently Asked Questions' },
                { href: '/contact', label: t.footer?.support_ticket ?? 'Support Ticket' },
              ].map(({ href, label }) => (
                <Link
                  key={href + label}
                  href={href}
                  className="text-xs font-semibold text-slate-600 dark:text-slate-400 hover:text-[#1769E0] dark:hover:text-[#38A5FF] transition-colors py-0.5 block"
                >
                  <span>{label}</span>
                </Link>
              ))}
            </nav>
          </div>

          {/* Col 4 (Hidden on 3-col mobile, visible on md+ as dedicated Policies & Safety column) */}
          <div className="hidden md:block space-y-3">
            <h4 className="text-xs font-black uppercase tracking-widest text-slate-900 dark:text-white flex items-center gap-1.5">
              <FileText size={13} className="text-[#1769E0]" />
              <span>{t.footer?.policies_language ?? 'Policies & Safety'}</span>
            </h4>
            <nav className="flex flex-col gap-1.5">
              {[
                { href: '/terms', label: t.footer?.terms ?? 'Terms & Conditions' },
                { href: '/privacy', label: t.footer?.privacy ?? 'Privacy Policy' },
                { href: '/help#safety', label: t.footer?.safety_guidelines ?? 'Safety Guidelines' },
                { href: '/contact', label: t.footer?.support_ticket ?? 'Submit Ticket' },
              ].map(({ href, label }) => (
                <Link
                  key={href + label}
                  href={href}
                  className="text-xs font-semibold text-slate-600 dark:text-slate-400 hover:text-[#1769E0] dark:hover:text-[#38A5FF] transition-colors py-0.5 block"
                >
                  <span>{label}</span>
                </Link>
              ))}
            </nav>
          </div>
        </div>

        {/* Compact Horizontal Language Selector */}
        <div className="pt-3 pb-2 border-t border-slate-150 dark:border-slate-800/80 flex flex-wrap items-center justify-between gap-2.5">
          <div className="flex items-center gap-1.5 text-[11px] sm:text-xs font-bold text-slate-500">
            <Globe size={13} className="text-[#1769E0]" />
            <span>Language:</span>
          </div>
          <div className="flex items-center gap-1 sm:gap-1.5 overflow-x-auto no-scrollbar py-0.5">
            {LOCALES.map(l => (
              <button
                key={l}
                onClick={() => setLocale(l)}
                className={`flex items-center gap-1 px-2.5 py-1 rounded-lg border text-[10px] sm:text-[11px] font-bold transition-all shrink-0 ${
                  locale === l
                    ? 'bg-[#1769E0] text-white border-[#1769E0] shadow-xs'
                    : 'bg-slate-50 dark:bg-slate-900 border-slate-200 dark:border-slate-800 text-slate-700 dark:text-slate-300 hover:border-[#1769E0]'
                }`}
              >
                <span>{LOCALE_NAMES[l]}</span>
                {locale === l && <Check size={10} />}
              </button>
            ))}
          </div>
        </div>

        {/* Bottom Copyright Strip */}
        <div className="flex flex-col sm:flex-row items-center justify-between pt-3 border-t border-slate-150 dark:border-slate-800/60 gap-2">
          <p className="text-[10px] sm:text-xs font-medium text-slate-500 text-center sm:text-left">
            {t.footer.copyright ?? '© 2026 HUNTIQ. All rights reserved across Ethiopia.'}
          </p>
          <div className="flex items-center gap-3 text-[10px] sm:text-xs font-bold text-slate-500">
            <span className="flex items-center gap-1 text-emerald-600 dark:text-emerald-400">
              <Shield size={12} className="text-[#16A36A]" />
              {t.footer?.protected_transactions ?? 'Protected Transactions'}
            </span>
            <span className="flex items-center gap-1">
              <Globe size={12} className="text-[#1769E0]" />
              {t.footer?.ethiopian_languages ?? '4 Ethiopian Languages'}
            </span>
          </div>
        </div>
      </div>
    </footer>
  );
}
