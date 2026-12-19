import { notFound } from 'next/navigation';
import { api } from '@/lib/api';
import { Product } from '@/types';
import { ImageGallery } from '@/components/public/ImageGallery';
import { BuyButton } from '@/components/public/BuyButton';
import { ContactOwnerButton } from '@/components/public/ContactOwnerButton';
import Link from 'next/link';
import { MapPin, ShieldCheck, Navigation, ShieldAlert, Globe, Sparkles, ExternalLink } from 'lucide-react';
import { ClientLabel } from '@/components/public/ClientLabel';
import { ClientProductBadges } from '@/components/public/ClientProductBadges';
import CategoryBreadcrumbs from '@/components/category/CategoryBreadcrumbs';
import { ProductAttributes } from '@/components/public/ProductAttributes';
import { LocationDistanceBadge } from '@/components/location/LocationDistanceBadge';

export const dynamic = 'force-dynamic';

interface Props { params: Promise<{ id: string }> }

function safeExternalUrl(raw?: string): string | null {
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

export default async function ProductDetailPage({ params }: Props) {
  const { id } = await params;
  const numId = Number(id);
  if (!numId || isNaN(numId) || numId <= 0) {
    notFound();
  }
  let product: Product;
  try { product = await api.getProduct(numId); }
  catch (err: any) {
    // Only treat a real 404 as not-found; let other errors surface
    if (err?.status === 404 || err?.message?.toLowerCase().includes('not found')) notFound();
    throw err;
  }

  const images = product.images ?? [];
  const lat = product.latitude;
  const lng = product.longitude;
  // Parse as floats and validate range to prevent URL injection from seller-supplied coords
  const safeLat = lat != null ? parseFloat(String(lat)) : null;
  const safeLng = lng != null ? parseFloat(String(lng)) : null;
  const hasCoords =
    safeLat != null && safeLng != null &&
    isFinite(safeLat) && isFinite(safeLng) &&
    safeLat >= -90 && safeLat <= 90 &&
    safeLng >= -180 && safeLng <= 180;
  const mapsUrl = hasCoords
    ? `https://www.google.com/maps?q=${safeLat},${safeLng}`
    : null;
  // Embed URL for the iframe (no API key needed for basic embed)
  const embedUrl = hasCoords
    ? `https://maps.google.com/maps?q=${safeLat},${safeLng}&z=16&output=embed`
    : null;

  const condition = product.condition ?? '';

  return (
    <div className="max-w-5xl mx-auto px-4 pt-6 pb-24 md:py-8">
      {/* Breadcrumbs */}
      {(product as any).category_hierarchy_id && (
        <div className="mb-4">
          <CategoryBreadcrumbs categoryId={(product as any).category_hierarchy_id} />
        </div>
      )}

      <div className="grid md:grid-cols-2 gap-6 md:gap-8">
        {/* Gallery */}
        <div className="flex flex-col gap-4">
          <ImageGallery
            images={images}
            sellerTier={product.seller_tier ?? 'normal'}
            listingType={product.listing_type}
            subcategory={product.subcategory}
            title={product.title}
          />

          {/* Google Maps embed — only for Gold/Premium sellers with coords */}
          {embedUrl && (
            <div className="rounded-2xl overflow-hidden border border-zinc-200 dark:border-zinc-700 shadow-sm">
              <div className="flex items-center justify-between px-3 py-2 bg-zinc-50 dark:bg-zinc-800 border-b border-zinc-200 dark:border-zinc-700">
                <div className="flex items-center gap-1.5 text-xs font-bold text-zinc-600 dark:text-zinc-300">
                  <MapPin size={12} className="text-orange-500" />
                  <ClientLabel k="ui.exact_location" />
                </div>
                <a
                  href={mapsUrl!}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="flex items-center gap-1 text-[10px] font-black text-orange-600 hover:text-orange-500 transition-colors"
                >
                  <Navigation size={10} /> <ClientLabel k="ui.open_in_maps" />
                </a>
              </div>
              <iframe
                src={embedUrl}
                width="100%"
                height="220"
                style={{ border: 0 }}
                allowFullScreen
                loading="lazy"
                referrerPolicy="no-referrer-when-downgrade"
                title="Product location map"
              />
            </div>
          )}
        </div>

        {/* Info */}
        <div className="flex flex-col gap-4">
          {/* Badges */}
          <div className="flex flex-wrap items-center gap-2">
            {product.category && (
              <span className="text-[10px] font-black uppercase tracking-widest text-orange-600 bg-orange-600/10 px-2 py-1 rounded-lg">
                {product.category.name}
              </span>
            )}
            <ClientProductBadges
              categorySlug={product.category?.slug ?? ''}
              subcategory={product.subcategory}
              item={product.item}
              condition={product.listing_type === 'announce' ? '' : condition}
            />
            {product.custom_model_name && (
              <span className="text-[10px] font-black uppercase tracking-wider text-purple-600 bg-purple-600/10 px-2 py-1 rounded-lg">
                {product.custom_model_name}
              </span>
            )}
            <span className={`text-[10px] font-black uppercase tracking-widest px-2 py-1 rounded-lg ${
              product.listing_type === 'rent' ? 'text-teal-700 bg-teal-600/10'
              : product.listing_type === 'announce' ? 'text-indigo-700 bg-indigo-600/10'
              : 'text-[#1769E0] bg-[#1769E0]/10'
            }`}>
              {product.listing_type === 'rent' ? <ClientLabel k="ui.for_rent_caps" /> : product.listing_type === 'announce' ? <ClientLabel k="ui.announcement_caps" /> : <ClientLabel k="ui.for_sale_caps" />}
            </span>
            <span className="text-[10px] font-black uppercase tracking-widest text-blue-600 bg-blue-600/10 px-2 py-1 rounded-lg flex items-center gap-1">
              <ShieldCheck size={11} /><ClientLabel k="ui.verified_listing" />
            </span>
          </div>

          <h1 className="text-xl md:text-2xl font-black leading-tight">{product.title}</h1>

          <div className={`text-2xl md:text-3xl font-black ${
            product.listing_type === 'rent' ? 'text-teal-600'
            : product.listing_type === 'announce' ? 'text-indigo-600'
            : 'text-orange-600'
          }`}>
            {product.listing_type === 'rent' && product.rental_price != null
              ? `ETB ${product.rental_price.toLocaleString()} / ${product.rental_duration_value || 1} ${product.rental_duration_unit || 'month'}`
              : product.listing_type === 'announce' && (!product.price || product.price <= 0)
              ? <ClientLabel k="ui.contact_apply" />
              : `ETB ${product.price != null ? product.price.toLocaleString() : '—'}`}
          </div>

          {/* Location & Interactive Distance Check */}
          <div className="flex flex-col gap-1.5 py-1">
            <LocationDistanceBadge
              latitude={product.latitude}
              longitude={product.longitude}
              locationText={[product.location?.woreda, product.location?.subcity, product.location?.zone, product.location?.region].filter(Boolean).join(', ') || 'Ethiopia'}
            />
            {product.kebele && (
              <p className="text-xs opacity-60 pl-2">📍 Kebele: {product.kebele}</p>
            )}
            {product.specific_area && (
              <p className="text-xs opacity-60 pl-2">🏢 Specific Area: {product.specific_area}</p>
            )}
          </div>

          {product.description && (
            <div>
              <p className="text-xs font-black uppercase tracking-wider opacity-50 mb-1.5">
                <ClientLabel k="ui.description" />
              </p>
              <p className="text-sm leading-relaxed opacity-80">{product.description}</p>
            </div>
          )}

          {/* Dynamic product attributes (specs) with server-enforced tier gating */}
          <ProductAttributes
            productId={product.id}
            requiredBuyerTier={product.required_buyer_tier}
            specificationsLocked={product.specifications_locked}
          />

          {/* Merchant Channels & Announcement Reference Links */}
          {(() => {
            const safeWebsite = safeExternalUrl(product.custom_url || product.social_links?.website);
            const safeLinkedin = safeExternalUrl(product.social_links?.linkedin);
            const safePortfolio = safeExternalUrl(product.social_links?.portfolio);
            const safeApplyUrl = safeExternalUrl(product.social_links?.application_url);
            const safeTelegram = product.social_links?.telegram
              ? safeExternalUrl(product.social_links.telegram.startsWith('http') ? product.social_links.telegram : `https://t.me/${product.social_links.telegram.replace('@', '')}`)
              : null;
            const safeYoutube = product.social_links?.youtube
              ? safeExternalUrl(product.social_links.youtube.startsWith('http') ? product.social_links.youtube : `https://youtube.com/${product.social_links.youtube.startsWith('@') ? product.social_links.youtube : '@' + product.social_links.youtube}`)
              : null;
            const safeTiktok = product.social_links?.tiktok
              ? safeExternalUrl(product.social_links.tiktok.startsWith('http') ? product.social_links.tiktok : `https://tiktok.com/@${product.social_links.tiktok.replace('@', '')}`)
              : null;

            const hasAny = Boolean(safeWebsite || safeLinkedin || safePortfolio || safeApplyUrl || safeTelegram || safeYoutube || safeTiktok);
            if (!hasAny) return null;

            const isAnnounce = product.listing_type === 'announce';
            return (
              <div className={`p-3.5 rounded-2xl border space-y-2.5 ${
                isAnnounce
                  ? 'border-indigo-300 dark:border-indigo-700/60 bg-indigo-50/50 dark:bg-indigo-950/20'
                  : 'border-amber-300 dark:border-amber-700/60 bg-gradient-to-br from-amber-50/70 to-yellow-50/30 dark:from-amber-950/20 dark:to-yellow-950/10'
              }`}>
                <div className="flex items-center justify-between gap-2">
                  <div className={`flex items-center gap-1.5 text-xs font-black uppercase tracking-wider ${
                    isAnnounce ? 'text-indigo-800 dark:text-indigo-300' : 'text-amber-800 dark:text-amber-300'
                  }`}>
                    {isAnnounce ? <Globe size={14} className="text-indigo-600 dark:text-indigo-400" /> : <Sparkles size={14} className="text-amber-600 dark:text-amber-400" />}
                    <span>{isAnnounce ? <ClientLabel k="ui.reference_application_links" /> : <ClientLabel k="ui.verified_merchant_channels" />}</span>
                  </div>
                  {!isAnnounce && product.seller_tier && product.seller_tier !== 'normal' && (
                    <span className={`text-[10px] font-black uppercase px-2 py-0.5 rounded-full text-white shadow-sm ${
                      product.seller_tier === 'ultra' ? 'bg-emerald-600' : product.seller_tier === 'premium' ? 'bg-purple-600' : 'bg-amber-500'
                    }`}>
                      {product.seller_tier === 'ultra'
                        ? (product.seller_tier.toUpperCase())
                        : <ClientLabel k={product.seller_tier === 'premium' ? 'tier.premium' : 'tier.gold'} />}
                    </span>
                  )}
                </div>
                <div className="flex flex-wrap items-center gap-2">
                  {safeWebsite && (
                    <a
                      href={safeWebsite}
                      target="_blank"
                      rel="noopener noreferrer nofollow"
                      className="flex items-center gap-1.5 text-xs font-bold text-indigo-900 dark:text-indigo-200 bg-white/80 dark:bg-zinc-800/80 hover:bg-white dark:hover:bg-zinc-800 px-3 py-1.5 rounded-xl border border-indigo-200 dark:border-indigo-800/60 shadow-xs transition-colors"
                    >
                      <Globe size={13} className="text-indigo-600 shrink-0" />
                      <span><ClientLabel k="ui.official_website" /></span>
                      <ExternalLink size={11} className="opacity-60" />
                    </a>
                  )}
                  {safeLinkedin && (
                    <a
                      href={safeLinkedin}
                      target="_blank"
                      rel="noopener noreferrer nofollow"
                      className="flex items-center gap-1.5 text-xs font-bold text-blue-900 dark:text-blue-200 bg-blue-50 dark:bg-blue-950/50 hover:bg-blue-100 px-3 py-1.5 rounded-xl border border-blue-200 dark:border-blue-800/60 transition-colors"
                    >
                      <span><ClientLabel k="ui.linkedin_profile" /></span>
                      <ExternalLink size={11} className="opacity-60" />
                    </a>
                  )}
                  {safePortfolio && (
                    <a
                      href={safePortfolio}
                      target="_blank"
                      rel="noopener noreferrer nofollow"
                      className="flex items-center gap-1.5 text-xs font-bold text-emerald-900 dark:text-emerald-200 bg-emerald-50 dark:bg-emerald-950/50 hover:bg-emerald-100 px-3 py-1.5 rounded-xl border border-emerald-200 dark:border-emerald-800/60 transition-colors"
                    >
                      <span><ClientLabel k="ui.portfolio_samples" /></span>
                      <ExternalLink size={11} className="opacity-60" />
                    </a>
                  )}
                  {safeApplyUrl && (
                    <a
                      href={safeApplyUrl}
                      target="_blank"
                      rel="noopener noreferrer nofollow"
                      className="flex items-center gap-1.5 text-xs font-bold text-amber-900 dark:text-amber-200 bg-amber-50 dark:bg-amber-950/50 hover:bg-amber-100 px-3 py-1.5 rounded-xl border border-amber-200 dark:border-amber-800/60 transition-colors"
                    >
                      <span><ClientLabel k="ui.apply_register" /></span>
                      <ExternalLink size={11} className="opacity-60" />
                    </a>
                  )}
                  {safeTelegram && product.social_links?.telegram && (
                    <a
                      href={safeTelegram}
                      target="_blank"
                      rel="noopener noreferrer nofollow"
                      className="flex items-center gap-1.5 text-xs font-bold text-sky-800 dark:text-sky-200 bg-sky-50 dark:bg-sky-950/50 hover:bg-sky-100 dark:hover:bg-sky-900/60 px-3 py-1.5 rounded-xl border border-sky-200 dark:border-sky-800/60 transition-colors"
                    >
                      <span>Telegram: {product.social_links.telegram}</span>
                      <ExternalLink size={11} className="opacity-60" />
                    </a>
                  )}
                  {safeYoutube && product.social_links?.youtube && (
                    <a
                      href={safeYoutube}
                      target="_blank"
                      rel="noopener noreferrer nofollow"
                      className="flex items-center gap-1.5 text-xs font-bold text-red-800 dark:text-red-200 bg-red-50 dark:bg-red-950/50 hover:bg-red-100 dark:hover:bg-red-900/60 px-3 py-1.5 rounded-xl border border-red-200 dark:border-red-800/60 transition-colors"
                    >
                      <span>YouTube: {product.social_links.youtube}</span>
                      <ExternalLink size={11} className="opacity-60" />
                    </a>
                  )}
                  {safeTiktok && product.social_links?.tiktok && (
                    <a
                      href={safeTiktok}
                      target="_blank"
                      rel="noopener noreferrer nofollow"
                      className="flex items-center gap-1.5 text-xs font-bold text-zinc-900 dark:text-zinc-100 bg-zinc-100 dark:bg-zinc-800 hover:bg-zinc-200 dark:hover:bg-zinc-700 px-3 py-1.5 rounded-xl border border-zinc-200 dark:border-zinc-700 transition-colors"
                    >
                      <span>TikTok: {product.social_links.tiktok}</span>
                      <ExternalLink size={11} className="opacity-60" />
                    </a>
                  )}
                </div>
                {isAnnounce && (
                  <p className="text-[11px] text-zinc-500 dark:text-zinc-400">
                    <ClientLabel k="ui.external_url_disclaimer" />
                  </p>
                )}
              </div>
            );
          })()}

          <BuyButton product={product} />
          <ContactOwnerButton product={product} />

          {/* Brokerage & Publisher Transparency */}
          <div className="mt-2 p-3.5 rounded-xl border border-blue-500/20 bg-blue-500/5 text-blue-900 dark:text-blue-200">
            <div className="flex items-center justify-between gap-2 mb-1.5 font-bold text-xs">
              <div className="flex items-center gap-2">
                <ShieldCheck size={15} className="text-blue-600 dark:text-blue-400 shrink-0" />
                <span className="uppercase tracking-wider font-black text-[11px]">
                  {product.publisher_role === 'broker_agent'
                    ? <ClientLabel k="ui.broker_intermediary_listing" />
                    : product.publisher_role === 'representative'
                    ? <ClientLabel k="ui.authorized_rep_listing" />
                    : product.publisher_role === 'government_officer'
                    ? <ClientLabel k="ui.official_entity_listing" />
                    : <ClientLabel k="ui.direct_owner_listing" />}
                </span>
              </div>
              <span className="text-[10px] font-black uppercase px-2 py-0.5 rounded-full bg-blue-600 text-white shadow-xs">
                {product.publisher_role || <ClientLabel k="ui.owner_role_default" />}
              </span>
            </div>
            <p className="text-[11px] leading-relaxed text-zinc-600 dark:text-zinc-400">
              <ClientLabel k="ui.brokerage_transparency_desc" />
            </p>
          </div>

          {/* Safe Exchange Shield */}
          <div className="mt-2 p-3.5 rounded-xl border border-amber-500/20 bg-amber-500/5 text-amber-900 dark:text-amber-200">
            <div className="flex items-center gap-2 mb-1.5 font-bold text-xs">
              <ShieldAlert size={14} className="text-amber-600 dark:text-amber-400 shrink-0" />
              <span><ClientLabel k="ui.safe_exchange_title" /></span>
            </div>
            <p className="text-[11px] leading-relaxed text-zinc-600 dark:text-zinc-400">
              <ClientLabel k="ui.safe_exchange_desc" />
            </p>
          </div>

          {/* Related Category Discovery */}
          {product.category && (
            <div className="mt-1 flex flex-wrap items-center gap-2">
              <span className="text-[11px] font-semibold text-zinc-500">
                <ClientLabel k="ui.category" />:
              </span>
              <Link
                href={`/products?category_id=${product.category.id}`}
                className="text-[11px] font-medium bg-slate-100 hover:bg-[#EAF3FF] dark:bg-slate-800 dark:hover:bg-[#1769E0]/15 text-slate-700 dark:text-slate-300 hover:text-[#1769E0] px-2.5 py-1 rounded-full border border-slate-200 dark:border-slate-700 transition-colors"
              >
                <ClientLabel k="ui.more_listings_in" /> {product.category.name} →
              </Link>
            </div>
          )}
        </div>
      </div>
    </div>
  );
}
