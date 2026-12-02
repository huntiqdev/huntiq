'use client';
import { Suspense, useEffect } from 'react';
import { useRouter, useSearchParams } from 'next/navigation';
import { useAuth } from '@/context/AuthContext';
import { useLocaleContext } from '@/context/LocaleContext';
import { ProductForm } from '@/components/seller/ProductForm';
import { ArrowLeft } from 'lucide-react';

function NewProductContent() {
  const router = useRouter();
  const { user, loading, isSeller, isLandlord, activateCapability } = useAuth();
  const { t } = useLocaleContext();
  const searchParams = useSearchParams();
  const rawType = (searchParams?.get('type') || 'sale').toLowerCase();
  const listingType: 'sale' | 'rent' | 'announce' =
    rawType === 'rent' ? 'rent' : rawType === 'announce' || rawType === 'announcement' ? 'announce' : 'sale';
  const isRental = listingType === 'rent';
  const isAnnounce = listingType === 'announce';

  useEffect(() => {
    if (loading) return;
    if (!user) {
      const target = `/seller/product/new?type=${listingType}`;
      router.replace(`/auth?as=${isRental ? 'landlord' : 'seller'}&intent=${isRental ? 'rent' : 'sell'}&redirect=${encodeURIComponent(target)}`);
      return;
    }
    // Single account Provider Studio: seamlessly activate relevant publishing capability
    if (isRental && !isLandlord) {
      activateCapability('landlord').catch(() => {});
    } else if (!isSeller) {
      activateCapability('seller').catch(() => {});
    }
  }, [user, loading, listingType, isRental, isSeller, isLandlord, activateCapability, router]);

  if (loading || !user) {
    return null;
  }

  const pageTitle = isRental
    ? (t as any).demand?.landlord_title || (t as any).ui?.new_listing_rent_title || 'Publish Rental Asset'
    : isAnnounce
    ? (t as any).ui?.new_listing_announce_title || 'Publish an Announcement'
    : (t as any).demand?.sell_title || (t as any).ui?.new_listing_sell_title || 'Publish Product for Sale';

  return (
    <div className="min-h-screen bg-transparent">
      <div className="container mx-auto px-3 sm:px-4 py-6 sm:py-8 max-w-4xl">
        <button
          onClick={() => router.back()}
          className="flex items-center gap-2 text-sm text-[var(--color-text-secondary)] hover:text-[var(--color-text-primary)] mb-4 sm:mb-6 transition-colors"
        >
          <ArrowLeft className="w-4 h-4" />
          {(t as any).ui?.back || 'Back'}
        </button>

        <div className="hq-surface-raised rounded-2xl shadow-lg p-4 sm:p-6 md:p-8">
          <h1 className="text-xl sm:text-2xl md:text-3xl font-bold text-slate-900 dark:text-white mb-5">
            {pageTitle}
          </h1>

          {isRental && (
            <div className="mb-5 p-3.5 bg-teal-50 dark:bg-teal-900/20 border border-teal-200 dark:border-teal-800 rounded-xl">
              <p className="text-xs sm:text-sm text-teal-800 dark:text-teal-200">
                <strong>Rental Listing:</strong> Enter what you are renting out below to auto-classify its taxonomy, rental attributes, rate, duration unit, and deposit terms.
              </p>
            </div>
          )}

          {isAnnounce && (
            <div className="mb-5 p-3.5 bg-indigo-50 dark:bg-indigo-900/20 border border-indigo-200 dark:border-indigo-800 rounded-xl">
              <p className="text-xs sm:text-sm text-indigo-800 dark:text-indigo-200">
                <strong>Public Announcement / Opportunity:</strong> Publish jobs, professional profiles, services, tenders, or notices using your single HUNTIQ account.
              </p>
            </div>
          )}

          <ProductForm
            listingType={listingType}
            onSuccess={() => {
              router.push('/seller/products');
            }}
          />
        </div>
      </div>
    </div>
  );
}

export default function NewProductPage() {
  return (
    <Suspense fallback={
      <div className="min-h-screen flex items-center justify-center">
        <div className="animate-spin rounded-full h-12 w-12 border-b-2 border-[#1769E0]"></div>
      </div>
    }>
      <NewProductContent />
    </Suspense>
  );
}
