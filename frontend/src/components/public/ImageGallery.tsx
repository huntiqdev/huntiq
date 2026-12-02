'use client';
import { useState } from 'react';
import Image from 'next/image';
import Link from 'next/link';
import { ProductImage } from '@/types';
import { useLocale } from '@/hooks/useLocale';
import { useAuth } from '@/context/AuthContext';
import { Star, Crown, Lock, Megaphone } from 'lucide-react';
import { resolveImageUrl } from '@/lib/utils/imageUrl';
import { TIER_RANK } from '@/lib/constants/tiers';
import { fmtTpl } from '@/lib/i18n';

interface Props {
  images: ProductImage[];
  /** The seller's tier — determines which images are gated */
  sellerTier?: string;
  listingType?: 'sale' | 'rent' | 'announce';
  subcategory?: string;
  title?: string;
}

export function ImageGallery({ images, sellerTier = 'normal', listingType, subcategory, title }: Props) {
  const { t } = useLocale();
  const u = t.ui as any;
  const { buyerTier, isBuyer } = useAuth();
  const [active, setActive] = useState(0);

  if (!images.length) {
    if (listingType === 'announce') {
      return (
        <div className="aspect-[4/3] rounded-2xl bg-gradient-to-br from-indigo-600 via-blue-700 to-slate-900 p-6 sm:p-8 flex flex-col items-center justify-center text-center text-white shadow-lg">
          <div className="w-14 h-14 rounded-2xl bg-white/15 flex items-center justify-center mb-3">
            <Megaphone size={28} />
          </div>
          <span className="text-xs font-black uppercase tracking-widest text-indigo-200 mb-2">
            {subcategory ? subcategory.replace(/_/g, ' ') : (u.announcement_caps ?? 'Announcement')}
          </span>
          {title && (
            <p className="text-lg sm:text-xl font-black max-w-md leading-snug">{title}</p>
          )}
          <span className="mt-4 text-[11px] font-semibold px-3 py-1 rounded-full bg-white/10 border border-white/20 text-indigo-100">
            {u.verified_listing ?? 'Verified on HUNTIQ'}
          </span>
        </div>
      );
    }
    return (
      <div className="aspect-[4/3] bg-zinc-100 dark:bg-zinc-800 rounded-2xl flex items-center justify-center opacity-40">
        <p className="text-sm">{t.ui.no_images}</p>
      </div>
    );
  }

  // Determine if the current buyer can view images from this seller tier
  const sellerRank = TIER_RANK[sellerTier] ?? 0;
  const buyerRank = TIER_RANK[buyerTier] ?? 0;
  // Normal seller images are always visible; gold/premium seller images require matching buyer tier
  const canView = sellerRank === 0 || buyerRank >= sellerRank;

  const TierIcon = sellerTier === 'premium' ? Crown : Star;
  const tierLabel = sellerTier === 'premium' ? (t.tier?.premium ?? 'Premium') : (t.tier?.gold ?? 'Gold');
  const tierGradient = sellerTier === 'premium'
    ? 'from-purple-500 via-violet-500 to-indigo-500'
    : 'from-yellow-400 via-amber-400 to-orange-400';
  const tierShadow = sellerTier === 'premium' ? 'shadow-purple-500/30' : 'shadow-yellow-500/30';

  return (
    <div className="flex flex-col gap-3">
      {/* Main image */}
      <div className="relative w-full aspect-[4/3] rounded-2xl overflow-hidden bg-zinc-100 dark:bg-zinc-800">
        {canView ? (
          <Image
            src={resolveImageUrl(images[active].image_url)}
            alt={`${active + 1}`}
            fill
            unoptimized={false}
            className="object-cover"
            sizes="(max-width: 768px) 100vw, 50vw"
            priority
          />
        ) : (
          <>
            {/* Blurred image underneath */}
            <Image
              src={resolveImageUrl(images[active].image_url)}
              alt="locked"
              fill
              unoptimized={false}
              className="object-cover blur-xl scale-110 opacity-60"
              sizes="(max-width: 768px) 100vw, 50vw"
            />
            {/* Lock overlay */}
            <div className="absolute inset-0 flex flex-col items-center justify-center gap-3 bg-black/40 backdrop-blur-sm">
              <div className={`w-14 h-14 rounded-2xl bg-gradient-to-br ${tierGradient} flex items-center justify-center shadow-xl ${tierShadow}`}>
                <TierIcon size={24} className="text-white" />
              </div>
              <div className="text-center px-4">
                <p className="font-black text-white text-sm">
                  {sellerTier === 'premium' ? (u.tier_locked_premium ?? `${tierLabel}`) : (u.tier_locked_gold ?? `${tierLabel}`)}
                </p>
                <p className="text-white/70 text-xs mt-1">
                  {fmtTpl(u.tier_locked_image_overlay_tpl ?? 'Upgrade to {tier} to unlock these images', { tier: tierLabel })}
                </p>
              </div>
              <Link
                href={isBuyer ? '/buyer/upgrade' : '/buyer/register'}
                className={`flex items-center gap-1.5 text-xs font-black px-4 py-2 rounded-xl bg-gradient-to-r ${tierGradient} text-white shadow-lg ${tierShadow} hover:opacity-90 transition-all`}>
                <Lock size={11} />
                {isBuyer
                  ? fmtTpl(u.seller_upgrade_header_tpl ?? 'Upgrade to {tier}', { tier: tierLabel })
                  : (t.ui.apply ?? 'Register')}
              </Link>
            </div>
          </>
        )}

        {/* Tier badge on image (top-right) — only for gold/premium sellers */}
        {sellerRank > 0 && (
          <div className={`absolute top-2 right-2 flex items-center gap-1 text-[10px] font-black px-2 py-1 rounded-lg bg-gradient-to-r ${tierGradient} text-white shadow-md`}>
            <TierIcon size={9} />
            {tierLabel}
          </div>
        )}
      </div>

      {/* Thumbnails - Always display all images so the user can see and switch between them */}
      {images.length > 1 && (
        <div className="flex items-center gap-3 overflow-x-auto pb-1 pt-1 no-scrollbar">
          {images.map((img, i) => (
            <button
              key={img.id || i}
              type="button"
              onClick={() => canView && setActive(i)}
              className={`group relative shrink-0 w-16 h-16 md:w-20 md:h-20 rounded-2xl overflow-hidden border-2 transition-all cursor-pointer ${
                i === active
                  ? 'border-orange-500 ring-2 ring-orange-500/30 scale-105 shadow-md shadow-orange-500/20'
                  : 'border-zinc-200 dark:border-zinc-700 opacity-75 hover:opacity-100 hover:border-orange-300'
              } ${!canView ? 'cursor-not-allowed' : ''}`}
            >
              <Image
                src={resolveImageUrl(img.image_url)}
                alt={`Photo ${i + 1}`}
                fill
                unoptimized={false}
                className={`object-cover transition-transform group-hover:scale-105 ${!canView ? 'blur-sm' : ''}`}
                sizes="80px"
              />
              <span className="absolute bottom-1 right-1 bg-black/60 backdrop-blur-xs text-[9px] font-black font-mono text-white px-1.5 py-0.5 rounded-md leading-none">
                {i + 1}
              </span>
              {!canView && (
                <div className="absolute inset-0 flex items-center justify-center bg-black/30">
                  <Lock size={12} className="text-white" />
                </div>
              )}
            </button>
          ))}
        </div>
      )}
    </div>
  );
}
