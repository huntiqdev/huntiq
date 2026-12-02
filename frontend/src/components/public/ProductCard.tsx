'use client';
import { useState } from 'react';
import Image from 'next/image';
import Link from 'next/link';
import { Product } from '@/types';
import {
  MapPin, ShieldCheck, ShoppingBag, X,
  ChevronLeft, ChevronRight, Lock, Megaphone, ExternalLink,
} from 'lucide-react';
import { BuyModal } from '@/components/public/BuyModal';
import { useLocale } from '@/hooks/useLocale';
import { useAuth } from '@/context/AuthContext';
import { resolveImageUrl, isUnoptimized } from '@/lib/utils/imageUrl';
import { resolveCategoryTitle } from '@/lib/taxonomy';
import { LocationDistanceBadge } from '@/components/location/LocationDistanceBadge';
import { fmtTpl } from '@/lib/i18n';

interface Props { product: Product }

function safeExternalHref(raw?: string): string | null {
  if (!raw) return null;
  const trimmed = raw.trim();
  if (!trimmed || /^(javascript|data|vbscript|file):/i.test(trimmed)) return null;
  try {
    const u = new URL(trimmed.startsWith('http') ? trimmed : `https://${trimmed}`);
    return u.protocol === 'http:' || u.protocol === 'https:' ? u.toString() : null;
  } catch {
    return null;
  }
}

// ── Tier badge helpers ────────────────────────────────────────────────────────
const TIER_BADGE: Record<string, { label: string; cls: string }> = {
  gold: { label: 'G', cls: 'bg-yellow-500 text-white' },
  premium: { label: 'P', cls: 'bg-purple-600 text-white' },
  ultra: { label: 'U', cls: 'bg-emerald-600 text-white' },
};

// ── Tier indicator helpers for restricted specifications ──────────────────────
function TierSpecBadge({ tier, label }: { tier?: string; label?: string }) {
  if (!tier || tier === 'normal') return null;
  const isGold = tier === 'gold';
  return (
    <div
      className={`absolute top-1 right-1 z-10 px-1.5 py-0.5 rounded text-[8px] font-black uppercase tracking-wider flex items-center gap-0.5 shadow-sm ${isGold
        ? 'bg-amber-500 text-white'
        : 'bg-purple-600 text-white'
        }`}
    >
      <Lock size={7} />
      <span>{label ?? (isGold ? 'Gold' : 'Premium')}</span>
    </div>
  );
}

// ── Detail Drawer ─────────────────────────────────────────────────────────────
function DetailDrawer({ product, onClose, onBuy }: {
  product: Product; onClose: () => void; onBuy: () => void;
}) {
  const { t, locale } = useLocale();
  const u = t.ui as any;
  const tierDict = t.tier as any;
  const images = product.images ?? [];
  const [imgIdx, setImgIdx] = useState(0);
  const total = images.length;
  const sellerTier = product.seller_tier;

  return (
    <div className="fixed inset-0 z-50 flex items-end sm:items-center justify-center p-0 sm:p-4">
      <div className="absolute inset-0 bg-black/70 backdrop-blur-sm" onClick={onClose} />
      <div className="relative z-10 w-full sm:max-w-lg bg-[var(--color-surface)] border border-[var(--color-border)] rounded-t-3xl sm:rounded-3xl overflow-hidden shadow-2xl max-h-[90dvh] flex flex-col">

        {/* Mobile Grab Handle Bar */}
        <div className="w-12 h-1.5 rounded-full bg-zinc-300 dark:bg-zinc-700 mx-auto my-2.5 sm:hidden shrink-0" />

        {/* Image / Typographic Announcement Banner */}
        <div className="relative aspect-[4/3] bg-zinc-100 dark:bg-zinc-800 shrink-0">
          {images.length > 0 ? (
            <Image src={resolveImageUrl(images[imgIdx]?.image_url)}
              alt={product.title} fill
              unoptimized={isUnoptimized(resolveImageUrl(images[imgIdx]?.image_url))}
              className="object-cover"
              sizes="(max-width: 640px) 100vw, 512px" />
          ) : product.listing_type === 'announce' ? (
            <div className="absolute inset-0 bg-gradient-to-br from-indigo-600 via-blue-700 to-slate-900 p-6 flex flex-col justify-center items-center text-center text-white">
              <div className="w-12 h-12 rounded-2xl bg-white/15 flex items-center justify-center mb-3">
                <Megaphone size={24} />
              </div>
              <p className="text-[11px] font-black uppercase tracking-widest text-indigo-200 mb-1">
                {product.subcategory ? product.subcategory.replace(/_/g, ' ') : (u.announcement_caps ?? 'Announcement')}
              </p>
              <p className="text-base font-black line-clamp-2 max-w-sm">{product.title}</p>
            </div>
          ) : (
            <div className="absolute inset-0 flex items-center justify-center opacity-20">
              <ShoppingBag size={48} />
            </div>
          )}
          <TierSpecBadge
            tier={product.required_buyer_tier}
            label={product.required_buyer_tier === 'gold' ? (tierDict?.gold ?? 'Gold') : (tierDict?.premium ?? 'Premium')}
          />

          {total > 1 && (
            <>
              <button onClick={e => { e.stopPropagation(); setImgIdx(i => (i - 1 + total) % total); }}
                className="absolute left-2 top-1/2 -translate-y-1/2 w-8 h-8 rounded-full bg-black/40 text-white flex items-center justify-center hover:bg-black/60 transition-colors tap-bounce active:scale-90">
                <ChevronLeft size={18} />
              </button>
              <button onClick={e => { e.stopPropagation(); setImgIdx(i => (i + 1) % total); }}
                className="absolute right-2 top-1/2 -translate-y-1/2 w-8 h-8 rounded-full bg-black/40 text-white flex items-center justify-center hover:bg-black/60 transition-colors tap-bounce active:scale-90">
                <ChevronRight size={18} />
              </button>
              <div className="absolute bottom-2 left-1/2 -translate-x-1/2 flex gap-1.5">
                {images.map((_, i) => (
                  <button key={i} onClick={e => { e.stopPropagation(); setImgIdx(i); }}
                    className={`h-1.5 rounded-full transition-all ${i === imgIdx ? 'bg-white w-5' : 'bg-white/50 w-1.5'}`} />
                ))}
              </div>
            </>
          )}

          <button onClick={onClose}
            className="absolute top-3 right-3 w-8 h-8 rounded-full bg-black/40 text-white flex items-center justify-center hover:bg-black/60 transition-colors tap-bounce active:scale-90">
            <X size={16} />
          </button>
          <div className={`absolute top-3 left-3 text-white px-3 py-1 rounded-full text-sm font-black shadow-lg ${
            product.listing_type === 'rent' ? 'bg-teal-600' : product.listing_type === 'announce' ? 'bg-indigo-600' : 'bg-orange-600'
          }`}>
            {product.listing_type === 'rent' && product.rental_price != null
              ? `ETB ${product.rental_price.toLocaleString()}/${product.rental_duration_unit || 'mo'}`
              : (product.listing_type === 'announce' && (!product.price || product.price <= 0)) || product.price === 1
              ? (u.contact_apply ?? 'Contact / Apply')
              : `ETB ${(product.price ?? 0).toLocaleString()}`}
          </div>
        </div>

        {/* Info */}
        <div className="overflow-y-auto p-5 flex flex-col gap-3 flex-1">
          <div className="flex flex-wrap gap-1.5">
            {product.category && (
              <span className="text-[10px] font-black uppercase tracking-widest text-orange-600 bg-orange-600/10 px-2.5 py-1 rounded-lg">
                {product.category.name}
              </span>
            )}
            {product.subcategory && (
              <span className="text-[10px] font-black uppercase tracking-widest text-purple-600 bg-purple-600/10 px-2.5 py-1 rounded-lg">
                {(product as any).category && product.listing_type !== 'announce'
                  ? resolveCategoryTitle((product as any).category, locale)
                  : product.subcategory.replace(/_/g, ' ')}
              </span>
            )}
            {product.listing_type !== 'announce' && (
              <span className="text-[10px] font-black uppercase tracking-widest bg-zinc-100 dark:bg-zinc-800 px-2.5 py-1 rounded-lg capitalize">
                {(t.ui as any)?.[`condition_${product.condition}`] ?? product.condition.replace(/_/g, ' ')}
              </span>
            )}
            <span className="text-[10px] font-black uppercase tracking-widest text-blue-600 bg-blue-600/10 px-2.5 py-1 rounded-lg flex items-center gap-1">
              <ShieldCheck size={10} /> {t.ui.verified}
            </span>
          </div>

          <h2 className="text-lg font-black leading-tight text-zinc-900 dark:text-zinc-100">{product.title}</h2>

          <LocationDistanceBadge
            latitude={product.latitude}
            longitude={product.longitude}
            locationText={[product.location?.woreda, product.location?.subcity, product.location?.region].filter(Boolean).join(', ') || 'Ethiopia'}
          />

          {product.description && (
            <p className="text-xs sm:text-sm leading-relaxed text-zinc-600 dark:text-zinc-300 opacity-90">{product.description}</p>
          )}

          {(product.custom_url || product.social_links?.linkedin || product.social_links?.portfolio || product.social_links?.application_url) && (
            <div className="flex flex-wrap gap-2">
              {safeExternalHref(product.custom_url) && (
                <a
                  href={safeExternalHref(product.custom_url)!}
                  target="_blank"
                  rel="noopener noreferrer nofollow"
                  onClick={e => e.stopPropagation()}
                  className="inline-flex items-center gap-1.5 text-xs font-bold text-indigo-800 dark:text-indigo-200 bg-indigo-50 dark:bg-indigo-950/40 px-3 py-1.5 rounded-xl border border-indigo-200 dark:border-indigo-800/50 hover:bg-indigo-100 transition-colors w-fit"
                >
                  <span>{u.official_website ?? 'Official Website'}</span>
                  <ExternalLink size={11} />
                </a>
              )}
              {safeExternalHref(product.social_links?.linkedin) && (
                <a
                  href={safeExternalHref(product.social_links?.linkedin)!}
                  target="_blank"
                  rel="noopener noreferrer nofollow"
                  onClick={e => e.stopPropagation()}
                  className="inline-flex items-center gap-1.5 text-xs font-bold text-blue-800 dark:text-blue-200 bg-blue-50 dark:bg-blue-950/40 px-3 py-1.5 rounded-xl border border-blue-200 dark:border-blue-800/50 hover:bg-blue-100 transition-colors w-fit"
                >
                  <span>{u.linkedin_profile ?? 'LinkedIn'}</span>
                  <ExternalLink size={11} />
                </a>
              )}
              {safeExternalHref(product.social_links?.portfolio) && (
                <a
                  href={safeExternalHref(product.social_links?.portfolio)!}
                  target="_blank"
                  rel="noopener noreferrer nofollow"
                  onClick={e => e.stopPropagation()}
                  className="inline-flex items-center gap-1.5 text-xs font-bold text-emerald-800 dark:text-emerald-200 bg-emerald-50 dark:bg-emerald-950/40 px-3 py-1.5 rounded-xl border border-emerald-200 dark:border-emerald-800/50 hover:bg-emerald-100 transition-colors w-fit"
                >
                  <span>{u.portfolio_samples ?? 'Portfolio'}</span>
                  <ExternalLink size={11} />
                </a>
              )}
              {safeExternalHref(product.social_links?.application_url) && (
                <a
                  href={safeExternalHref(product.social_links?.application_url)!}
                  target="_blank"
                  rel="noopener noreferrer nofollow"
                  onClick={e => e.stopPropagation()}
                  className="inline-flex items-center gap-1.5 text-xs font-bold text-amber-800 dark:text-amber-200 bg-amber-50 dark:bg-amber-950/40 px-3 py-1.5 rounded-xl border border-amber-200 dark:border-amber-800/50 hover:bg-amber-100 transition-colors w-fit"
                >
                  <span>{u.apply_register ?? 'Apply / Register'}</span>
                  <ExternalLink size={11} />
                </a>
              )}
            </div>
          )}
        </div>

        {/* Pinned Priority Action Bar */}
        <div className="shrink-0 p-4 border-t border-zinc-100 dark:border-zinc-800 bg-white/95 dark:bg-zinc-900/95 backdrop-blur flex gap-3 pb-[max(16px,env(safe-area-inset-bottom,16px))]">
          <button type="button" onClick={onBuy}
            className={`flex-1 text-white rounded-2xl py-3 font-bold text-sm flex items-center justify-center gap-2 transition-all tap-bounce active:scale-95 shadow-md ${product.listing_type === 'rent'
              ? 'bg-teal-600 hover:bg-teal-700 shadow-teal-600/25'
              : product.listing_type === 'announce'
              ? 'bg-indigo-600 hover:bg-indigo-700 shadow-indigo-600/25'
              : 'bg-[#1769E0] hover:bg-[#1055BD] shadow-[#1769E0]/25'
              }`}>
            <ShoppingBag size={16} />
            {product.listing_type === 'rent'
              ? (t.ui.rent_now ?? 'Rent / Contact Landlord')
              : product.listing_type === 'announce'
              ? (u.contact_apply ?? 'Contact / Apply')
              : t.ui.buy_now}
          </button>
          <Link href={`/products/${product.id}`}
            className="px-4 py-3 rounded-2xl border border-zinc-200 dark:border-zinc-700 font-bold text-sm hover:bg-zinc-50 dark:hover:bg-zinc-800 transition-colors tap-bounce active:scale-95 flex items-center justify-center">
            {t.ui.details}
          </Link>
        </div>
      </div>
    </div>
  );
}

// ── Card ──────────────────────────────────────────────────────────────────────
function expiryDaysLeft(expiresAt?: string): number | null {
  if (!expiresAt) return null;
  const diff = new Date(expiresAt).getTime() - Date.now();
  if (diff <= 0) return 0;
  return Math.ceil(diff / 86_400_000);
}

export function ProductCard({ product }: Props) {
  const { t } = useLocale();
  const u = t.ui as any;
  const tierDict = t.tier as any;
  const [imgIdx, setImgIdx] = useState(0);
  const [detailOpen, setDetailOpen] = useState(false);
  const [buyOpen, setBuyOpen] = useState(false);
  const sellerTier = product.seller_tier;
  const tierBadge = sellerTier ? TIER_BADGE[sellerTier] : null;
  const daysLeft = expiryDaysLeft(product.expires_at);

  const images = product.images ?? [];
  const total = Math.min(images.length, 3);
  const thumb = resolveImageUrl(images[imgIdx]?.image_url);

  return (
    <>
      {/* Card — smartphone thumb-friendly, tactile bounce */}
      <div
        className="group relative hq-card-interactive rounded-xl sm:rounded-2xl overflow-hidden flex flex-col cursor-pointer tap-bounce"
        onClick={() => setDetailOpen(true)}
      >
        {/* Image / Typographic Announcement Card */}
        <div className="relative aspect-square bg-slate-100 dark:bg-slate-800 overflow-hidden">
          {images.length === 0 && product.listing_type === 'announce' ? (
            <div className="absolute inset-0 bg-gradient-to-br from-indigo-600 via-blue-700 to-slate-900 p-3 flex flex-col justify-center items-center text-center text-white">
              <Megaphone size={26} className="mb-1.5 text-indigo-200 shrink-0" />
              <span className="text-[9px] sm:text-[10px] font-black uppercase tracking-wider text-indigo-200 line-clamp-1 mb-0.5">
                {product.subcategory ? product.subcategory.replace(/_/g, ' ') : (u.announcement_caps ?? 'Announcement')}
              </span>
              <span className="text-[11px] sm:text-xs font-extrabold line-clamp-2 leading-snug">
                {product.title}
              </span>
            </div>
          ) : (
            <Image
              src={thumb}
              alt={product.title}
              fill
              unoptimized={isUnoptimized(thumb)}
              className="object-cover transition-transform duration-500 group-hover:scale-105"
              sizes="(max-width: 640px) 33vw, (max-width: 1024px) 25vw, 16vw"
            />
          )}
          <TierSpecBadge
            tier={product.required_buyer_tier}
            label={product.required_buyer_tier === 'gold' ? (tierDict?.gold ?? 'Gold') : (tierDict?.premium ?? 'Premium')}
          />

          {/* Price — bottom left with high contrast shadow */}
          <div className="absolute bottom-0 left-0 right-0 bg-gradient-to-t from-black/80 via-black/40 to-transparent px-1.5 pb-1 pt-4 sm:px-2.5 sm:pb-2 sm:pt-6">
            <p className="text-white text-[10px] sm:text-sm font-black leading-tight drop-shadow-md truncate">
              {product.listing_type === 'rent' && product.rental_price != null
                ? `ETB ${product.rental_price >= 1000 ? `${(product.rental_price / 1000).toFixed(product.rental_price % 1000 === 0 ? 0 : 1)}k` : product.rental_price.toLocaleString()}/${product.rental_duration_unit || 'mo'}`
                : (product.listing_type === 'announce' && (!product.price || product.price <= 0)) || product.price === 1
                ? (u.contact_apply ?? 'Contact / Apply')
                : `ETB ${(product.price ?? 0) >= 1000
                    ? `${((product.price ?? 0) / 1000).toFixed((product.price ?? 0) % 1000 === 0 ? 0 : 1)}k`
                    : (product.price ?? 0).toLocaleString()}`}
            </p>
          </div>

          {/* Activity Badge — top left */}
          <div className={`absolute top-1.5 sm:top-2 left-1.5 sm:left-2 text-white text-[9px] sm:text-[10px] font-black px-1.5 sm:px-2 py-0.5 rounded-full flex items-center gap-1 leading-none shadow-sm tracking-wide ${
            product.listing_type === 'rent' ? 'bg-teal-600 shadow-teal-600/30'
            : product.listing_type === 'announce' ? 'bg-indigo-600 shadow-indigo-600/30'
            : 'bg-[#1769E0] shadow-[#1769E0]/30'
          }`}>
            <ShoppingBag size={9} className="shrink-0" />
            {product.listing_type === 'rent' ? (u.badge_rent ?? 'RENT') : product.listing_type === 'announce' ? (u.badge_announce ?? 'ANNOUNCE') : (u.badge_sale ?? 'SALE')}
          </div>

          {/* Trending Badge */}
          {((product.view_count && product.view_count >= 5) || product.seller_tier === 'ultra' || product.seller_tier === 'premium' || product.seller_tier === 'gold') && (
            <div className="hidden sm:flex absolute top-2 left-16 bg-gradient-to-r from-amber-500 to-orange-500 text-white text-[9px] font-black px-1.5 py-0.5 rounded-full items-center gap-0.5 leading-none shadow-sm tracking-wide">
              <span>🔥</span>
              <span>{u.badge_trending ?? 'Trending'}</span>
            </div>
          )}

          {/* Publisher Intermediary / Broker Badge */}
          {product.publisher_role && product.publisher_role !== 'owner' && (
            <div className="hidden sm:block absolute top-2 right-14 bg-indigo-600/95 text-white text-[9px] font-black px-1.5 py-0.5 rounded uppercase tracking-wider shadow-sm">
              {product.publisher_role === 'broker_agent' ? 'BROKER' : product.publisher_role === 'representative' ? 'AGENT' : product.publisher_role === 'government_officer' ? 'GOV' : 'PARTNER'}
            </div>
          )}

          {/* Tier badge — just below sale badge */}
          {tierBadge && (
            <div className={`absolute top-7 left-1.5 sm:left-2 w-4 h-4 rounded-full flex items-center justify-center text-[9px] font-black shadow-sm ${tierBadge.cls}`}>
              {tierBadge.label}
            </div>
          )}

          {/* Condition — top right for physical sale/rent items only */}
          {product.listing_type !== 'announce' && (
            <div className={`absolute ${product.required_buyer_tier && product.required_buyer_tier !== 'normal' ? 'top-6 sm:top-7 right-1.5 sm:right-2' : 'top-1.5 sm:top-2 right-1.5 sm:right-2'} bg-slate-900/75 backdrop-blur-sm text-white text-[9px] sm:text-[10px] font-bold px-1.5 py-0.5 rounded-md capitalize leading-none shadow-sm`}>
              {product.condition === 'new' ? (u.badge_new ?? u.condition_new ?? 'New') : (u.badge_used ?? u.condition_used ?? 'Used')}
            </div>
          )}

          {/* Expiry warning — bottom right, only when ≤3 days left */}
          {daysLeft !== null && daysLeft <= 3 && (
            <div className="absolute bottom-7 right-2 bg-red-600/90 text-white text-[8px] font-black px-1.5 py-0.5 rounded leading-none shadow-sm">
              {daysLeft === 0 ? (u.expires_today ?? 'Expires today') : fmtTpl(u.days_left_tpl ?? '{days}d left', { days: daysLeft })}
            </div>
          )}

          {/* Image dots — only if multiple */}
          {total > 1 && (
            <div className="absolute bottom-7 left-1/2 -translate-x-1/2 flex gap-1">
              {Array.from({ length: total }).map((_, i) => (
                <button key={i}
                  onClick={e => { e.stopPropagation(); setImgIdx(i); }}
                  className={`h-1 rounded-full transition-all ${i === imgIdx ? 'bg-white w-3.5' : 'bg-white/50 w-1'}`} />
              ))}
            </div>
          )}
        </div>

        {/* Body — smartphone readable typography */}
        <div className="p-1.5 sm:p-2.5 flex flex-col gap-0.5 sm:gap-1">
          <p className="text-[10px] sm:text-xs font-semibold leading-tight line-clamp-1 sm:line-clamp-2 text-slate-900 dark:text-slate-100 group-hover:text-[#1769E0] dark:group-hover:text-[#38A5FF] transition-colors">
            {product.title}
          </p>
          <div className="flex items-center justify-between text-[9px] sm:text-[11px] text-zinc-500 dark:text-zinc-400">
            {product.location ? (
              <LocationDistanceBadge
                latitude={product.latitude}
                longitude={product.longitude}
                locationText={product.location.woreda ?? product.location.subcity ?? product.location.region ?? 'Ethiopia'}
                className="text-[9px] sm:text-[11px] truncate max-w-[55px] sm:max-w-none"
              />
            ) : <span />}
            {product.view_count !== undefined && product.view_count > 0 && (
              <span className="text-[8px] sm:text-[10px] text-zinc-400 dark:text-zinc-500 font-bold flex items-center gap-0.5 ml-auto shrink-0">
                👁️ {product.view_count}
              </span>
            )}
          </div>
        </div>
      </div>

      {detailOpen && (
        <DetailDrawer product={product} onClose={() => setDetailOpen(false)}
          onBuy={() => { setDetailOpen(false); setBuyOpen(true); }} />
      )}
      {buyOpen && <BuyModal product={product} onClose={() => setBuyOpen(false)} />}
    </>
  );
}
