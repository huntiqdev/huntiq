'use client';
import { useState, useEffect, FormEvent } from 'react';
import { useAuth } from '@/context/AuthContext';
import { api, PaymentOrder, UpgradeKYCRequirements } from '@/lib/api';
import { Spinner } from '@/components/ui/Spinner';
import { validateEthioPhone } from '@/lib/validations/common';
import { TierUpgradeKYCGate } from '@/components/shared/TierUpgradeKYCGate';
import { PaymentReferenceSubmission } from '@/components/payment/PaymentReferenceSubmission';
import {
  Crown,
  Star,
  Gem,
  CheckCircle,
  AlertCircle,
  Phone,
  ShieldCheck,
  Zap,
  Smartphone,
  RefreshCw,
  XCircle,
  ExternalLink,
  Lock,
} from 'lucide-react';
import { INPUT_CLS_LIGHT as inputCls } from '@/lib/constants/styles';
import { nextProgressiveTier, isValidProgressiveStep } from '@/lib/constants/tiers';
import { useLocale } from '@/hooks/useLocale';
import { fmtTpl } from '@/lib/i18n';

type UpgradeStep = 'configure' | 'processing' | 'done' | 'failed';

export default function BuyerUpgradePage() {
  const { user, buyerTier, membershipTier, refreshEntitlements } = useAuth();
  const effectiveTier = membershipTier || buyerTier || 'normal';
  const nextTier = nextProgressiveTier(effectiveTier);
  const { t } = useLocale();
  const u = (t as any).ui ?? {};
  const tierDict = (t as any).tier ?? {};
  const lf = (t as any).listing_fee ?? {};

  const DURATIONS = [
    { label: u.checkout_duration_1w ?? '1 Week', days: 7 },
    { label: u.checkout_duration_1m ?? '1 Month', days: 30 },
    { label: `6 ${u.checkout_duration_1m ?? 'Month'}`, days: 180 },
    { label: '1 Year', days: 365 },
  ];

  const upgradePathTiers = (['gold', 'premium', 'ultra'] as const);

  const [step, setStep] = useState<UpgradeStep>('configure');
  const [tier, setTier] = useState<'gold' | 'premium' | 'ultra'>(nextTier ?? 'gold');
  const [duration, setDuration] = useState(30);
  const [provider, setProvider] = useState<'telebirr' | 'ethio_telecom'>('telebirr');
  const [goldPrice, setGoldPrice] = useState(500);
  const [premiumPrice, setPremiumPrice] = useState(2000);
  const [ultraPrice, setUltraPrice] = useState(7500);
  const [payerPhone, setPayerPhone] = useState(user?.phone ?? '');
  const [phoneError, setPhoneError] = useState('');
  const [loading, setLoading] = useState(false);
  const [activeOrder, setActiveOrder] = useState<PaymentOrder | null>(null);
  const [statusMessage, setStatusMessage] = useState('');
  const [kycReqs, setKycReqs] = useState<UpgradeKYCRequirements | null>(null);
  const [error, setError] = useState('');

  useEffect(() => {
    if (nextTier) setTier(nextTier);
  }, [nextTier]);

  useEffect(() => {
    let isMounted = true;
    Promise.all([
      api.getMembershipPlans().catch(() => null),
      api.getPaymentPricing().catch(() => null),
    ]).then(([plansRes, pricingRes]) => {
      if (!isMounted) return;
      if (plansRes?.plans) {
        for (const item of plansRes.plans) {
          if (item.plan.tier_code === 'gold' && item.plan.monthly_price_etb > 0) setGoldPrice(item.plan.monthly_price_etb);
          if (item.plan.tier_code === 'premium' && item.plan.monthly_price_etb > 0) setPremiumPrice(item.plan.monthly_price_etb);
          if (item.plan.tier_code === 'ultra' && item.plan.monthly_price_etb > 0) setUltraPrice(item.plan.monthly_price_etb);
        }
      }
      if (pricingRes?.pricing?.buyer_gold_price_etb && !plansRes?.plans?.length) setGoldPrice(pricingRes.pricing.buyer_gold_price_etb);
      if (pricingRes?.pricing?.buyer_premium_price_etb && !plansRes?.plans?.length) setPremiumPrice(pricingRes.pricing.buyer_premium_price_etb);
    });
    return () => { isMounted = false; };
  }, []);

  const tierPriceMap: Record<string, number> = { gold: goldPrice, premium: premiumPrice, ultra: ultraPrice };
  const basePrice = tierPriceMap[tier] ?? goldPrice;
  const calculatedPrice = Math.round(basePrice * (duration / 30.0));

  const handleSubmit = async (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    if (!user?.token) return;

    if (!isValidProgressiveStep(effectiveTier, tier)) {
      setError(`Progressive membership enforced: upgrade from ${effectiveTier.toUpperCase()} to ${(nextTier ?? 'next tier').toUpperCase()} first.`);
      return;
    }

    if (kycReqs && !kycReqs.is_eligible_to_checkout) {
      setError(
        kycReqs.missing_requirements.includes('national_id')
          ? 'Please complete official National ID verification above before continuing.'
          : 'Please resolve phone verification requirements above before continuing.'
      );
      return;
    }

    const pr = validateEthioPhone(payerPhone);
    if (!pr.valid) {
      setPhoneError(pr.error ?? 'Enter a valid Ethiopian phone number');
      return;
    }
    setPhoneError('');

    setLoading(true);
    setError('');
    setStatusMessage('');
    try {
      const res = await api.initiateMembershipUpgrade({
        target_tier: tier,
        provider_code: provider,
        duration_days: duration,
        payer_phone: pr.normalized,
        idempotency_key: `HUB-${user.id}-${tier}-${Date.now()}`,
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
              amount: res.upgrade?.amount ?? calculatedPrice,
              currency: 'ETB',
              provider,
              is_demo: false,
              checkout_url: res.checkout_url,
              created_at: new Date().toISOString(),
            } as PaymentOrder)
      );
      setStatusMessage(res.message || '');
      setStep('processing');
    } catch (err: any) {
      setError(err.message ?? 'Something went wrong initiating upgrade.');
    } finally {
      setLoading(false);
    }
  };

  const handleVerifyNow = async () => {
    if (!user?.token || !activeOrder) return;
    setLoading(true);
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
      setLoading(false);
    }
  };

  if (effectiveTier === 'ultra') {
    return (
      <div className="flex flex-col items-center justify-center h-64 gap-3 text-zinc-400">
        <Gem size={32} className="text-emerald-500" />
        <p className="font-bold text-zinc-900 dark:text-white">{tierDict.ultra ?? 'Ultra Enterprise'}</p>
        <p className="text-sm">{u.buyer_upgrade_already_max ?? 'Your Master Account already holds the highest ULTRA tier!'}</p>
      </div>
    );
  }

  if (step === 'done') {
    return (
      <div className="flex flex-col items-center justify-center min-h-[50vh] gap-4 max-w-sm mx-auto text-center px-4">
        <div className="w-16 h-16 rounded-full bg-emerald-100 dark:bg-emerald-900/30 flex items-center justify-center text-emerald-600 shadow-xl shadow-emerald-500/20">
          <CheckCircle size={36} strokeWidth={2.5} />
        </div>
        <div>
          <p className="font-black text-zinc-900 dark:text-white text-xl">{u.checkout_success_title ?? 'Tier Upgrade Activated!'}</p>
          <p className="text-sm text-zinc-500 mt-2">
            {u.upgrade_success ?? 'Successfully upgraded to'} <strong className="text-zinc-800 dark:text-zinc-200">{tierDict[tier] ?? tier}</strong>
          </p>
          <div className="inline-flex items-center gap-1.5 mt-3 px-3 py-1 bg-emerald-50 dark:bg-emerald-950/40 border border-emerald-200 dark:border-emerald-800 rounded-full text-xs font-bold text-emerald-600 dark:text-emerald-400">
            <ShieldCheck size={14} /> {u.checkout_success_desc ?? 'Instant System Activation'}
          </div>
        </div>
        <button
          onClick={() => { window.location.href = '/buyer/dashboard'; }}
          className="bg-[#1769E0] text-white font-bold px-6 py-2.5 rounded-xl hover:bg-[#1055BD] transition-all"
        >
          {u.back_to_dashboard ?? 'Go to Dashboard'}
        </button>
      </div>
    );
  }

  if (step === 'failed') {
    return (
      <div className="flex flex-col items-center justify-center min-h-[50vh] gap-4 max-w-sm mx-auto text-center px-4">
        <div className="w-16 h-16 rounded-full bg-red-100 dark:bg-red-900/30 flex items-center justify-center text-red-600 shadow-xl shadow-red-500/20">
          <XCircle size={36} strokeWidth={2.5} />
        </div>
        <div>
          <p className="font-black text-zinc-900 dark:text-white text-xl">{u.error_occurred ?? 'Upgrade Incomplete'}</p>
          <p className="text-sm text-zinc-500 mt-2">
            {activeOrder?.failure_reason || ''}
          </p>
        </div>
        <button
          onClick={() => setStep('configure')}
          className="bg-zinc-800 text-white font-bold px-6 py-2.5 rounded-xl text-xs hover:bg-zinc-700 transition-all"
        >
          {u.try_again ?? 'Try Again'}
        </button>
      </div>
    );
  }

  return (
    <div className="space-y-5 max-w-md mx-auto py-6 px-4">
      <div>
        <h1 className="text-xl font-black text-zinc-900 dark:text-white">{u.buyer_upgrade_title ?? 'Upgrade Account Tier'}</h1>
        <p className="text-xs text-zinc-500 mt-0.5">{u.current_label ?? 'Current:'} <span className="font-bold uppercase">{tierDict[effectiveTier] ?? effectiveTier}</span></p>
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

          {error && (
            <p className="text-xs text-red-500">{error}</p>
          )}

          <div className="pt-2 flex gap-2">
            <button
              type="button"
              onClick={handleVerifyNow}
              disabled={loading}
              className="flex-1 bg-[#1769E0] hover:bg-[#1055BD] text-white py-2.5 rounded-xl text-xs font-bold flex items-center justify-center gap-1.5"
            >
              <RefreshCw size={12} className={loading ? 'animate-spin' : ''} />
              {activeOrder.provider === 'demo_mock' ? 'Refresh Test Status' : 'Verify Transaction Status'}
            </button>
            <button
              type="button"
              onClick={() => setStep('configure')}
              className="px-4 py-2.5 rounded-xl border border-zinc-200 dark:border-zinc-800 text-xs font-bold text-zinc-600 dark:text-zinc-400"
            >
              Back
            </button>
          </div>
        </div>
      ) : (
        <form onSubmit={handleSubmit} className="space-y-4">
          {/* Progressive Tier selector: NORMAL -> GOLD -> PREMIUM -> ULTRA */}
          <div className="grid grid-cols-3 gap-2.5">
            {upgradePathTiers.map(tOpt => {
              const unlocked = isValidProgressiveStep(effectiveTier, tOpt);
              return (
                <button key={tOpt} type="button" disabled={!unlocked} onClick={() => setTier(tOpt)}
                  className={`relative flex flex-col items-center gap-1.5 py-3.5 px-2.5 rounded-2xl border-2 transition-all ${
                    !unlocked
                      ? 'border-zinc-200/50 dark:border-zinc-800 opacity-50 cursor-not-allowed'
                      : tier === tOpt
                      ? tOpt === 'gold'
                        ? 'border-yellow-500 bg-yellow-500/10'
                        : tOpt === 'ultra'
                        ? 'border-emerald-500 bg-emerald-500/10'
                        : 'border-purple-500 bg-purple-500/10'
                      : 'border-zinc-200 dark:border-zinc-700 hover:border-zinc-300 dark:hover:border-zinc-600'
                  }`}>
                  {!unlocked && <Lock size={11} className="absolute top-2 right-2 text-zinc-400" />}
                  {tOpt === 'gold'
                    ? <Star size={18} className="text-yellow-500" />
                    : tOpt === 'ultra'
                    ? <Gem size={18} className="text-emerald-500" />
                    : <Crown size={18} className="text-purple-500" />}
                  <span className={`font-black text-xs uppercase ${
                    tOpt === 'gold' ? 'text-yellow-600 dark:text-yellow-400'
                    : tOpt === 'ultra' ? 'text-emerald-600 dark:text-emerald-400'
                    : 'text-purple-600 dark:text-purple-400'
                  }`}>
                    {tierDict[tOpt] ?? tOpt}
                  </span>
                  <span className="text-[11px] font-bold text-zinc-500">
                    ETB {(tierPriceMap[tOpt] ?? 0).toLocaleString()}
                  </span>
                </button>
              );
            })}
          </div>

          {/* Duration selector */}
          <div>
            <label className="text-xs font-black uppercase tracking-wider text-zinc-500 mb-2 block">{u.checkout_duration ?? 'Duration'}</label>
            <div className="grid grid-cols-4 gap-2">
              {DURATIONS.map(d => (
                <button key={d.days} type="button" onClick={() => setDuration(d.days)}
                  className={`py-2 text-xs font-bold rounded-xl border transition-all ${duration === d.days
                    ? 'border-[#1769E0] bg-[#1769E0] text-white shadow-xs'
                    : 'border-zinc-200 dark:border-zinc-700 text-zinc-600 dark:text-zinc-400 hover:border-zinc-300'
                    }`}>
                  {d.label}
                </button>
              ))}
            </div>
          </div>

          {/* Price summary */}
          <div className="flex items-center justify-between p-3.5 bg-zinc-50 dark:bg-zinc-800/50 rounded-xl border border-zinc-200 dark:border-zinc-700">
            <div>
              <span className="text-xs font-bold text-zinc-500">{u.checkout_total_price ?? 'Total Authoritative Price'}</span>
              <p className="text-xl font-black text-zinc-900 dark:text-white">ETB {calculatedPrice.toLocaleString()}</p>
            </div>
            <span className="text-xs font-bold text-emerald-600 bg-emerald-500/10 px-2.5 py-1 rounded-full border border-emerald-500/20 flex items-center gap-1">
              <Zap size={11} /> {u.verified ?? 'Auto-Activation'}
            </span>
          </div>

          {/* Authoritative KYC Gate */}
          {user?.token && (
            <TierUpgradeKYCGate
              targetTier={tier}
              track="buyer"
              token={user.token}
              variant="light"
              payerPhone={payerPhone}
              onPayerPhoneChange={setPayerPhone}
              onStatusChange={setKycReqs}
            />
          )}

          {/* Gateway selector */}
          <div>
            <label className="text-xs font-black uppercase tracking-wider text-zinc-500 mb-2 block">{u.checkout_select_method ?? 'Payment Rail'}</label>
            <div className="space-y-2">
              <label className={`flex items-center justify-between p-3 rounded-xl border cursor-pointer transition-all ${provider === 'telebirr'
                ? 'border-[#1769E0] bg-[#1769E0]/5 dark:bg-[#1769E0]/10'
                : 'border-zinc-200 dark:border-zinc-800 bg-white dark:bg-zinc-900'
                }`}>
                <div className="flex items-center gap-2.5">
                  <Smartphone size={16} className={provider === 'telebirr' ? 'text-[#1769E0]' : 'text-zinc-400'} />
                  <div>
                    <p className="text-xs font-bold text-zinc-900 dark:text-white">{lf.telebirr_direct ?? 'Telebirr SuperApp Direct'}</p>
                    <p className="text-[10px] text-zinc-500">{u.payment_method_telebirr_desc ?? 'Official Mobile Wallet'}</p>
                  </div>
                </div>
                <input
                  type="radio"
                  name="provider"
                  value="telebirr"
                  checked={provider === 'telebirr'}
                  onChange={() => setProvider('telebirr')}
                  className="hidden"
                />
              </label>

              <label className={`flex items-center justify-between p-3 rounded-xl border cursor-pointer transition-all ${provider === 'ethio_telecom'
                ? 'border-[#1769E0] bg-[#1769E0]/5 dark:bg-[#1769E0]/10'
                : 'border-zinc-200 dark:border-zinc-800 bg-white dark:bg-zinc-900'
                }`}>
                <div className="flex items-center gap-2.5">
                  <Phone size={16} className={provider === 'ethio_telecom' ? 'text-[#1769E0]' : 'text-zinc-400'} />
                  <div>
                    <p className="text-xs font-bold text-zinc-900 dark:text-white">{u.network_telebirr ?? 'Ethio Telecom TelePay'}</p>
                  </div>
                </div>
                <input
                  type="radio"
                  name="provider"
                  value="ethio_telecom"
                  checked={provider === 'ethio_telecom'}
                  onChange={() => setProvider('ethio_telecom')}
                  className="hidden"
                />
              </label>
            </div>
          </div>

          {/* Payer Phone */}
          <div>
            <label className="text-xs font-bold text-zinc-700 dark:text-zinc-300 mb-1.5 block">{u.checkout_payer_phone ?? 'Payer Phone Number'}</label>
            <input
              type="tel"
              value={payerPhone}
              onChange={e => { setPayerPhone(e.target.value); setPhoneError(''); }}
              placeholder="0911223344"
              className={inputCls}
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
            disabled={loading || Boolean(kycReqs && !kycReqs.is_eligible_to_checkout)}
            className="w-full bg-[#1769E0] hover:bg-[#1055BD] text-white font-bold py-3 rounded-2xl transition-all shadow-md shadow-[#1769E0]/20 flex items-center justify-center gap-2 text-sm disabled:opacity-50"
          >
            {loading
              ? <Spinner size={14} />
              : `${fmtTpl(u.seller_upgrade_header_tpl ?? 'Upgrade to {tier}', { tier: tierDict[tier] ?? tier.toUpperCase() })} · ETB ${calculatedPrice.toLocaleString()}`}
          </button>
        </form>
      )}
    </div>
  );
}
