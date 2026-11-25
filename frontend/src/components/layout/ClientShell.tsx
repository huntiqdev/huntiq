'use client';
import { useState, useEffect } from 'react';
import { usePathname } from 'next/navigation';
import { Header } from '@/components/layout/Header';
import { Footer } from '@/components/layout/Footer';
import Link from 'next/link';
import { Home, User } from 'lucide-react';
import { useLocale } from '@/hooks/useLocale';
import { useAuth } from '@/context/AuthContext';
import { AIAssistant } from '@/components/ai/AIAssistant';

export function ClientShell({ children }: { children: React.ReactNode }) {
  const { t, locale } = useLocale();
  const { user, isSeller, isBuyer } = useAuth();
  const pathname = usePathname();
  const isAdmin = pathname.startsWith('/admin') || pathname.startsWith('/staff') || pathname.includes('-console');
  const isSellerArea = pathname.startsWith('/seller');
  const isBuyerArea = pathname.startsWith('/buyer');
  const [mounted, setMounted] = useState(false);
  useEffect(() => { setMounted(true); }, []);

  // Admin console has its own full-screen layout
  if (isAdmin) {
    return <>{children}</>;
  }

  // Seller and Buyer workspaces
  if (isSellerArea || isBuyerArea) {
    return (
      <>
        {children}
        {mounted && <AIAssistant />}
      </>
    );
  }

  const isProductDetail = pathname.startsWith('/products/') && pathname !== '/products';

  // Dynamic Profile destination for mobile navigation based on authenticated role
  const profileHref = user
    ? isSeller
      ? '/seller/dashboard'
      : isBuyer
        ? '/buyer/dashboard'
        : '/buyer/profile'
    : '/auth';
  const isProfileActive = pathname.startsWith('/seller') || pathname.startsWith('/buyer') || pathname === '/auth';

  return (
    <>
      <Header />
      <main className="min-h-screen pb-20 md:pb-0">{children}</main>
      <Footer />
      {mounted && <AIAssistant />}

      {/* Mobile Bottom Navigation — streamlined dual-action dock (Home & Profile) */}
      {!isProductDetail && (
        <nav
          aria-label="Mobile Bottom Navigation"
          className="md:hidden fixed bottom-0 left-0 right-0 bg-white/95 dark:bg-[#091426]/95 backdrop-blur-xl border-t border-slate-200 dark:border-slate-800 z-50 px-8 py-2 pb-[max(12px,env(safe-area-inset-bottom,12px))] shadow-2xl"
        >
          <div className="max-w-xs mx-auto flex items-center justify-around w-full">
            {/* 1. Home */}
            <Link
              href="/"
              className={`flex flex-col items-center gap-1 tap-bounce active:scale-95 transition-all min-w-[64px] py-1 ${
                pathname === '/'
                  ? 'text-[#1769E0] dark:text-[#38A5FF] font-black'
                  : 'text-slate-500 dark:text-slate-400 hover:text-slate-900 dark:hover:text-white'
              }`}
            >
              <Home size={22} className={pathname === '/' ? 'fill-current' : ''} />
              <span className="text-[11px] font-bold">
                {locale === 'am' ? 'መነሻ' : locale === 'or' ? 'Mana' : locale === 'ti' ? 'መበገሲ' : 'Home'}
              </span>
            </Link>

            {/* 2. Account / Profile */}
            <Link
              href={profileHref}
              className={`flex flex-col items-center gap-1 tap-bounce active:scale-95 transition-all min-w-[64px] py-1 ${
                isProfileActive
                  ? 'text-[#1769E0] dark:text-[#38A5FF] font-black'
                  : 'text-slate-500 dark:text-slate-400 hover:text-slate-900 dark:hover:text-white'
              }`}
            >
              {user?.avatarURL ? (
                <img src={user.avatarURL} alt="Profile" className="w-5 h-5 rounded-full object-cover ring-2 ring-[#1769E0]" />
              ) : (
                <User size={22} className={isProfileActive ? 'fill-current' : ''} />
              )}
              <span className="text-[11px] font-bold">{t.ui?.profile ?? 'Profile'}</span>
            </Link>
          </div>
        </nav>
      )}
    </>
  );
}
