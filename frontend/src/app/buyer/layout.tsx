'use client';
import { useEffect, useState } from 'react';
import { useRouter, usePathname } from 'next/navigation';
import Link from 'next/link';
import { useAuth } from '@/context/AuthContext';
import { api } from '@/lib/api';
import {
  LayoutDashboard, User, LogOut, Menu, ChevronRight,
  ShoppingBag, Lock, ShoppingCart, Gift, Home, Sparkles, PhoneCall, Briefcase,
} from 'lucide-react';
import { CapabilityActivationModal } from '@/components/auth/CapabilityActivationModal';
import { TIER_RANK, TIER_ICON, TIER_COLOR, nextProgressiveTier } from '@/lib/constants/tiers';
import { LanguageSelector } from '@/components/layout/LanguageSelector';
import { useLocale } from '@/hooks/useLocale';

const NAV_ITEMS = [
  { href: '/buyer/dashboard', key: 'dashboard', label: 'Dashboard', icon: LayoutDashboard, minTier: 0 },
  { href: '/buyer/orders', key: 'my_inquiries', label: 'My Inquiries', icon: PhoneCall, minTier: 0 },
  { href: '/buyer/referral', key: 'referral', label: 'Referral', icon: Gift, minTier: 0 },
  { href: '/buyer/profile', key: 'profile', label: 'Profile', icon: User, minTier: 0 },
] as const;

interface BuyerSidebarProps {
  buyerName: string | null;
  buyerTier: string;
  userId?: number;
  avatarURL?: string;
  pathname: string;
  tierRank: number;
  isSeller: boolean;
  isLandlord: boolean;
  onActivateSeller: () => void;
  onActivateLandlord: () => void;
  onClose: () => void;
  onLogout: () => void;
}

// Defined outside BuyerLayout to prevent remount on every render (avoids hydration issues)
function BuyerSidebarContent({
  buyerName, buyerTier, userId, avatarURL, pathname, tierRank,
  isSeller, isLandlord, onActivateSeller, onActivateLandlord,
  onClose, onLogout,
}: BuyerSidebarProps) {
  const { t } = useLocale();
  const bn = (t as any).buyer_nav ?? {};
  const sn = t.seller_nav ?? {};
  const TierIcon = TIER_ICON[buyerTier];
  return (
    <div className="flex flex-col h-full">
      {/* Logo */}
      <div className="px-4 py-5 border-b border-zinc-100 dark:border-zinc-800">
        <div className="flex items-center gap-3">
          <div className="w-8 h-8 bg-[#1769E0] rounded-xl flex items-center justify-center shadow-md">
            <ShoppingBag size={16} className="text-white" />
          </div>
          <div className="flex-1 min-w-0">
            <p className="font-black text-sm text-zinc-900 dark:text-white leading-none">HUNTIQ</p>
            <p className="text-[10px] text-zinc-400 mt-0.5 uppercase tracking-widest">{bn.buyer_panel || 'Buyer Panel'}</p>
          </div>
        </div>
      </div>

      {/* Buyer info + tier badge */}
      <div className="px-4 py-3 border-b border-zinc-100 dark:border-zinc-800">
        <div className="flex items-center gap-2.5">
          {avatarURL ? (
            <img src={avatarURL} alt={buyerName || 'Avatar'} className="w-8 h-8 rounded-xl object-cover ring-1 ring-zinc-300 dark:ring-zinc-700 shrink-0" />
          ) : (
            <div className="w-8 h-8 rounded-xl bg-[#EAF3FF] dark:bg-[#1769E0]/20 flex items-center justify-center text-[#1769E0] dark:text-[#38A5FF] font-black text-sm shrink-0">
              {buyerName?.[0]?.toUpperCase() ?? 'B'}
            </div>
          )}
          <div className="min-w-0 flex-1">
            <p className="text-xs font-bold text-zinc-700 dark:text-zinc-300 truncate">{buyerName ?? `Buyer #${userId}`}</p>
            <div className="flex items-center gap-1 mt-0.5">
              {TierIcon && <TierIcon size={9} className={TIER_COLOR[buyerTier]} />}
              <p className={`text-[10px] font-bold capitalize ${TIER_COLOR[buyerTier]}`}>{buyerTier} buyer</p>
            </div>
          </div>
        </div>
      </div>

      {/* Nav */}
      <nav className="flex-1 px-3 py-3 space-y-0.5 overflow-y-auto">
        {NAV_ITEMS.filter(item => tierRank >= item.minTier).map(({ href, key, label, icon: Icon }) => {
          const active = pathname === href;
          const displayLabel = bn[key] || label;
          return (
            <Link key={href} href={href} onClick={onClose}
              className={`flex items-center gap-3 px-3 py-2.5 rounded-xl text-sm font-semibold transition-all group ${active
                ? 'bg-[#1769E0] text-white shadow-md shadow-[#1769E0]/20'
                : 'text-zinc-600 dark:text-zinc-400 hover:text-zinc-900 dark:hover:text-white hover:bg-zinc-100 dark:hover:bg-zinc-800'
                }`}>
              <Icon size={16} className={active ? 'text-white' : 'text-zinc-400 group-hover:text-zinc-600 dark:group-hover:text-zinc-300'} />
              <span className="flex-1">{displayLabel}</span>
              {active && <ChevronRight size={12} className="text-white/60" />}
            </Link>
          );
        })}

        {/* Marketplace Capabilities */}
        <div className="pt-3 mt-2 border-t border-zinc-100 dark:border-zinc-800 space-y-1">
          <p className="text-[9px] font-black uppercase tracking-widest text-zinc-400 px-3 mb-1">
            {bn.marketplace_capabilities || 'Marketplace Capabilities'}
          </p>

          {isSeller ? (
            <Link
              href="/seller/dashboard"
              onClick={onClose}
              className="flex items-center gap-3 px-3 py-2 rounded-xl text-xs font-bold text-[#1769E0] dark:text-[#38A5FF] hover:bg-[#EAF3FF] dark:hover:bg-[#1769E0]/15 transition-all"
            >
              <ShoppingBag size={15} />
              <span className="flex-1">{sn.seller_studio || 'Seller Studio'}</span>
              <span className="text-[8px] bg-green-500/15 text-green-600 dark:text-green-400 font-black px-1.5 py-0.5 rounded-md">{sn.active || 'Active'}</span>
            </Link>
          ) : (
            <button
              type="button"
              onClick={() => { onClose(); onActivateSeller(); }}
              className="w-full flex items-center gap-3 px-3 py-2 rounded-xl text-xs font-bold text-zinc-600 dark:text-zinc-400 hover:text-[#1769E0] hover:bg-[#1769E0]/10 dark:hover:bg-[#1769E0]/20 transition-all text-left"
            >
              <ShoppingBag size={15} />
              <span className="flex-1">{bn.start_selling || 'Start Selling'}</span>
              <span className="text-[8px] bg-[#1769E0] text-white font-black px-1.5 py-0.5 rounded-md">{sn.activate || 'Activate'}</span>
            </button>
          )}

          {isLandlord ? (
            <Link
              href="/seller/products?preference=rent"
              onClick={onClose}
              className="flex items-center gap-3 px-3 py-2 rounded-xl text-xs font-bold text-teal-600 dark:text-teal-400 hover:bg-teal-50 dark:hover:bg-teal-950/20 transition-all"
            >
              <Home size={15} />
              <span className="flex-1">{sn.landlord_console || 'Landlord Console'}</span>
              <span className="text-[8px] bg-green-500/15 text-green-600 dark:text-green-400 font-black px-1.5 py-0.5 rounded-md">{sn.active || 'Active'}</span>
            </Link>
          ) : (
            <button
              type="button"
              onClick={() => { onClose(); onActivateLandlord(); }}
              className="w-full flex items-center gap-3 px-3 py-2 rounded-xl text-xs font-bold text-zinc-600 dark:text-zinc-400 hover:text-teal-600 hover:bg-teal-50 dark:hover:bg-teal-950/20 transition-all text-left"
            >
              <Home size={15} />
              <span className="flex-1">{bn.list_for_rent || 'List for Rent'}</span>
              <span className="text-[8px] bg-teal-600 text-white font-black px-1.5 py-0.5 rounded-md">{sn.activate || 'Activate'}</span>
            </button>
          )}
        </div>

        {/* ULTRA Console shortcut when unlocked */}
        {tierRank >= 3 && (
          <div className="pt-2 mt-1 border-t border-zinc-100 dark:border-zinc-800">
            <Link href="/seller/ultra" onClick={onClose}
              className="flex items-center gap-3 px-3 py-2.5 rounded-xl text-xs font-bold text-emerald-600 dark:text-emerald-400 hover:bg-emerald-50 dark:hover:bg-emerald-950/20 transition-all">
              <Briefcase size={15} />
              <span className="flex-1">ULTRA Enterprise</span>
              <span className="text-[8px] bg-emerald-500/15 text-emerald-500 font-black px-1.5 py-0.5 rounded-md">ULTRA</span>
            </Link>
          </div>
        )}

        {/* Progressive Next Upgrade CTA */}
        {(() => {
          const nextStep = nextProgressiveTier(buyerTier);
          if (!nextStep) return null;
          const NextIcon = TIER_ICON[nextStep];
          return (
            <div className="pt-2 mt-1 border-t border-zinc-100 dark:border-zinc-800">
              <p className="text-[9px] font-black uppercase tracking-widest text-zinc-400 px-3 mb-1">{bn.upgrade_to_unlock || 'Upgrade to unlock'}</p>
              <Link href="/buyer/upgrade" onClick={onClose}
                className={`flex items-center gap-3 px-3 py-2.5 rounded-xl text-sm font-semibold hover:bg-zinc-100 dark:hover:bg-zinc-800 transition-all ${TIER_COLOR[nextStep]}`}>
                {NextIcon && <NextIcon size={16} />}
                <span className="flex-1 capitalize">Upgrade to {nextStep}</span>
                <Lock size={10} className="shrink-0 opacity-70" />
              </Link>
            </div>
          );
        })()}
      </nav>

      {/* Footer */}
      <div className="px-3 py-3 border-t border-zinc-100 dark:border-zinc-800 space-y-2">
        <div className="px-1">
          <LanguageSelector variant="full" dropDirection="up" />
        </div>
        <Link href="/" onClick={onClose}
          className="flex items-center gap-3 px-3 py-2 rounded-xl text-xs font-semibold text-zinc-400 hover:text-zinc-600 dark:hover:text-zinc-300 hover:bg-zinc-100 dark:hover:bg-zinc-800 transition-all">
          ← {sn.back_to_marketplace || 'Back to Marketplace'}
        </Link>
        <button onClick={onLogout}
          className="w-full flex items-center gap-3 px-3 py-2.5 rounded-xl text-sm font-semibold text-red-500 hover:bg-red-50 dark:hover:bg-red-900/20 transition-all">
          <LogOut size={15} /> {sn.sign_out || 'Sign Out'}
        </button>
      </div>
    </div>
  );
}

const NOOP = () => { };

export default function BuyerLayout({ children }: { children: React.ReactNode }) {
  const { t } = useLocale();
  const bn = (t as any).buyer_nav ?? {};
  const sn = t.seller_nav ?? {};
  const { user, isBuyer, isSeller, isLandlord, membershipTier, displayName, loading, logout, buyerTier: jwtTier } = useAuth();
  const router = useRouter();
  const pathname = usePathname();
  const [sidebarOpen, setSidebarOpen] = useState(false);
  const [buyerName, setBuyerName] = useState<string | null>(displayName || null);
  const [liveTier, setLiveTier] = useState<string | null>(null);
  const [activationCap, setActivationCap] = useState<'seller' | 'landlord' | null>(null);
  const buyerTier = membershipTier || liveTier || jwtTier;

  const isAuthPage = pathname === '/buyer/login' || pathname === '/buyer/register';

  useEffect(() => {
    if (!loading && !isAuthPage && !user) router.replace('/auth');
  }, [loading, user, isAuthPage, router]);

  useEffect(() => {
    if (!user || !isBuyer) return;
    api.getBuyerProfile(user.token)
      .then(p => {
        if (p?.name) setBuyerName(p.name);
        if (p?.buyer_tier) setLiveTier(p.buyer_tier);
      })
      .catch(() => { });
  }, [user?.token, isBuyer]);

  if (isAuthPage) return <>{children}</>;
  if (loading || !user) {
    return (
      <div className="flex h-screen bg-inherit dark:bg-zinc-950 overflow-hidden items-center justify-center">
        <div className="w-8 h-8 border-2 border-[#1769E0] border-t-transparent rounded-full animate-spin" />
      </div>
    );
  }

  const tierRank = TIER_RANK[buyerTier] ?? 0;
  const TierIcon = TIER_ICON[buyerTier] as React.ElementType | undefined;

  const handleLogout = () => { logout(); router.push('/auth'); };

  const sidebarProps: BuyerSidebarProps = {
    buyerName, buyerTier, userId: user?.id, avatarURL: user?.avatarURL, pathname, tierRank,
    isSeller, isLandlord,
    onActivateSeller: () => setActivationCap('seller'),
    onActivateLandlord: () => setActivationCap('landlord'),
    onClose: () => setSidebarOpen(false),
    onLogout: handleLogout,
  };

  return (
    <div className="flex h-screen overflow-hidden">
      {/* Desktop sidebar */}
      <aside className="hidden md:flex w-56 bg-[var(--color-surface)] border-r border-[var(--color-border)] flex-col shrink-0">
        <BuyerSidebarContent {...sidebarProps} onClose={NOOP} />
      </aside>

      {/* Mobile overlay */}
      {sidebarOpen && (
        <div className="fixed inset-0 z-50 md:hidden">
          <div className="absolute inset-0 bg-slate-950/60 backdrop-blur-sm" onClick={() => setSidebarOpen(false)} />
          <aside className="absolute left-0 top-0 bottom-0 w-60 bg-[var(--color-surface)] border-r border-[var(--color-border)] flex flex-col">
            <BuyerSidebarContent {...sidebarProps} />
          </aside>
        </div>
      )}

      {/* Main */}
      <div className="flex-1 flex flex-col min-w-0 overflow-hidden">
        <header className="md:hidden h-14 bg-[var(--color-surface)] border-b border-[var(--color-border)] flex items-center px-4 gap-3 shrink-0">
          <button onClick={() => setSidebarOpen(true)}
            className="p-2.5 rounded-xl text-[var(--color-text-secondary)] hover:text-[var(--color-text-primary)] hover:bg-[var(--color-surface-subtle)] transition-colors tap-bounce"
            aria-label="Open menu">
            <Menu size={18} />
          </button>
          <span className="font-black text-[#1769E0] dark:text-[#38A5FF] text-sm">{bn.buyer_panel || 'Buyer Panel'}</span>
          <div className="ml-auto flex items-center gap-2 shrink-0">
            <LanguageSelector variant="compact" className="shrink-0" />
            {TierIcon && <TierIcon size={14} className={TIER_COLOR[buyerTier]} />}
            <span className={`text-xs font-black capitalize ${TIER_COLOR[buyerTier]}`}>{buyerTier}</span>
          </div>
        </header>

        <header className="hidden md:flex h-14 bg-[var(--color-surface)] border-b border-[var(--color-border)] items-center px-6 gap-3 shrink-0">
          <div className="flex-1">
            <p className="text-sm font-bold text-zinc-500 dark:text-zinc-400 capitalize">
              {pathname.split('/').pop()?.replace(/-/g, ' ') || 'Dashboard'}
            </p>
          </div>
          <LanguageSelector variant="pill" />
          <Link href="/" className="text-xs text-zinc-400 hover:text-zinc-600 transition-colors">
            {sn.back_to_marketplace || 'View Marketplace ↗'}
          </Link>
        </header>

        <main className="flex-1 overflow-y-auto p-4 md:p-6 pb-[max(24px,env(safe-area-inset-bottom,24px))]">{children}</main>
      </div>

      {/* 1-Click Capability Activation Modal */}
      {activationCap && (
        <CapabilityActivationModal
          isOpen={!!activationCap}
          capability={activationCap}
          onClose={() => setActivationCap(null)}
          onSuccess={() => {
            if (activationCap === 'seller') router.push('/seller/dashboard');
            else router.push('/seller/products?preference=rent');
          }}
        />
      )}
    </div>
  );
}
