'use client';
import { useState, useEffect, FormEvent } from 'react';
import { useAuth } from '@/context/AuthContext';
import { api, PaymentOrder, UpgradeKYCRequirements } from '@/lib/api';
import {
  X, Crown, Star, Gem, Phone, CheckCircle, AlertCircle,
  Loader2, Images, PhoneCall, TrendingDown, ShoppingCart,
  DollarSign, BarChart2, Zap, Shield, Sparkles,
  Smartphone, RefreshCw, XCircle, ExternalLink, Lock, Briefcase,
} from 'lucide-react';
import { validateEthioPhone } from '@/lib/validations/common';
import { TierUpgradeKYCGate } from '@/components/shared/TierUpgradeKYCGate';
import { PaymentReferenceSubmission } from '@/components/payment/PaymentReferenceSubmission';
import { nextProgressiveTier, isValidProgressiveStep } from '@/lib/constants/tiers';
import { INPUT_CLS_DARK as inputCls } from '@/lib/constants/styles';
import { useLocale } from '@/hooks/useLocale';
import { usePaymentSettings } from '@/hooks/usePaymentSettings';
import { fmtTpl } from '@/lib/i18n';

interface Props {
  currentTier: string;
  initialTier?: 'gold' | 'premium' | 'ultra';
  onClose: () => void;
  onSuccess: () => void;
}

interface Perk { icon: any; text: string; highlight?: boolean }

export function TierUpgradeModal({ currentTier, initialTier, onClose, onSuccess }: Props) {
  const { user, entitlements, refreshEntitlements } = useAuth();
  const { t } = useLocale();
  const { settings } = usePaymentSettings();
  const tierDict = (t as any).tier ?? {};
  const u = (t as any).ui ?? {};
  const lf = (t as any).listing_fee ?? {};

  const TIER_DATA: Record<string, {
    gradient: string; border: string; glow: string;
    iconColor: string; textColor: string; badgeBg: string;
    label: string;
    perks: Perk[];
  }> = {
    gold: {
      gradient: 'from-yellow-400 via-amber-400 to-orange-400',
      border: 'border-yellow-400/40',
      glow: 'shadow-yellow-500/20',
      iconColor: 'text-yellow-400',
      textColor: 'text-yellow-300',
      badgeBg: 'bg-yellow-500/20',
      label: tierDict.gold ?? 'Gold',
      perks: [
        { icon: Images, text: fmtTpl(tierDict.perk_images_tpl ?? 'Up to {count} product images', { count: settings.gold_max_images }), highlight: true },
        { icon: PhoneCall, text: tierDict.perk_phones_gold ?? '3 additional contact phones', highlight: true },
        { icon: ShoppingCart, text: tierDict.perk_orders ?? 'View & manage order requests', highlight: true },
        { icon: DollarSign, text: tierDict.perk_sales ?? 'View sales & transactions', highlight: true },
        { icon: TrendingDown, text: fmtTpl(tierDict.perk_fee_tpl ?? 'Lower listing fee ({rate}% startup)', { rate: settings.gold_startup_fee }) },
        { icon: Shield, text: tierDict.perk_priority ?? 'Priority listing visibility' },
      ],
    },
    premium: {
      gradient: 'from-purple-500 via-violet-500 to-indigo-500',
      border: 'border-purple-400/40',
      glow: 'shadow-purple-500/20',
      iconColor: 'text-purple-400',
      textColor: 'text-purple-300',
      badgeBg: 'bg-purple-500/20',
      label: tierDict.premium ?? 'Premium',
      perks: [
        { icon: Images, text: fmtTpl(tierDict.perk_images_tpl ?? 'Up to {count} product images', { count: settings.premium_max_images }), highlight: true },
        { icon: PhoneCall, text: tierDict.perk_phones_premium ?? 'Unlimited contact phones', highlight: true },
        { icon: ShoppingCart, text: tierDict.perk_orders ?? 'View & manage order requests', highlight: true },
        { icon: DollarSign, text: tierDict.perk_sales ?? 'View sales & transactions', highlight: true },
        { icon: BarChart2, text: tierDict.perk_analytics ?? 'Advanced analytics dashboard', highlight: true },
        { icon: TrendingDown, text: fmtTpl(tierDict.perk_fee_tpl ?? 'Lowest listing fee ({rate}% startup)', { rate: settings.premium_startup_fee }) },
        { icon: Sparkles, text: `${tierDict.perk_priority ?? 'Priority listing visibility'} · ${tierDict.perk_support ?? 'Dedicated support'}` },
      ],
    },
    ultra: {
      gradient: 'from-emerald-500 via-teal-500 to-cyan-500',
      border: 'border-emerald-400/40',
      glow: 'shadow-emerald-500/20',
      iconColor: 'text-emerald-400',
      textColor: 'text-emerald-300',
      badgeBg: 'bg-emerald-500/20',
      label: tierDict.ultra ?? 'Ultra',
      perks: [
        { icon: Briefcase, text: 'Multi-branch Enterprise Workspaces & Staff RBAC', highlight: true },
        { icon: Images, text: 'Up to 30 listing images & 10 branches', highlight: true },
        { icon: Zap, text: 'Custom domain CNAME verification & webhooks/API keys', highlight: true },
        { icon: DollarSign, text: 'Payment requests, CRM & workflow automations', highlight: true },
        { icon: TrendingDown, text: 'Lowest platform startup fee (1%)', highlight: true },
      ],
    },
  };

  const effectiveTier = entitlements?.membership_tier || currentTier || 'normal';
  const nextAllowedTier = nextProgressiveTier(effectiveTier);
  const allUpgradeTiers = (['gold', 'premium', 'ultra'] as const);
  const resolvedInitial =
    initialTier && isValidProgressiveStep(effectiveTier, initialTier)
      ? initialTier
      : (nextAllowedTier ?? 'gold');

  const [selectedTier, setSelectedTier] = useState<'gold' | 'premium' | 'ultra'>(resolvedInitial);
  const [step, setStep]         = useState<'pick' | 'pay' | 'processing' | 'done' | 'failed'>('pick');
  const [provider, setProvider] = useState<'telebirr' | 'ethio_telecom'>('telebirr');
  const [goldPrice, setGoldPrice] = useState(500);
  const [premiumPrice, setPremiumPrice] = useState(2000);
  const [ultraPrice, setUltraPrice] = useState(7500);
  const [phone, setPhone]       = useState(user?.phone ?? '');
  const [saving, setSaving]     = useState(false);
  const [error, setError]       = useState('');
  const [phoneErr, setPhoneErr] = useState('');
  const [kycReqs, setKycReqs]   = useState<UpgradeKYCRequirements | null>(null);
  const [activeOrder, setActiveOrder] = useState<PaymentOrder | null>(null);
  const [upgradeStatusMsg, setUpgradeStatusMsg] = useState('');

  useEffect(() => {
    let mounted = true;
    Promise.all([
      api.getMembershipPlans().catch(() => null),
      api.getPaymentPricing().catch(() => null),
    ]).then(([plansRes, pricingRes]) => {
      if (!mounted) return;
      if (plansRes?.plans) {
        for (const item of plansRes.plans) {
          if (item.plan.tier_code === 'gold' && item.plan.monthly_price_etb > 0) setGoldPrice(item.plan.monthly_price_etb);
          if (item.plan.tier_code === 'premium' && item.plan.monthly_price_etb > 0) setPremiumPrice(item.plan.monthly_price_etb);
          if (item.plan.tier_code === 'ultra' && item.plan.monthly_price_etb > 0) setUltraPrice(item.plan.monthly_price_etb);
        }
      }
      if (pricingRes?.pricing?.seller_gold_price_etb) setGoldPrice(pricingRes.pricing.seller_gold_price_etb);
      if (pricingRes?.pricing?.seller_premium_price_etb) setPremiumPrice(pricingRes.pricing.seller_premium_price_etb);
    });
    return () => { mounted = false; };
  }, []);

  const tierPrices: Record<string, number> = { gold: goldPrice, premium: premiumPrice, ultra: ultraPrice };
  const price = tierPrices[selectedTier] ?? 500;
  const td    = TIER_DATA[selectedTier] ?? TIER_DATA.gold;

  const handleCheckout = async (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    if (!user?.token) return;

    if (!isValidProgressiveStep(effectiveTier, selectedTier)) {
      setError(`Progressive membership required: upgrade from ${effectiveTier.toUpperCase()} to ${(nextAllowedTier ?? 'next tier').toUpperCase()} first.`);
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

    const pr = validateEthioPhone(phone);
    if (!pr.valid) {
      setPhoneErr(pr.error ?? 'Invalid Ethiopian phone number');
      return;
    }
    setPhoneErr('');
    setSaving(true);
    setError('');
    setUpgradeStatusMsg('');
    try {
      const res = await api.initiateMembershipUpgrade({
        target_tier: selectedTier,
        provider_code: provider,
        duration_days: 30,
        payer_phone: pr.normalized,
        idempotency_key: `MODAL-${user.id}-${selectedTier}-${Date.now()}`,
      }, user.token);

      if (res.upgrade?.status === 'successful') {
        await refreshEntitlements().catch(() => {});
        setStep('done');
        return;
      }

      if (res.payment_order) {
        setActiveOrder({
          ...res.payment_order,
          checkout_url: res.checkout_url || res.payment_order.checkout_url,
        });
      } else {
        setActiveOrder({
          order_id: res.upgrade?.payment_order_id || res.upgrade?.upgrade_uid || 'PENDING',
          order_type: 'tier_upgrade',
          status: (res.upgrade?.status || 'PENDING').toUpperCase(),
          amount: res.upgrade?.amount ?? price,
          currency: 'ETB',
          provider,
          is_demo: false,
          checkout_url: res.checkout_url,
          created_at: new Date().toISOString(),
        } as PaymentOrder);
      }
      setUpgradeStatusMsg(res.message || '');
      setStep('processing');
    } catch (err: any) {
      setError(err?.message ?? 'Failed to initiate upgrade checkout');
    } finally {
      setSaving(false);
    }
  };

  const handleVerifyNow = async () => {
    if (!user?.token || !activeOrder) return;
    setSaving(true);
    setError('');
    try {
      const res = await api.verifyPaymentOrder(activeOrder.order_id, user.token);
      setActiveOrder(res);
      if (res.status === 'SUCCESSFUL') {
        await refreshEntitlements().catch(() => {});
        setStep('done');
      } else if (['FAILED', 'CANCELLED', 'EXPIRED'].includes(res.status)) {
        setStep('failed');
      }
    } catch (err: any) {
      setError(err?.message ?? 'Failed to verify payment');
    } finally {
      setSaving(false);
    }
  };

  return (
    <div className="fixed inset-0 z-50 flex items-end sm:items-center justify-center p-0 sm:p-4">
      <div className="absolute inset-0 bg-black/75 backdrop-blur-md" onClick={onClose} />

      <div className="relative z-10 w-full sm:max-w-lg bg-[#0d1117] border border-white/10 rounded-t-3xl sm:rounded-3xl shadow-2xl overflow-hidden flex flex-col max-h-[95vh] sm:max-h-[90vh]">
        <div className={`h-1 w-full bg-gradient-to-r ${td.gradient}`} />

        {/* Header */}
        <div className="flex items-center justify-between px-5 pt-5 pb-3 shrink-0">
          <div className="flex items-center gap-2.5">
            <div className={`w-8 h-8 rounded-xl bg-gradient-to-br ${td.gradient} flex items-center justify-center shadow-lg ${td.glow}`}>
              {selectedTier === 'gold' ? <Star size={16} className="text-white" /> : selectedTier === 'ultra' ? <Gem size={16} className="text-white" /> : <Crown size={16} className="text-white" />}
            </div>
            <div>
              <h2 className="text-base font-black text-white leading-none">
                {fmtTpl(u.seller_upgrade_header_tpl ?? 'Upgrade to {tier}', { tier: td.label })}
              </h2>
              <p className="text-[10px] text-white/40 mt-0.5">{u.kyc_title ?? 'National ID KYC'}</p>
            </div>
          </div>
          <button type="button" onClick={onClose}
            className="w-8 h-8 rounded-xl bg-white/5 hover:bg-white/10 flex items-center justify-center text-white/40 hover:text-white transition-all">
            <X size={15} />
          </button>
        </div>

        {/* Step indicator */}
        {step !== 'done' && step !== 'failed' && (
          <div className="flex items-center gap-2 px-5 pb-3 shrink-0">
            {(['pick', 'pay', 'processing'] as const).map((s, i) => (
              <div key={s} className="flex items-center gap-2">
                <div className={`w-6 h-6 rounded-full flex items-center justify-center text-[10px] font-black transition-all ${
                  step === s ? `bg-gradient-to-br ${td.gradient} text-white shadow-md` :
                  ((step === 'pay' && i < 1) || (step === 'processing' && i < 2)) ? 'bg-green-500 text-white' :
                  'bg-white/10 text-white/30'
                }`}>
                  {((step === 'pay' && i < 1) || (step === 'processing' && i < 2)) ? <CheckCircle size={12} /> : i + 1}
                </div>
                <span className={`text-[10px] font-bold ${step === s ? 'text-white' : 'text-white/30'}`}>
                  {s === 'pick' ? (tierDict.your_tier ?? 'Tier') : s === 'pay' ? (u.kyc_verify_otp ?? 'ID & Pay') : (u.verified ?? 'Verify')}
                </span>
                {i < 2 && <div className="w-5 h-px bg-white/10" />}
              </div>
            ))}
          </div>
        )}

        {/* DONE */}
        {step === 'done' && (
          <div className="px-5 pb-8 pt-4 text-center space-y-5 flex-1 flex flex-col items-center justify-center">
            <div className={`w-20 h-20 rounded-full bg-gradient-to-br ${td.gradient} flex items-center justify-center shadow-2xl ${td.glow}`}>
              <CheckCircle size={40} className="text-white" strokeWidth={2} />
            </div>
            <div>
              <h3 className="text-xl font-black text-white">{u.checkout_success_title ?? 'Upgrade Activated!'}</h3>
              <p className="text-sm text-white/50 mt-2 leading-relaxed">
                {u.upgrade_success ?? 'Successfully upgraded to'} <span className={`font-black ${td.textColor}`}>{td.label}</span>
              </p>
            </div>
            <button onClick={() => { onSuccess(); onClose(); }}
              className={`w-full py-3.5 rounded-2xl bg-gradient-to-r ${td.gradient} text-white font-black text-sm shadow-lg ${td.glow} hover:opacity-90 transition-all`}>
              {u.ok ?? 'Done'}
            </button>
          </div>
        )}

        {/* FAILED */}
        {step === 'failed' && (
          <div className="px-5 pb-8 pt-4 text-center space-y-5 flex-1 flex flex-col items-center justify-center">
            <div className="w-16 h-16 rounded-full bg-red-500/20 flex items-center justify-center text-red-400">
              <XCircle size={34} />
            </div>
            <div>
              <h3 className="text-lg font-black text-white">{u.error_occurred ?? 'Payment Unsuccessful'}</h3>
              <p className="text-xs text-white/50 mt-1">{activeOrder?.failure_reason || ''}</p>
            </div>
            <button onClick={() => setStep('pay')}
              className="px-6 py-2.5 rounded-xl bg-white/10 hover:bg-white/15 text-white font-bold text-xs">
              {u.try_again ?? 'Try Again'}
            </button>
          </div>
        )}

        {/* PICK TIER */}
        {step === 'pick' && (
          <div className="flex flex-col overflow-hidden flex-1">
            <div className="px-5 pb-4 space-y-4 overflow-y-auto flex-1">
              <div className="grid grid-cols-3 gap-2.5">
                {allUpgradeTiers.map(t => {
                  const d = TIER_DATA[t];
                  const unlocked = isValidProgressiveStep(effectiveTier, t);
                  const active = selectedTier === t;
                  return (
                    <button key={t} type="button" disabled={!unlocked} onClick={() => setSelectedTier(t)}
                      className={`relative flex flex-col items-center gap-1.5 p-3 rounded-2xl border-2 transition-all text-center ${
                        !unlocked
                          ? 'border-white/5 bg-white/[0.01] opacity-45 cursor-not-allowed'
                          : active
                          ? `${d.border} ${d.badgeBg} shadow-lg ${d.glow}`
                          : 'border-white/10 bg-white/[0.03] hover:border-white/20'
                      }`}>
                      {active && (
                        <div className={`absolute top-2 right-2 w-4 h-4 rounded-full bg-gradient-to-br ${d.gradient} flex items-center justify-center`}>
                          <CheckCircle size={10} className="text-white" />
                        </div>
                      )}
                      {!unlocked && (
                        <div className="absolute top-2 right-2 text-white/40">
                          <Lock size={11} />
                        </div>
                      )}
                      <div className={`w-9 h-9 rounded-xl bg-gradient-to-br ${d.gradient} flex items-center justify-center shadow-md`}>
                        {t === 'gold' ? <Star size={16} className="text-white" /> : t === 'ultra' ? <Gem size={16} className="text-white" /> : <Crown size={16} className="text-white" />}
                      </div>
                      <p className={`text-xs font-black ${active ? 'text-white' : 'text-white/60'}`}>{d.label}</p>
                      <p className={`text-[11px] font-black ${active ? d.textColor : 'text-white/40'}`}>ETB {(tierPrices[t] ?? 0).toLocaleString()}</p>
                    </button>
                  );
                })}
              </div>

              <div className="space-y-1.5">
                <p className="text-[10px] font-black uppercase tracking-widest text-white/30 px-0.5">
                  {selectedTier === 'gold'
                    ? (tierDict.gold_perks_title ?? 'Gold Tier Perks')
                    : selectedTier === 'ultra'
                    ? 'Ultra Enterprise Perks'
                    : (tierDict.premium_perks_title ?? 'Premium Tier Perks')}
                </p>
                {td.perks.map((p, i) => (
                  <div key={i} className={`flex items-center gap-3 px-3 py-2.5 rounded-xl transition-all ${
                    p.highlight ? `${td.badgeBg} border ${td.border}` : 'bg-white/[0.02]'
                  }`}>
                    <div className={`w-7 h-7 rounded-lg flex items-center justify-center shrink-0 ${
                      p.highlight ? `bg-gradient-to-br ${td.gradient}` : 'bg-white/5'
                    }`}>
                      <p.icon size={13} className={p.highlight ? 'text-white' : 'text-white/30'} />
                    </div>
                    <span className={`text-xs font-semibold ${p.highlight ? 'text-white' : 'text-white/40'}`}>{p.text}</span>
                    {p.highlight && <Zap size={10} className={`ml-auto shrink-0 ${td.iconColor}`} />}
                  </div>
                ))}
              </div>
            </div>

            <div className="px-5 py-4 border-t border-white/5 flex gap-2.5 shrink-0">
              <button type="button" onClick={onClose}
                className="flex-1 py-3 rounded-2xl bg-white/5 text-white/50 text-sm font-bold hover:bg-white/10 transition-all">
                {(t as any).referral?.cancel ?? 'Cancel'}
              </button>
              <button type="button" onClick={() => setStep('pay')}
                className={`flex-1 py-3 rounded-2xl bg-gradient-to-r ${td.gradient} text-white text-sm font-black shadow-lg ${td.glow} hover:opacity-90 transition-all flex items-center justify-center gap-2`}>
                {u.next ?? 'Continue'} <Zap size={13} />
              </button>
            </div>
          </div>
        )}

        {/* KYC + PAY */}
        {step === 'pay' && (
          <form onSubmit={handleCheckout} className="flex flex-col overflow-hidden flex-1">
            <div className="px-5 pb-4 space-y-4 overflow-y-auto flex-1">
              <div className={`flex items-center justify-between p-4 rounded-2xl border ${td.border} ${td.badgeBg}`}>
                <div>
                  <p className="text-[10px] text-white/40 uppercase tracking-widest">{tierDict.upgrade_fee_label ?? 'Upgrade fee'}</p>
                  <p className="text-2xl font-black text-white mt-0.5">ETB {price.toLocaleString()}</p>
                </div>
                <div className={`w-11 h-11 rounded-2xl bg-gradient-to-br ${td.gradient} flex items-center justify-center shadow-lg`}>
                  {selectedTier === 'gold' ? <Star size={20} className="text-white" /> : selectedTier === 'ultra' ? <Gem size={20} className="text-white" /> : <Crown size={20} className="text-white" />}
                </div>
              </div>

              {user?.token && (
                <TierUpgradeKYCGate
                  targetTier={selectedTier}
                  track="seller"
                  token={user.token}
                  variant="dark"
                  payerPhone={phone}
                  onPayerPhoneChange={setPhone}
                  onStatusChange={setKycReqs}
                />
              )}

              <div>
                <p className="text-[10px] font-black uppercase tracking-widest text-white/30 mb-2">{u.checkout_select_method ?? 'Payment Gateway'}</p>
                <div className="grid grid-cols-1 gap-2">
                  <button type="button" onClick={() => setProvider('telebirr')}
                    className={`flex items-center justify-between p-3 rounded-xl border text-left ${
                      provider === 'telebirr' ? 'border-[#1769E0] bg-[#1769E0]/15 text-white' : 'border-white/10 text-white/50'
                    }`}>
                    <span className="flex items-center gap-2 text-xs font-bold"><Smartphone size={14} /> {lf.telebirr_direct ?? 'Telebirr SuperApp Direct'}</span>
                  </button>
                  <button type="button" onClick={() => setProvider('ethio_telecom')}
                    className={`flex items-center justify-between p-3 rounded-xl border text-left ${
                      provider === 'ethio_telecom' ? 'border-[#1769E0] bg-[#1769E0]/15 text-white' : 'border-white/10 text-white/50'
                    }`}>
                    <span className="flex items-center gap-2 text-xs font-bold"><Phone size={14} /> {u.network_telebirr ?? 'Ethio Telecom TelePay'}</span>
                  </button>
                </div>
              </div>

              <div>
                <label className="text-[10px] font-black uppercase tracking-widest text-white/30 block mb-1.5">
                  {u.checkout_payer_phone ?? tierDict.payer_phone ?? 'Payer Phone Number'}
                </label>
                <div className="relative">
                  <Phone size={13} className="absolute left-3.5 top-1/2 -translate-y-1/2 text-white/30 pointer-events-none" />
                  <input type="tel" value={phone} onChange={e => { setPhone(e.target.value); setPhoneErr(''); }}
                    placeholder="0911223344" className={inputCls + ' pl-10'} />
                </div>
                {phoneErr && (
                  <p className="text-[10px] text-red-400 mt-1 flex items-center gap-1">
                    <AlertCircle size={9} /> {phoneErr}
                  </p>
                )}
              </div>

              {error && (
                <div className="flex items-start gap-2.5 bg-red-500/10 border border-red-500/20 rounded-xl px-3.5 py-3">
                  <AlertCircle size={14} className="text-red-400 shrink-0 mt-0.5" />
                  <p className="text-xs text-red-400">{error}</p>
                </div>
              )}
            </div>

            <div className="px-5 py-4 border-t border-white/5 flex gap-2.5 shrink-0">
              <button type="button" onClick={() => { setStep('pick'); setError(''); }}
                className="flex-1 py-3 rounded-2xl bg-white/5 text-white/50 text-sm font-bold hover:bg-white/10 transition-all">
                ← {u.back ?? 'Back'}
              </button>
              <button type="submit" disabled={saving || Boolean(kycReqs && !kycReqs.is_eligible_to_checkout)}
                className={`flex-1 py-3 rounded-2xl bg-gradient-to-r ${td.gradient} text-white text-sm font-black shadow-lg ${td.glow} hover:opacity-90 transition-all disabled:opacity-40 flex items-center justify-center gap-2`}>
                {saving ? <><Loader2 size={14} className="animate-spin" /> {u.checkout_submitting ?? 'Submitting...'}</> : `ETB ${price.toLocaleString()}`}
              </button>
            </div>
          </form>
        )}

        {/* PROCESSING */}
        {step === 'processing' && activeOrder && (
          <div className="px-5 pb-6 space-y-4 overflow-y-auto flex-1">
            <div className="flex items-center justify-between p-3.5 rounded-2xl bg-white/[0.04] border border-white/10">
              <div>
                <p className="text-[10px] text-white/40 uppercase font-mono">Order Ref</p>
                <p className="text-xs font-mono font-bold text-white">{activeOrder.order_id}</p>
              </div>
              <span className="px-2.5 py-0.5 rounded-full text-[10px] font-black uppercase bg-amber-500/20 text-amber-300">
                {activeOrder.status}
              </span>
            </div>

            {upgradeStatusMsg && (
              <p className="text-xs text-white/60 bg-white/[0.03] border border-white/10 rounded-xl px-3.5 py-2.5">
                {upgradeStatusMsg}
              </p>
            )}

            {activeOrder.is_demo && activeOrder.provider === 'demo_mock' && (
              <div className="rounded-xl border border-amber-500/30 bg-amber-500/10 px-3.5 py-2.5 text-xs text-amber-200">
                <strong>TEST ONLY — no payment was made.</strong> This request waits for an authorized development administrator decision.
              </div>
            )}

            {activeOrder.checkout_url && (
              <a href={activeOrder.checkout_url} target="_blank" rel="noreferrer"
                className="inline-flex items-center gap-1.5 text-xs font-bold text-[#38A5FF] hover:underline">
                Open Provider Checkout <ExternalLink size={12} />
              </a>
            )}

            {activeOrder.order_type === 'tier_upgrade' && !activeOrder.is_demo && activeOrder.provider !== 'demo_mock' && user?.token && (
              <PaymentReferenceSubmission orderID={activeOrder.order_id} provider={activeOrder.provider} isDemo={activeOrder.is_demo} token={user.token} />
            )}

            {error && (
              <p className="text-xs text-red-400">{error}</p>
            )}

            <button type="button" onClick={handleVerifyNow} disabled={saving}
              className="w-full py-3 rounded-xl bg-[#1769E0] hover:bg-[#1055BD] text-white text-xs font-black flex items-center justify-center gap-2">
              <RefreshCw size={13} className={saving ? 'animate-spin' : ''} /> {activeOrder.provider === 'demo_mock' ? 'Refresh Test Status' : 'Verify Transaction Status'}
            </button>
          </div>
        )}
      </div>
    </div>
  );
}
