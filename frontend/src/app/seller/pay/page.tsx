'use client';
import { useEffect, useState, Suspense, FormEvent } from 'react';
import { useSearchParams, useRouter } from 'next/navigation';
import { useAuth } from '@/context/AuthContext';
import { api, PaymentOrder, UpgradeKYCRequirements } from '@/lib/api';
import { Spinner } from '@/components/ui/Spinner';
import { validateEthioPhone } from '@/lib/validations/common';
import { INPUT_CLS } from '@/lib/constants/styles';
import { TierUpgradeKYCGate } from '@/components/shared/TierUpgradeKYCGate';
import { PaymentReferenceSubmission } from '@/components/payment/PaymentReferenceSubmission';
import { useLocale } from '@/hooks/useLocale';
import { fmtTpl } from '@/lib/i18n';
import { nextProgressiveTier, isValidProgressiveStep } from '@/lib/constants/tiers';
import {
  CheckCircle,
  AlertCircle,
  Phone,
  ExternalLink,
  ShieldCheck,
  Zap,
  Smartphone,
  RefreshCw,
  XCircle,
  Star,
  Crown,
  Gem,
  Lock,
} from 'lucide-react';

type Step = 'select_provider' | 'processing' | 'done' | 'failed';

function PayContent() {
  const { user, entitlements, refreshEntitlements } = useAuth();
  const { t } = useLocale();
  const u = (t as any).ui ?? {};
  const tierDict = (t as any).tier ?? {};
  const lf = (t as any).listing_fee ?? {};
  const router = useRouter();
  const params = useSearchParams();

  const productId = parseInt(params.get('product_id') ?? '0', 10) || 0;
  const modeParam = params.get('mode') ?? '';
  const isReuploadMode = modeParam === 'reupload';
  const isUpgradeMode = params.get('upgrade') === '1' || (!productId && !isReuploadMode);
  const initialFee = parseFloat(params.get('fee') ?? '0') || 0;
  const productTitle = decodeURIComponent(params.get('title') ?? '');

  const currentTier = entitlements?.membership_tier || user?.membershipTier || user?.tier || 'normal';
  const nextTier = nextProgressiveTier(currentTier);
  const allUpgradeTiers = (['gold', 'premium', 'ultra'] as const);
  const [upgradeTier, setUpgradeTier] = useState<'gold' | 'premium' | 'ultra'>(nextTier ?? 'gold');
  const [kycReqs, setKycReqs] = useState<UpgradeKYCRequirements | null>(null);

  const [step, setStep] = useState<Step>('select_provider');
  const [provider, setProvider] = useState<'telebirr' | 'ethio_telecom'>('telebirr');
  const [authoritativeFee, setAuthoritativeFee] = useState<number>(initialFee || 50);
  const [goldPrice, setGoldPrice] = useState<number>(500);
  const [premiumPrice, setPremiumPrice] = useState<number>(2000);
  const [ultraPrice, setUltraPrice] = useState<number>(7500);
  const [payerPhone, setPhone] = useState(user?.phone ?? '');
  const [phoneError, setPhoneError] = useState('');
  const [submitting, setSub] = useState(false);
  const [activeOrder, setActiveOrder] = useState<PaymentOrder | null>(null);
  const [statusMessage, setStatusMessage] = useState('');
  const [error, setError] = useState('');

  useEffect(() => {
    if (nextTier) setUpgradeTier(nextTier);
  }, [nextTier]);

  useEffect(() => {
    let isMounted = true;
    Promise.all([
      api.getMembershipPlans().catch(() => null),
      api.getPaymentPricing().catch(() => null),
    ]).then(([plansRes, res]) => {
      if (!isMounted) return;
      if (plansRes?.plans) {
        for (const item of plansRes.plans) {
          if (item.plan.tier_code === 'gold' && item.plan.monthly_price_etb > 0) setGoldPrice(item.plan.monthly_price_etb);
          if (item.plan.tier_code === 'premium' && item.plan.monthly_price_etb > 0) setPremiumPrice(item.plan.monthly_price_etb);
          if (item.plan.tier_code === 'ultra' && item.plan.monthly_price_etb > 0) setUltraPrice(item.plan.monthly_price_etb);
        }
      }
      if (res?.pricing?.listing_fee_etb) setAuthoritativeFee(res.pricing.listing_fee_etb);
      if (res?.pricing?.seller_gold_price_etb && !plansRes?.plans?.length) setGoldPrice(res.pricing.seller_gold_price_etb);
      if (res?.pricing?.seller_premium_price_etb && !plansRes?.plans?.length) setPremiumPrice(res.pricing.seller_premium_price_etb);
    });
    return () => { isMounted = false; };
  }, []);

  const tierPriceMap: Record<string, number> = { gold: goldPrice, premium: premiumPrice, ultra: ultraPrice };
  const displayAmount = isUpgradeMode ? (tierPriceMap[upgradeTier] ?? goldPrice) : authoritativeFee;

  const handleInitiatePayment = async (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    if (!user?.token) return;

    if (isUpgradeMode && !isValidProgressiveStep(currentTier, upgradeTier)) {
      setError(`Progressive membership enforced: upgrade from ${currentTier.toUpperCase()} to ${(nextTier ?? 'next tier').toUpperCase()} first.`);
      return;
    }

    if (isUpgradeMode && kycReqs && !kycReqs.is_eligible_to_checkout) {
      setError(
        kycReqs.missing_requirements.includes('national_id')
          ? 'Please complete official National ID verification above first.'
          : 'Please resolve phone verification requirements above before continuing.'
      );
      return;
    }

    const pr = validateEthioPhone(payerPhone);
    if (!pr.valid) {
      setPhoneError(pr.error ?? 'Please enter a valid Ethiopian phone number');
      return;
    }
    setPhoneError('');
    setSub(true);
    setError('');
    setStatusMessage('');

    try {
      if (isUpgradeMode) {
        const res = await api.initiateMembershipUpgrade({
          target_tier: upgradeTier,
          provider_code: provider,
          duration_days: 30,
          payer_phone: pr.normalized,
          idempotency_key: `PAY-${user.id}-${upgradeTier}-${Date.now()}`,
        }, user.token);
        if (res.upgrade?.status === 'successful') {
          await refreshEntitlements().catch(() => {});
          setStep('done');
          return;
        }
        setActiveOrder(
          res.payment_order
            ? { ...res.payment_order, checkout_url: res.checkout_url || res.payment_order.checkout_url }
            : ({
                order_id: res.upgrade?.payment_order_id || res.upgrade?.upgrade_uid || 'PENDING',
                order_type: 'tier_upgrade',
                status: (res.upgrade?.status || 'PENDING').toUpperCase(),
                amount: res.upgrade?.amount ?? displayAmount,
                currency: 'ETB',
                provider,
                is_demo: false,
                checkout_url: res.checkout_url,
                created_at: new Date().toISOString(),
              } as PaymentOrder)
        );
        setStatusMessage(res.message || '');
        setStep('processing');
        return;
      }

      const order = await api.checkoutPayment(
        isReuploadMode
          ? {
              order_type: 'reupload_fee',
              provider,
              payer_phone: pr.normalized,
              otp_verified: true,
            }
          : {
              order_type: 'listing_fee',
              product_id: productId,
              provider,
              payer_phone: pr.normalized,
              otp_verified: true,
            },
        user.token
      );

      setActiveOrder(order);
      setStep('processing');
    } catch (err: any) {
      setError(err.message ?? 'Failed to initiate payment');
    } finally {
      setSub(false);
    }
  };

  const handleVerifyNow = async () => {
    if (!user?.token || !activeOrder) return;
    setSub(true);
    setError('');
    try {
      const res = await api.verifyPaymentOrder(activeOrder.order_id, user.token);
      setActiveOrder(res);
      if (res.status === 'SUCCESSFUL') {
        await refreshEntitlements().catch(() => {});
        setStep('done');
      } else if (res.status === 'FAILED' || res.status === 'CANCELLED' || res.status === 'EXPIRED') {
        setStep('failed');
      }
    } catch (err: any) {
      setError(err.message ?? 'Failed to verify transaction');
    } finally {
      setSub(false);
    }
  };

  if (step === 'done') {
    return (
      <div className="flex flex-col items-center justify-center min-h-[60vh] gap-5 text-center px-4">
        <div className="w-20 h-20 bg-emerald-500 rounded-full flex items-center justify-center shadow-xl shadow-emerald-500/30">
          <CheckCircle size={40} className="text-white" strokeWidth={2.5} />
        </div>
        <div>
          <h1 className="text-2xl font-black text-zinc-900 dark:text-white">
            {u.checkout_success_title ?? 'Payment Verified & Activated!'}
          </h1>
          <p className="text-zinc-500 mt-2 text-sm max-w-sm mx-auto">
            {isUpgradeMode
              ? `${u.upgrade_success ?? 'Successfully upgraded to'} ${tierDict[upgradeTier] ?? upgradeTier.toUpperCase()}`
              : isReuploadMode
              ? fmtTpl(u.upload_pass_active_tpl ?? 'Re-upload Pass Active (ETB {fee} verified)', { fee: displayAmount.toLocaleString() })
              : `ETB ${displayAmount.toLocaleString()}`}
          </p>
          <div className="inline-flex items-center gap-1.5 mt-3 px-3 py-1 bg-emerald-50 dark:bg-emerald-950/40 border border-emerald-200 dark:border-emerald-800 rounded-full text-xs font-bold text-emerald-600 dark:text-emerald-400">
            <ShieldCheck size={14} /> {u.checkout_success_desc ?? 'Instant System Activation'}
          </div>
          {activeOrder?.provider_tx_id && (
            <p className="text-[11px] text-zinc-400 font-mono mt-2">Ref: {activeOrder.provider_tx_id}</p>
          )}
        </div>
        <div className="flex flex-wrap justify-center gap-3">
          {isReuploadMode && (
            <button
              onClick={() => router.push('/seller/product/new')}
              className="bg-emerald-600 hover:bg-emerald-500 text-white px-6 py-3 rounded-2xl font-bold min-h-[44px] transition-all"
            >
              {u.checkout_back_new ?? 'Create New Listing →'}
            </button>
          )}
          <button
            onClick={() => router.push(isUpgradeMode ? '/seller/dashboard' : '/seller/products')}
            className="bg-[#1769E0] hover:bg-[#1055BD] text-white px-8 py-3 rounded-2xl font-bold min-h-[44px] transition-all shadow-md shadow-[#1769E0]/20"
          >
            {isUpgradeMode ? (u.back_to_dashboard ?? 'Dashboard') : (u.checkout_back_products ?? 'Go to My Products')}
          </button>
        </div>
      </div>
    );
  }

  if (step === 'failed') {
    return (
      <div className="flex flex-col items-center justify-center min-h-[60vh] gap-5 text-center px-4">
        <div className="w-20 h-20 bg-red-500 rounded-full flex items-center justify-center shadow-xl shadow-red-500/30">
          <XCircle size={40} className="text-white" strokeWidth={2.5} />
        </div>
        <div>
          <h1 className="text-2xl font-black text-zinc-900 dark:text-white">{u.error_occurred ?? 'Payment Unsuccessful'}</h1>
          <p className="text-zinc-500 mt-2 text-sm max-w-sm mx-auto">
            {activeOrder?.failure_reason || ''}
          </p>
        </div>
        <button
          onClick={() => setStep('select_provider')}
          className="bg-zinc-800 hover:bg-zinc-700 text-white px-6 py-2.5 rounded-xl font-bold text-xs"
        >
          {u.try_again ?? 'Try Again'}
        </button>
      </div>
    );
  }

  return (
    <div className="max-w-lg mx-auto space-y-5 py-6 px-4">
      <div>
        <h1 className="text-xl font-black text-zinc-900 dark:text-white">
          {isUpgradeMode
            ? (u.checkout_upgrade_title ?? 'Upgrade Seller Membership')
            : isReuploadMode
            ? (u.checkout_reupload_title ?? 'Unlock Paid Upload Pass')
            : (u.checkout_listing_fee_title ?? 'Pay Listing Fee')}
        </h1>
        {productTitle && !isUpgradeMode && !isReuploadMode && (
          <p className="text-xs text-zinc-500 mt-0.5 truncate">{productTitle}</p>
        )}
        {isReuploadMode && (
          <p className="text-xs text-zinc-500 mt-0.5">
            {u.upload_pass_active_sub ?? 'Required after deleting a previous listing.'}
          </p>
        )}
      </div>

      {/* Fee summary */}
      <div className="bg-[#1769E0]/5 dark:bg-[#1769E0]/20 border border-[#1769E0]/20 rounded-2xl p-4">
        <div className="flex items-center justify-between mb-1">
          <p className="text-xs text-[#1769E0] dark:text-[#38A5FF] font-black uppercase tracking-widest">{lf.amount_due ?? 'Amount Due'}</p>
          <span className="flex items-center gap-1 text-[11px] font-bold text-emerald-600 dark:text-emerald-400 bg-emerald-50 dark:bg-emerald-950/40 px-2 py-0.5 rounded-full">
            <Zap size={11} /> {u.verified ?? 'Automatic Verification'}
          </span>
        </div>
        <p className="text-3xl font-black text-[#1769E0] dark:text-[#38A5FF]">ETB {displayAmount.toLocaleString()}</p>
        <p className="text-xs text-zinc-500 mt-1">
          {isUpgradeMode
            ? `${tierDict[upgradeTier] ?? upgradeTier} · ${u.kyc_title ?? 'National ID KYC'}`
            : isReuploadMode
            ? (u.checkout_reupload_title ?? 'Unlock Listing Re-upload')
            : `#${productId}`}
        </p>
      </div>

      {step === 'processing' && activeOrder ? (
        <div className="border border-zinc-200 dark:border-zinc-800 rounded-2xl p-5 bg-white dark:bg-zinc-900 shadow-sm space-y-4">
          <div className="flex items-center justify-between">
            <div>
              <p className="text-xs text-zinc-400 uppercase font-mono">Order Reference</p>
              <p className="text-sm font-bold font-mono text-zinc-800 dark:text-zinc-200">{activeOrder.order_id}</p>
            </div>
            <span className="px-2.5 py-0.5 rounded-full text-xs font-bold uppercase bg-amber-500/10 text-amber-600 border border-amber-500/20">
              {activeOrder.status}
            </span>
          </div>

          {statusMessage && (
            <p className="text-xs text-zinc-600 dark:text-zinc-400 bg-zinc-50 dark:bg-zinc-800/50 border border-zinc-200 dark:border-zinc-700 rounded-xl px-3.5 py-2.5">
              {statusMessage}
            </p>
          )}

          {activeOrder.is_demo && activeOrder.provider === 'demo_mock' && (
            <div className="rounded-xl border border-amber-500/40 bg-amber-500/10 p-3 text-xs text-amber-800 dark:text-amber-200">
              <strong>TEST ONLY — no payment was made.</strong> This request stays pending until an authorized development administrator records a simulator decision.
            </div>
          )}

          {activeOrder.checkout_url && (
            <div className="p-3 bg-blue-50 dark:bg-blue-950/30 border border-blue-200 dark:border-blue-800/40 rounded-xl space-y-2">
              <p className="text-xs text-blue-900 dark:text-blue-200 font-semibold">Payment Link Ready</p>
              <a
                href={activeOrder.checkout_url}
                target="_blank"
                rel="noreferrer"
                className="inline-flex items-center gap-1.5 text-xs font-bold text-[#1769E0] hover:underline"
              >
                Open Provider Checkout Page <ExternalLink size={12} />
              </a>
            </div>
          )}

          {activeOrder.order_type === 'tier_upgrade' && !activeOrder.is_demo && activeOrder.provider !== 'demo_mock' && user?.token && (
            <PaymentReferenceSubmission orderID={activeOrder.order_id} provider={activeOrder.provider} isDemo={activeOrder.is_demo} token={user.token} />
          )}

          <div className="pt-2 flex gap-2">
            <button type="button" onClick={handleVerifyNow} disabled={submitting}
              className="flex-1 bg-[#1769E0] hover:bg-[#1055BD] text-white py-2.5 rounded-xl text-xs font-bold flex items-center justify-center gap-1.5">
              <RefreshCw size={12} className={submitting ? 'animate-spin' : ''} />
              {activeOrder.provider === 'demo_mock' ? 'Refresh Test Status' : 'Verify Transaction Status'}
            </button>
            <button type="button" onClick={() => setStep('select_provider')}
              className="px-4 py-2.5 rounded-xl border border-zinc-200 dark:border-zinc-800 text-xs font-bold text-zinc-600 dark:text-zinc-400">
              Back
            </button>
          </div>
        </div>
      ) : (
        <form onSubmit={handleInitiatePayment} className="space-y-4">
          {isUpgradeMode && (
            <>
              <div className="grid grid-cols-3 gap-2.5">
                {allUpgradeTiers.map(tOpt => {
                  const unlocked = isValidProgressiveStep(currentTier, tOpt);
                  return (
                    <button key={tOpt} type="button" disabled={!unlocked} onClick={() => setUpgradeTier(tOpt)}
                      className={`relative flex flex-col items-center gap-1.5 py-3.5 px-2.5 rounded-2xl border-2 transition-all ${
                        !unlocked
                          ? 'border-zinc-200/50 dark:border-zinc-800 opacity-50 cursor-not-allowed'
                          : upgradeTier === tOpt
                          ? tOpt === 'gold'
                            ? 'border-yellow-500 bg-yellow-500/10'
                            : tOpt === 'ultra'
                            ? 'border-emerald-500 bg-emerald-500/10'
                            : 'border-purple-500 bg-purple-500/10'
                          : 'border-zinc-200 dark:border-zinc-700'
                      }`}>
                      {!unlocked && <Lock size={11} className="absolute top-2 right-2 text-zinc-400" />}
                      {tOpt === 'gold' ? <Star size={18} className="text-yellow-500" /> : tOpt === 'ultra' ? <Gem size={18} className="text-emerald-500" /> : <Crown size={18} className="text-purple-500" />}
                      <span className="font-black text-xs uppercase">{tierDict[tOpt] ?? tOpt}</span>
                      <span className="text-[11px] font-bold text-zinc-500">ETB {(tierPriceMap[tOpt] ?? 0).toLocaleString()}</span>
                    </button>
                  );
                })}
              </div>

              {user?.token && (
                <TierUpgradeKYCGate
                  targetTier={upgradeTier}
                  track="seller"
                  token={user.token}
                  variant="light"
                  payerPhone={payerPhone}
                  onPayerPhoneChange={setPhone}
                  onStatusChange={setKycReqs}
                />
              )}
            </>
          )}

          <div>
            <label className="text-xs font-black uppercase tracking-wider text-zinc-500 mb-2 block">
              {u.checkout_select_method ?? 'Select Payment Gateway'}
            </label>
            <div className="space-y-2">
              <label className={`flex items-center justify-between p-3.5 rounded-xl border cursor-pointer transition-all ${
                provider === 'telebirr'
                  ? 'border-[#1769E0] bg-[#1769E0]/5 dark:bg-[#1769E0]/10'
                  : 'border-zinc-200 dark:border-zinc-800 bg-white dark:bg-zinc-900'
              }`}>
                <div className="flex items-center gap-3">
                  <Smartphone size={16} className={provider === 'telebirr' ? 'text-[#1769E0]' : 'text-zinc-400'} />
                  <div>
                    <p className="text-xs font-black text-zinc-900 dark:text-white">{lf.telebirr_direct ?? 'Telebirr SuperApp Direct'}</p>
                    <p className="text-[11px] text-zinc-500">{u.payment_method_telebirr_desc ?? 'Official Mobile Wallet H5 Checkout'}</p>
                  </div>
                </div>
                <input type="radio" name="provider" value="telebirr" checked={provider === 'telebirr'} onChange={() => setProvider('telebirr')} className="hidden" />
              </label>

              <label className={`flex items-center justify-between p-3.5 rounded-xl border cursor-pointer transition-all ${
                provider === 'ethio_telecom'
                  ? 'border-[#1769E0] bg-[#1769E0]/5 dark:bg-[#1769E0]/10'
                  : 'border-zinc-200 dark:border-zinc-800 bg-white dark:bg-zinc-900'
              }`}>
                <div className="flex items-center gap-3">
                  <Phone size={16} className={provider === 'ethio_telecom' ? 'text-[#1769E0]' : 'text-zinc-400'} />
                  <div>
                    <p className="text-xs font-black text-zinc-900 dark:text-white">{u.network_telebirr ?? 'Ethio Telecom TelePay'}</p>
                  </div>
                </div>
                <input type="radio" name="provider" value="ethio_telecom" checked={provider === 'ethio_telecom'} onChange={() => setProvider('ethio_telecom')} className="hidden" />
              </label>
            </div>
          </div>

          <div>
            <label className="text-xs font-bold text-zinc-700 dark:text-zinc-300 mb-1.5 block">
              {u.checkout_payer_phone ?? 'Payer Phone Number'}
            </label>
            <input
              type="tel"
              value={payerPhone}
              onChange={e => { setPhone(e.target.value); setPhoneError(''); }}
              placeholder="0911223344"
              className={INPUT_CLS}
            />
            {phoneError && <p className="text-xs text-red-500 mt-1">{phoneError}</p>}
          </div>

          {error && (
            <div className="flex items-center gap-2 text-xs text-red-500 bg-red-500/10 border border-red-500/20 rounded-xl px-3 py-2">
              <AlertCircle size={14} className="shrink-0" /> {error}
            </div>
          )}

          <button
            type="submit"
            disabled={submitting || (isUpgradeMode && Boolean(kycReqs && !kycReqs.is_eligible_to_checkout))}
            className="w-full bg-[#1769E0] hover:bg-[#1055BD] text-white py-3 rounded-2xl font-bold text-sm min-h-[44px] flex items-center justify-center gap-2 shadow-md shadow-[#1769E0]/20 disabled:opacity-50"
          >
            {submitting ? <Spinner size={14} /> : `${u.checkout_submit_payment ?? 'Proceed to Pay'} · ETB ${displayAmount.toLocaleString()}`}
          </button>
        </form>
      )}
    </div>
  );
}

export default function PayListingFeePage() {
  return (
    <Suspense fallback={<div className="flex justify-center py-20"><Spinner size={32} /></div>}>
      <PayContent />
    </Suspense>
  );
}
