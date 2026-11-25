'use client';
import { useState, useEffect } from 'react';
import { usePathname } from 'next/navigation';
import { Header } from '@/components/layout/Header';
import { Footer } from '@/components/layout/Footer';
import { AIAssistant } from '@/components/ai/AIAssistant';

export function ClientShell({ children }: { children: React.ReactNode }) {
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

  return (
    <>
      <Header />
      <main className="min-h-screen pt-[104px] md:pt-[88px]">{children}</main>
      <Footer />
      {mounted && <AIAssistant />}
    </>
  );
}
