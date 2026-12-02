'use client';

import { useState, useRef, useEffect } from 'react';
import Link from 'next/link';
import { useRouter } from 'next/navigation';
import { useAuth } from '@/context/AuthContext';
import { useLocaleContext } from '@/context/LocaleContext';
import { CapabilityActivationModal } from '@/components/auth/CapabilityActivationModal';
import {
  User,
  ShoppingBag,
  Home,
  ChevronDown,
  LogOut,
  Sparkles,
  CheckCircle2,
  PlusCircle,
  Shield,
  Layers,
  HelpCircle,
  Megaphone,
} from 'lucide-react';

export function UserAccountMenu() {
  const {
    user,
    loading,
    isSeller,
    isLandlord,
    isAdmin,
    capabilities,
    logout,
  } = useAuth();
  const router = useRouter();
  const { t } = useLocaleContext();
  const u = ((t as any)?.ui ?? {}) as Record<string, string>;

  const [isOpen, setIsOpen] = useState(false);
  const [mounted, setMounted] = useState(false);
  const [activationCap, setActivationCap] = useState<'seller' | 'landlord' | null>(null);
  const menuRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    setMounted(true);
  }, []);

  // Close on outside click
  useEffect(() => {
    if (!isOpen) return;
    const handleOutsideClick = (e: MouseEvent) => {
      if (menuRef.current && !menuRef.current.contains(e.target as Node)) {
        setIsOpen(false);
      }
    };
    document.addEventListener('mousedown', handleOutsideClick);
    return () => document.removeEventListener('mousedown', handleOutsideClick);
  }, [isOpen]);

  if (!mounted || loading) {
    return <div className="w-8 h-8 rounded-full bg-zinc-200 dark:bg-zinc-800 animate-pulse" />;
  }

  if (!user) {
    return (
      <div className="flex items-center gap-1.5 sm:gap-2 shrink-0">
        <Link
          href="/auth"
          className="flex items-center gap-1.5 px-2.5 sm:px-3 py-1.5 min-h-[36px] rounded-full text-xs font-bold text-zinc-700 dark:text-zinc-200 hover:text-[#1769E0] dark:hover:text-[#38A5FF] hover:bg-zinc-100 dark:hover:bg-zinc-800 transition-all border border-zinc-200 dark:border-zinc-700 shadow-2xs tap-bounce active:scale-95 whitespace-nowrap"
        >
          <User size={13} className="text-zinc-500 dark:text-zinc-400" />
          <span>{u.btn_login || u.tab_sign_in || u.sign_in || 'Login'}</span>
        </Link>
        <Link
          href="/auth?tab=register"
          className="hidden sm:inline-flex items-center gap-1.5 px-3 sm:px-3.5 py-1.5 min-h-[36px] rounded-full text-xs font-black text-white bg-[#1769E0] hover:bg-[#1055BD] transition-all shadow-xs shadow-[#1769E0]/20 tap-bounce active:scale-95 whitespace-nowrap"
        >
          <span>{u.btn_signup || u.register || u.tab_create_account || 'Sign Up'}</span>
        </Link>
      </div>
    );
  }

  const displayName = user.name || u.account_title || 'Account';
  const displayInitial = (user.name?.[0] || user.role?.[0] || 'U').toUpperCase();

  const handleSignOut = async () => {
    setIsOpen(false);
    await logout();
    router.push('/');
  };

  return (
    <>
      <div className="relative" ref={menuRef}>
        {/* User Button */}
        <button
          onClick={() => setIsOpen((prev) => !prev)}
          className="flex items-center gap-2 p-1 pl-1.5 pr-2.5 min-h-[36px] rounded-full bg-zinc-100 dark:bg-zinc-800 hover:bg-zinc-200 dark:hover:bg-zinc-700 transition-colors border border-zinc-200 dark:border-zinc-700 text-xs font-bold tap-bounce active:scale-95"
          aria-label="User account menu"
        >
          <div className="w-6 h-6 rounded-full overflow-hidden bg-[#1769E0] text-white flex items-center justify-center font-black text-xs shadow-sm shadow-[#1769E0]/30 shrink-0">
            {user.avatarURL || (user as any).avatar_url ? (
              <img src={user.avatarURL || (user as any).avatar_url} alt={displayName} className="w-full h-full object-cover" />
            ) : (
              displayInitial
            )}
          </div>
          <span className="max-w-[90px] sm:max-w-[140px] truncate text-zinc-800 dark:text-zinc-200">
            {displayName}
          </span>
          <ChevronDown
            size={12}
            className={`text-zinc-400 transition-transform ${isOpen ? 'rotate-180' : ''}`}
          />
        </button>

        {/* Dropdown Menu */}
        {isOpen && (
          <div className="absolute right-0 mt-2 w-72 bg-white dark:bg-zinc-900 border border-zinc-200 dark:border-zinc-800 rounded-3xl shadow-2xl z-50 p-3 overflow-hidden animate-in fade-in slide-in-from-top-2 duration-150">
            {/* User Header */}
            <div className="p-3 bg-zinc-50 dark:bg-white/[0.03] rounded-2xl mb-3 border border-zinc-200/60 dark:border-white/5">
              <div className="flex items-center gap-3 mb-2">
                <div className="w-10 h-10 rounded-full overflow-hidden bg-[#1769E0] text-white flex items-center justify-center font-black text-sm shrink-0 border border-zinc-200 dark:border-zinc-700">
                  {user.avatarURL ? (
                    <img src={user.avatarURL} alt={displayName} className="w-full h-full object-cover" />
                  ) : (
                    displayInitial
                  )}
                </div>
                <div className="min-w-0 flex-1">
                  <div className="flex items-center justify-between mb-0.5">
                    <span className="text-[10px] font-black uppercase tracking-wider text-zinc-400">
                      {u.unified_identity || 'Unified Identity'}
                    </span>
                    <span className="text-[10px] bg-green-500/10 text-green-500 font-bold px-2 py-0.5 rounded-full flex items-center gap-1">
                      <CheckCircle2 size={10} /> {u.status_active || 'Active'}
                    </span>
                  </div>
                  <p className="text-sm font-black text-zinc-900 dark:text-white truncate">
                    {user.name || `User #${user.id}`}
                  </p>
                  {user.phone && (
                    <p className="text-[11px] text-zinc-500 dark:text-zinc-400 font-medium truncate">
                      {user.phone}
                    </p>
                  )}
                </div>
              </div>
              <div className="flex flex-wrap gap-1 mt-2">
                {capabilities.map((cap) => (
                  <span
                    key={cap}
                    className="text-[9px] font-black uppercase tracking-wider px-2 py-0.5 rounded-lg bg-[#EAF3FF] dark:bg-[#1769E0]/20 text-[#1769E0] dark:text-[#38A5FF] border border-[#1769E0]/30"
                  >
                    {cap}
                  </span>
                ))}
              </div>
            </div>

            {/* Marketplace Capabilities Switcher */}
            <div className="space-y-2 mb-3">
              {/* Consumer Persona: Buyer & Renter */}
              <div>
                <p className="text-[9px] font-black uppercase tracking-widest text-zinc-400 px-3 py-1">
                  {u.customer_hub_title || 'Customer Hub (Demand Side)'}
                </p>
                <Link
                  href="/buyer/dashboard"
                  onClick={() => setIsOpen(false)}
                  className="flex items-center justify-between px-3 py-2 rounded-xl text-xs font-semibold text-zinc-700 dark:text-zinc-300 hover:bg-zinc-100 dark:hover:bg-zinc-800 transition-colors"
                >
                  <div className="flex items-center gap-2.5">
                    <User size={15} className="text-zinc-400" />
                    <span>{u.buyer_renter_portal || 'Buyer & Renter Portal'}</span>
                  </div>
                  <span className="text-[10px] text-zinc-400 font-normal">{u.status_active || 'Active'}</span>
                </Link>
              </div>

              {/* Provider Personas: Seller & Landlord */}
              <div>
                <p className="text-[9px] font-black uppercase tracking-widest text-zinc-400 px-3 py-1">
                  {u.provider_studios_title || 'Provider Studios (Supply Side)'}
                </p>

                {/* Seller Studio */}
                {isSeller ? (
                  <Link
                    href="/seller/dashboard"
                    onClick={() => setIsOpen(false)}
                    className="flex items-center justify-between px-3 py-2 rounded-xl text-xs font-semibold text-zinc-700 dark:text-zinc-300 hover:bg-zinc-100 dark:hover:bg-zinc-800 transition-colors"
                  >
                    <div className="flex items-center gap-2.5">
                      <ShoppingBag size={15} className="text-[#1769E0] dark:text-[#38A5FF]" />
                      <span>{u.seller_studio || 'Seller Studio (Goods Sales)'}</span>
                    </div>
                    <span className="text-[10px] text-green-500 font-bold">{u.status_enabled || 'Enabled'}</span>
                  </Link>
                ) : (
                  <button
                    type="button"
                    onClick={() => {
                      setIsOpen(false);
                      setActivationCap('seller');
                    }}
                    className="w-full flex items-center justify-between px-3 py-2 rounded-xl text-xs font-semibold text-[#1769E0] dark:text-[#38A5FF] hover:bg-[#EAF3FF] dark:hover:bg-[#1769E0]/15 transition-colors text-left"
                  >
                    <div className="flex items-center gap-2.5">
                      <Sparkles size={15} />
                      <span>{u.activate_seller_studio || 'Activate Seller Studio'}</span>
                    </div>
                    <span className="text-[9px] uppercase tracking-wider font-bold bg-[#1769E0] text-white px-1.5 py-0.5 rounded">
                      {(u as any).badge_sale ?? 'Sale'}
                    </span>
                  </button>
                )}

                {/* Landlord Console */}
                {isLandlord ? (
                  <Link
                    href="/seller/products?preference=rent"
                    onClick={() => setIsOpen(false)}
                    className="flex items-center justify-between px-3 py-2 rounded-xl text-xs font-semibold text-zinc-700 dark:text-zinc-300 hover:bg-zinc-100 dark:hover:bg-zinc-800 transition-colors"
                  >
                    <div className="flex items-center gap-2.5">
                      <Home size={15} className="text-teal-500" />
                      <span>{u.landlord_console || 'Landlord Console (Rentals)'}</span>
                    </div>
                    <span className="text-[10px] text-green-500 font-bold">{u.status_enabled || 'Enabled'}</span>
                  </Link>
                ) : (
                  <button
                    type="button"
                    onClick={() => {
                      setIsOpen(false);
                      setActivationCap('landlord');
                    }}
                    className="w-full flex items-center justify-between px-3 py-2 rounded-xl text-xs font-semibold text-teal-600 dark:text-teal-400 hover:bg-teal-50 dark:hover:bg-teal-950/20 transition-colors text-left"
                  >
                    <div className="flex items-center gap-2.5">
                      <Home size={15} />
                      <span>{u.activate_landlord_console || 'Activate Landlord Console'}</span>
                    </div>
                    <span className="text-[9px] uppercase tracking-wider font-bold bg-teal-600 text-white px-1.5 py-0.5 rounded">
                      {(u as any).badge_rent ?? 'Rent'}
                    </span>
                  </button>
                )}
              </div>

              {/* Admin Panel (Elevated permissions only) */}
              {isAdmin && (
                <div>
                  <p className="text-[9px] font-black uppercase tracking-widest text-zinc-400 px-3 py-1">
                    {u.platform_governance || 'Platform Governance'}
                  </p>
                  <Link
                    href="/admin/dashboard"
                    onClick={() => setIsOpen(false)}
                    className="flex items-center justify-between px-3 py-2 rounded-xl text-xs font-semibold text-red-600 dark:text-red-400 hover:bg-red-50 dark:hover:bg-red-950/20 transition-colors"
                  >
                    <div className="flex items-center gap-2.5">
                      <Shield size={15} />
                      <span>{u.admin_control_center || 'Admin Control Center'}</span>
                    </div>
                    <span className="text-[9px] uppercase font-bold bg-red-600 text-white px-1.5 py-0.5 rounded">
                      Admin
                    </span>
                  </Link>
                </div>
              )}
            </div>

            {/* Quick Actions */}
            <div className="pt-2 border-t border-zinc-100 dark:border-zinc-800 space-y-1">
              <Link
                href="/seller/product/new"
                onClick={() => setIsOpen(false)}
                className="flex items-center gap-2.5 px-3 py-2 rounded-xl text-xs font-bold text-[#1769E0] dark:text-[#38A5FF] hover:bg-[#EAF3FF] dark:hover:bg-[#1769E0]/15 transition-colors"
              >
                <PlusCircle size={15} />
                <span>{u.create_new_listing || 'Create New Listing'}</span>
              </Link>
              <Link
                href="/seller/product/new?type=announce"
                onClick={() => setIsOpen(false)}
                className="flex items-center gap-2.5 px-3 py-2 rounded-xl text-xs font-bold text-indigo-600 dark:text-indigo-400 hover:bg-indigo-50 dark:hover:bg-indigo-950/20 transition-colors"
              >
                <Megaphone size={15} />
                <span>Post Announcement</span>
              </Link>
              <Link
                href="/help"
                onClick={() => setIsOpen(false)}
                className="flex items-center gap-2.5 px-3 py-2 rounded-xl text-xs font-semibold text-zinc-600 dark:text-zinc-400 hover:bg-zinc-100 dark:hover:bg-zinc-800 transition-colors"
              >
                <HelpCircle size={15} />
                <span>{u.help_center || 'Help Center'}</span>
              </Link>
              <button
                type="button"
                onClick={handleSignOut}
                className="w-full flex items-center gap-2.5 px-3 py-2 rounded-xl text-xs font-semibold text-zinc-500 hover:text-red-600 hover:bg-red-50 dark:hover:bg-red-950/20 transition-colors text-left"
              >
                <LogOut size={15} />
                <span>{u.sign_out || 'Sign Out'}</span>
              </button>
            </div>
          </div>
        )}
      </div>

      {/* 1-Click Activation Modal */}
      {activationCap && (
        <CapabilityActivationModal
          isOpen={!!activationCap}
          capability={activationCap}
          onClose={() => setActivationCap(null)}
          onSuccess={() => {
            if (activationCap === 'seller') {
              router.push('/seller/dashboard');
            } else if (activationCap === 'landlord') {
              router.push('/seller/products?preference=rent');
            }
          }}
        />
      )}
    </>
  );
}
