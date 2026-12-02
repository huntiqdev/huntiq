'use client';
import { useState } from 'react';
import { Product } from '@/types';
import { BuyModal } from './BuyModal';
import { useLocale } from '@/hooks/useLocale';
import { PhoneCall, Key, Phone, Check, Copy } from 'lucide-react';

export function BuyButton({ product }: { product: Product }) {
  const { t } = useLocale();
  const [open, setOpen] = useState(false);
  const [copied, setCopied] = useState(false);
  const isRental = product.listing_type === 'rent';
  const isAnnounce = product.listing_type === 'announce';

  const sellerPhone = product.seller_phone || '';
  const sellerName = product.seller_name || (isRental ? 'Landlord' : isAnnounce ? 'Publisher / Contact' : 'Seller');

  const actionLabel = isRental
    ? (t.ui.rent_now ?? 'Send Rental Inquiry')
    : isAnnounce
    ? 'Contact Poster / Apply'
    : (t.ui.contact_seller ?? 'Send In-App Inquiry');

  const handleCopyPhone = () => {
    if (!sellerPhone) return;
    navigator.clipboard.writeText(sellerPhone);
    setCopied(true);
    setTimeout(() => setCopied(false), 3000);
  };

  return (
    <div className="space-y-3 mt-2">
      {/* Direct Contact Seller Phone Board */}
      {sellerPhone ? (
        <div className="p-4 rounded-2xl bg-gradient-to-br from-emerald-500/10 via-emerald-500/5 to-teal-500/10 border-2 border-emerald-500/30 dark:border-emerald-500/40 shadow-sm">
          <div className="flex items-center justify-between gap-2 mb-2">
            <div className="flex items-center gap-2 text-emerald-700 dark:text-emerald-400 font-black text-xs uppercase tracking-wider">
              <Phone size={16} className="animate-pulse" />
              <span>{isAnnounce ? 'Direct Poster Contact' : isRental ? 'Direct Landlord Contact' : 'Direct Seller Contact'}</span>
            </div>
            <span className="text-[10px] font-black uppercase px-2 py-0.5 rounded-full bg-emerald-500/20 text-emerald-800 dark:text-emerald-300">
              Verified Provider
            </span>
          </div>

          <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-3 bg-white/80 dark:bg-zinc-900/80 p-3 rounded-xl border border-emerald-500/20">
            <div>
              <p className="text-xs font-bold text-zinc-500 dark:text-zinc-400">
                {isRental ? 'Landlord' : isAnnounce ? 'Posted by' : 'Seller'}: <span className="text-zinc-900 dark:text-white font-black">{sellerName}</span>
              </p>
              <p className="text-lg font-black font-mono text-emerald-600 dark:text-emerald-400 tracking-wide mt-0.5">
                {sellerPhone}
              </p>
            </div>

            <div className="flex items-center gap-2">
              <a
                href={`tel:${sellerPhone}`}
                className="flex-1 sm:flex-none flex items-center justify-center gap-1.5 px-4 py-2.5 rounded-xl bg-emerald-600 hover:bg-emerald-500 text-white font-black text-xs transition-colors shadow-md shadow-emerald-600/25"
              >
                <PhoneCall size={14} />
                <span>Call Now</span>
              </a>
              <button
                type="button"
                onClick={handleCopyPhone}
                className="p-2.5 rounded-xl bg-zinc-100 hover:bg-zinc-200 dark:bg-zinc-800 dark:hover:bg-zinc-700 text-zinc-700 dark:text-zinc-300 transition-colors"
                title="Copy phone number"
              >
                {copied ? <Check size={16} className="text-emerald-500" /> : <Copy size={16} />}
              </button>
            </div>
          </div>
          <p className="text-[11px] font-medium text-emerald-800/80 dark:text-emerald-300/80 mt-2">
            ✓ Auto-registered seller phone. You can call directly to negotiate, inspect, or arrange delivery.
          </p>
        </div>
      ) : null}

      {/* In-app Inquiry / Offer Submission */}
      <button
        type="button"
        onClick={() => setOpen(true)}
        className={`w-full text-white rounded-2xl py-3.5 font-bold text-base transition-all shadow-md tap-bounce active:scale-[0.98] flex items-center justify-center gap-2 min-h-[46px] ${
          isRental
            ? 'bg-teal-600 hover:bg-teal-700 shadow-teal-600/20'
            : isAnnounce
            ? 'bg-indigo-600 hover:bg-indigo-700 shadow-indigo-600/20'
            : 'bg-[#1769E0] hover:bg-[#1055BD] shadow-[#1769E0]/25'
        }`}
      >
        {isRental ? <Key size={18} /> : <PhoneCall size={18} />}
        <span>{actionLabel}</span>
      </button>

      {/* Mobile Sticky Priority Bottom Bar */}
      <div className="md:hidden fixed bottom-0 left-0 right-0 z-40 bg-white/95 dark:bg-[#091426]/95 backdrop-blur-xl border-t border-slate-200 dark:border-slate-800 px-4 py-2.5 pb-[calc(env(safe-area-inset-bottom,12px)+6px)] shadow-2xl flex items-center justify-between gap-3">
        <div className="flex flex-col min-w-0 pr-1">
          <span className="text-[10px] font-bold text-slate-400 uppercase tracking-wider leading-none">
            {isRental ? (t.ui.rental_rate ?? 'Rental Rate') : isAnnounce ? 'Opportunity' : (t.ui.total_price ?? 'Listing Price')}
          </span>
          <span className={`text-base font-black truncate leading-tight mt-0.5 ${isRental ? 'text-teal-600' : isAnnounce ? 'text-indigo-600 dark:text-indigo-400' : 'text-[#1769E0] dark:text-[#38A5FF]'}`}>
            {isRental && product.rental_price != null
              ? `ETB ${product.rental_price.toLocaleString()}`
              : isAnnounce && (!product.price || product.price <= 0)
              ? 'Contact / Apply'
              : `ETB ${product.price != null ? product.price.toLocaleString() : '—'}`}
          </span>
        </div>
        <div className="flex items-center gap-2">
          {sellerPhone && (
            <a
              href={`tel:${sellerPhone}`}
              className="bg-emerald-600 text-white rounded-xl py-3 px-3.5 font-black text-sm shadow-md flex items-center justify-center gap-1.5 min-h-[44px]"
            >
              <PhoneCall size={15} />
              <span>Call</span>
            </a>
          )}
          <button
            type="button"
            onClick={() => setOpen(true)}
            className={`text-white rounded-xl py-3 px-4 font-black text-sm shadow-md transition-all tap-bounce active:scale-95 flex items-center justify-center gap-2 min-h-[44px] ${
              isRental 
                ? 'bg-teal-600 hover:bg-teal-700 shadow-teal-600/25' 
                : 'bg-[#1769E0] hover:bg-[#1055BD] shadow-[#1769E0]/25'
            }`}
          >
            {isRental ? <Key size={16} /> : <PhoneCall size={16} />}
            <span>Inquire</span>
          </button>
        </div>
      </div>

      {open && <BuyModal product={product} onClose={() => setOpen(false)} />}
    </div>
  );
}
