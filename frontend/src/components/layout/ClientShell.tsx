'use client';
import { useState, useEffect } from 'react';
import { usePathname } from 'next/navigation';
import { Header } from '@/components/layout/Header';
import { Footer } from '@/components/layout/Footer';
import { AIAssistant } from '@/components/ai/AIAssistant';
import { useTheme } from '@/context/ThemeContext';

export function ClientShell({ children }: { children: React.ReactNode }) {
  const pathname = usePathname();
  const { adminTheme } = useTheme();
  const isAdmin = pathname.startsWith('/admin') || pathname.startsWith('/staff') || pathname.includes('-console');
  const isSellerArea = pathname.startsWith('/seller');
  const isBuyerArea = pathname.startsWith('/buyer');
  const [mounted, setMounted] = useState(false);

  useEffect(() => {
    setMounted(true);
  }, []);

  // Admin console renders inside its strictly isolated operational design scope
  if (isAdmin) {
    return (
      <div
        data-theme-scope="admin"
        data-admin-appearance={mounted ? adminTheme : 'dark'}
        className="adm-shell min-h-screen"
      >
        {children}
      </div>
    );
  }

  // Seller and Buyer workspaces inherit non-admin public design tokens & canvas
  if (isSellerArea || isBuyerArea) {
    return (
      <div data-theme-scope="public" className="huntiq-canvas min-h-screen">
        {children}
        {mounted && <AIAssistant />}
      </div>
    );
  }

  return (
    <div data-theme-scope="public" className="huntiq-canvas min-h-screen flex flex-col">
      <Header />
      <main className="flex-1 pt-[104px] md:pt-[88px]">{children}</main>
      <Footer />
      {mounted && <AIAssistant />}
    </div>
  );
}
