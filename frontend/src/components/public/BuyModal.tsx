'use client';
import { useState, useEffect, useRef, FormEvent } from 'react';
import { api } from '@/lib/api';
import { Product } from '@/types';
import { useLocale } from '@/hooks/useLocale';
import { useAuth } from '@/context/AuthContext';
import { validateEthioPhone, validateOrderRequest, resolveFieldError } from '@/lib/validations';
import { X, Check, Loader2, Phone, MessageCircle, AlertCircle, Star, Crown, Lock } from 'lucide-react';
import Link from 'next/link';
import { TIER_RANK } from '@/lib/constants/tiers';
import { INPUT_CLS as inputClass } from '@/lib/constants/styles';
import { fmtTpl } from '@/lib/i18n';

interface Props {
  product: Product;
  onClose: () => void;
}

type Step = 'form' | 'success';

export function BuyModal({ product, onClose }: Props) {
  const { t } = useLocale();
  const u = t.ui;
  const { user, isBuyer, buyerTier } = useAuth();
  const isRental = product.listing_type === 'rent';

  // For logged-in buyers, pre-fill their registered phone (auto-call)
  const [step, setStep] = useState<Step>('form');
  const [name, setName] = useState('');
  const [phone, setPhone] = useState('');
  const [phoneError, setPhoneError] = useState('');
  const [message, setMessage] = useState('');
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');

  // Fetch buyer profile phone once — skip if already loaded
  const [buyerPhone, setBuyerPhone] = useState<string | null>(null);
  const [buyerName, setBuyerName] = useState<string | null>(null);
  const fetchedRef = useRef(false);

  useEffect(() => {
    if (!isBuyer || !user || fetchedRef.current) return;
    fetchedRef.current = true;
    api.getBuyerProfile(user.token).then(p => {
      if (p?.phone) setBuyerPhone(p.phone);
      if (p?.name) setBuyerName(p.name);
    }).catch(() => {});
  }, [isBuyer, user?.token]); // eslint-disable-line react-hooks/exhaustive-deps

  const handlePhoneChange = (v: string) => {
    setPhone(v);
    if (phoneError) setPhoneError('');
  };

  const handleSubmit = async (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    setError('');

    // Use buyer's registered phone if logged in, otherwise validate entered phone
    const effectivePhone = isBuyer && buyerPhone ? buyerPhone : phone;
    const effectiveName = isBuyer && buyerName ? buyerName : name.trim();

    const fieldErrors = validateOrderRequest({
      name,
      phone,
      phonePreFilled: !!(isBuyer && buyerPhone),
    });
    if (fieldErrors.phone) { setPhoneError(resolveFieldError(fieldErrors.phone, t) ?? ''); return; }
    if (fieldErrors.name) { setError(resolveFieldError(fieldErrors.name, t) ?? ''); return; }

    const phoneResult = validateEthioPhone(effectivePhone);
    const normalizedPhone = phoneResult.valid ? phoneResult.normalized : effectivePhone;

    setLoading(true);
    try {
      await api.createOrderRequest({
        product_id: product.id,
        buyer_name: effectiveName || name.trim() || (isRental ? 'Renter' : 'Buyer'),
        buyer_phone: normalizedPhone,
        message: message.trim() || (isRental ? 'Renter interested in property — please contact me.' : 'Buyer is interested — please contact me.'),
      }, user?.token);
      setStep('success');
    } catch (err: any) {
      setError(err.message ?? u.purchase_error);
    } finally {
      setLoading(false);
    }
  };

  // Tier-gated check — product's required_buyer_tier vs buyer's tier
  const requiredTier = product.required_buyer_tier ?? 'normal';
  const buyerRank = (isBuyer && buyerTier) ? (TIER_RANK[buyerTier] ?? 0) : 0;
  const requiredRank = TIER_RANK[requiredTier] ?? 0;
  const tierLocked = buyerRank < requiredRank;

  return (
    <div className="fixed inset-0 bg-black/40 backdrop-blur-[2px] z-50 flex items-end sm:items-center justify-center p-0 sm:p-4 animate-in fade-in duration-150">
      <div className="absolute inset-0" onClick={onClose} />
      <div className="relative z-10 bg-white dark:bg-zinc-900 rounded-t-2xl sm:rounded-2xl shadow-xl border border-zinc-200/80 dark:border-zinc-800 w-full max-w-sm max-h-[75vh] overflow-y-auto p-4 sm:p-5 pb-[max(16px,env(safe-area-inset-bottom,16px))] sm:pb-5">
        {/* Mobile Grab Handle */}
        <div className="pt-0 pb-1.5 flex justify-center sm:hidden shrink-0">
          <div className="w-10 h-1 bg-zinc-300 dark:bg-zinc-700 rounded-full" />
        </div>

        {/* Header */}
        <div className="flex items-center justify-between mb-3">
          <div className="flex items-center gap-2">
            <div className={`w-7 h-7 rounded-lg flex items-center justify-center ${isRental ? 'bg-teal-100 dark:bg-teal-900/30' : 'bg-[#1769E0]/10 dark:bg-[#1769E0]/20'}`}>
              <Phone size={14} className={isRental ? 'text-teal-600' : 'text-[#1769E0]'} />
            </div>
            <h2 className="font-bold text-sm text-zinc-900 dark:text-white">
              {step === 'form' 
                ? (isRental ? (u.contact_landlord ?? 'Contact Landlord') : (u.contact_seller ?? 'Contact Seller')) 
                : (u.request_sent ?? 'Request Sent')}
            </h2>
          </div>
          <button type="button" onClick={onClose} className="w-7 h-7 rounded-full flex items-center justify-center hover:bg-zinc-100 dark:hover:bg-zinc-800 transition-colors tap-bounce active:scale-90 text-zinc-400 hover:text-zinc-600" aria-label="Close">
            <X size={16} />
          </button>
        </div>

        {/* Tier-locked warning */}
        {tierLocked && (
          <div className="mb-3 bg-yellow-50 dark:bg-yellow-900/20 border border-yellow-200 dark:border-yellow-800 rounded-xl p-3 text-center space-y-1.5">
            <div className="flex items-center justify-center gap-1.5">
              <Lock size={14} className="text-yellow-600" />
              <p className="font-black text-xs text-yellow-700 dark:text-yellow-400">
                {(requiredTier === 'gold' ? (t.tier?.gold ?? 'Gold') : (t.tier?.premium ?? 'Premium'))}
              </p>
            </div>
            <p className="text-[11px] text-yellow-600 dark:text-yellow-500">
              {fmtTpl((u as any).tier_locked_buyer_modal_tpl ?? '{tier} buyer tier required to contact sellers for this listing', {
                tier: requiredTier === 'gold' ? (t.tier?.gold ?? 'Gold') : (t.tier?.premium ?? 'Premium'),
              })}
            </p>
            <Link href={isBuyer ? '/buyer/upgrade' : '/auth?as=buyer'} onClick={onClose}
              className="inline-flex items-center gap-1.5 text-xs font-black px-3 py-1.5 rounded-xl bg-yellow-500 hover:bg-yellow-600 text-white transition-colors">
              {requiredTier === 'gold' ? <Star size={11} /> : <Crown size={11} />}
              {t.tier?.upgrade_now ?? 'Upgrade Now'}
            </Link>
          </div>
        )}

        {step === 'form' && !tierLocked ? (
          <>
            {/* Product compact strip */}
            <div className="bg-zinc-50 dark:bg-zinc-800/80 rounded-xl px-3 py-2 mb-3 flex items-center justify-between gap-2 border border-zinc-100 dark:border-zinc-800">
              <div className="min-w-0 flex-1">
                <p className="font-bold text-xs truncate text-zinc-900 dark:text-zinc-100">{product.title}</p>
                <p className={`font-black text-xs ${isRental ? 'text-teal-600' : 'text-[#1769E0]'}`}>
                  {isRental 
                    ? `ETB ${product.rental_price != null ? product.rental_price.toLocaleString() : (product.price != null ? product.price.toLocaleString() : '—')} ${(u as any).per_month_short ?? '/ mo'}`
                    : `ETB ${product.price != null ? product.price.toLocaleString() : '—'}`}
                </p>
              </div>
              <div className="text-[9px] text-zinc-400 text-right leading-tight shrink-0">
                <p className="font-semibold text-zinc-500">{u.buy_modal_agreement ?? 'Agreement'}</p>
                <p>{isRental ? (u.buy_modal_renter_landlord ?? 'Renter ↔ Landlord') : ((u as any).buyer_seller_pair ?? 'Buyer ↔ Seller')}</p>
              </div>
            </div>

            {/* Auto-call info for logged-in buyers */}
            {isBuyer && buyerPhone ? (
              <div className="flex items-start gap-2 bg-green-50/80 dark:bg-green-900/20 border border-green-200/80 dark:border-green-800 rounded-xl px-2.5 py-2 mb-3">
                <Phone size={12} className="text-green-600 shrink-0 mt-0.5" />
                <p className="text-[11px] text-green-700 dark:text-green-300 leading-snug">
                  The {isRental ? 'landlord' : 'seller'} will call your registered number:{' '}
                  <span className="font-bold">{buyerPhone}</span>
                </p>
              </div>
            ) : (
              <div className="flex items-start gap-2 bg-blue-50/80 dark:bg-blue-900/20 border border-blue-200/80 dark:border-blue-800 rounded-xl px-2.5 py-2 mb-3">
                <MessageCircle size={12} className="text-blue-600 shrink-0 mt-0.5" />
                <p className="text-[11px] text-blue-700 dark:text-blue-300 leading-snug">
                  {isRental 
                    ? 'The landlord will call you directly to arrange property inspection & agreement.' 
                    : 'The seller will call or message you directly to arrange viewing & handover.'}
                </p>
              </div>
            )}

            <form onSubmit={handleSubmit} className="flex flex-col gap-3">
              {/* Full name — only if not logged in as buyer */}
              {(!isBuyer || !buyerName) && (
                <div>
                  <label className="text-[10px] font-black uppercase tracking-widest text-zinc-500 block mb-1">
                    {u.buy_modal_your_name ?? 'Your Full Name *'}
                  </label>
                  <input
                    required
                    type="text"
                    placeholder="e.g. Abebe Kebede"
                    value={name}
                    onChange={e => setName(e.target.value)}
                    className={inputClass}
                  />
                </div>
              )}

              {/* Phone — only if not logged in as buyer with phone */}
              {(!isBuyer || !buyerPhone) && (
                <div>
                  <label className="text-[10px] font-black uppercase tracking-widest text-zinc-500 block mb-1">
                    {u.buy_modal_your_phone ?? 'Your Phone Number *'}{' '}
                    <span className="normal-case font-normal text-zinc-400">
                      ({isRental ? 'landlord' : 'seller'} will call you)
                    </span>
                  </label>
                  <div className="relative">
                    <Phone size={14} className="absolute left-3 top-1/2 -translate-y-1/2 text-zinc-400 pointer-events-none" />
                    <input
                      required
                      type="tel"
                      placeholder="0911223344"
                      value={phone}
                      onChange={e => handlePhoneChange(e.target.value)}
                      className={`${inputClass} pl-9 ${phoneError ? 'border-red-400 focus:ring-red-400' : ''}`}
                    />
                  </div>
                  {phoneError && (
                    <div className="flex items-center gap-1.5 mt-1.5">
                      <AlertCircle size={11} className="text-red-500 shrink-0" />
                      <p className="text-[11px] text-red-500">{phoneError}</p>
                    </div>
                  )}
                  <p className="text-[10px] text-zinc-400 mt-1">
                    {u.payer_phone_hint ?? 'Ethio Telecom: 09XXXXXXXX (or +2519XXXXXXXX)'}
                  </p>
                </div>
              )}

              {/* Optional message */}
              <div>
                <label className="text-[10px] font-black uppercase tracking-widest text-zinc-500 block mb-1">
                  {u.optional_message ?? 'Message'}{' '}
                  <span className="normal-case font-normal text-zinc-400">({u.optional ?? 'optional'})</span>
                </label>
                <textarea
                  placeholder={isRental ? 'Any questions regarding deposit, duration, or property rules…' : (u.message_placeholder ?? 'Any questions or details for the seller…')}
                  value={message}
                  onChange={e => setMessage(e.target.value)}
                  rows={2}
                  className={inputClass + ' resize-none'}
                />
              </div>

              {error && (
                <div className="flex items-center gap-2 text-red-500 text-xs bg-red-50 dark:bg-red-900/20 px-3 py-2 rounded-xl">
                  <AlertCircle size={12} /> {error}
                </div>
              )}

              <button type="submit" disabled={loading}
                className={`w-full text-white rounded-xl py-3 text-sm font-bold shadow-lg transition-all tap-bounce active:scale-95 disabled:opacity-50 flex items-center justify-center gap-2 min-h-[44px] ${
                  isRental 
                    ? 'bg-teal-600 hover:bg-teal-700 shadow-teal-600/20' 
                    : 'bg-[#1769E0] hover:bg-[#1055BD] shadow-[#1769E0]/20'
                }`}>
                {loading ? <Loader2 size={16} className="animate-spin" /> : <Phone size={16} />}
                {loading ? (u.buy_modal_sending ?? 'Sending…') : (u.send_contact_request ?? 'Send Request')}
              </button>

              {/* Login prompt for non-buyers */}
              {!isBuyer && (
                <p className="text-center text-[11px] text-zinc-400">
                  Have a user account?{' '}
                  <Link href="/auth?as=buyer" onClick={onClose} className="text-[#1769E0] font-bold hover:underline">
                    Sign in
                  </Link>{' '}
                  for auto-fill
                </p>
              )}
            </form>
          </>
        ) : step === 'success' ? (
          <div className="text-center py-4 space-y-4">
            <div className="w-16 h-16 bg-green-500 rounded-full flex items-center justify-center text-white mx-auto shadow-xl shadow-green-500/30">
              <Check size={32} strokeWidth={3} />
            </div>
            <div>
              <h2 className="text-lg font-black">{u.request_sent ?? 'Request Sent'}</h2>
              <p className="text-sm text-zinc-500 mt-1">
                {isRental ? 'Your rental request has been sent to the landlord.' : (u.request_sent_msg ?? 'Your request has been sent to the seller.')}
              </p>
              <p className="text-xs text-zinc-400 mt-2">
                {isRental ? 'The landlord will call you soon.' : (u.buy_modal_seller_will_call ?? 'The seller will call you soon.')}{' '}
                <span className="font-bold text-zinc-600 dark:text-zinc-300">
                  {isBuyer && buyerPhone ? buyerPhone : phone}
                </span>
              </p>
            </div>
            <button type="button" onClick={onClose}
              className="w-full bg-[#1769E0] hover:bg-[#1055BD] text-white rounded-xl py-3 font-bold text-sm transition-colors">
              {u.done ?? 'Done'}
            </button>
          </div>
        ) : null}
      </div>
    </div>
  );
}
