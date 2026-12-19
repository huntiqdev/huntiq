'use client';

import { useEffect, useState } from 'react';
import Link from 'next/link';
import { useAuth } from '@/context/AuthContext';
import { api, PlanCatalogItem, MembershipUpgradeTransaction, PaymentOrder } from '@/lib/api';
import { TIER_ICON, TIER_COLOR, isValidProgressiveStep } from '@/lib/constants/tiers';
import { TierUpgradeKYCGate } from '@/components/shared/TierUpgradeKYCGate';
import { PaymentReferenceSubmission } from '@/components/payment/PaymentReferenceSubmission';
import {
  ShieldCheck, Crown, Star, Gem, Eye, EyeOff, Lock,
  CheckCircle2, ArrowRight, Building2, User, AlertCircle, XCircle,
  ShoppingBag, Store, Home, Megaphone, Briefcase, CreditCard, BarChart2,
} from 'lucide-react';

export function MasterAccountPanels() {
  const { user, entitlements, refreshEntitlements, updateUserProfile } = useAuth();
  const [plans, setPlans] = useState<PlanCatalogItem[]>([]);
  const [upgrades, setUpgrades] = useState<MembershipUpgradeTransaction[]>([]);
  const [activePaymentOrder, setActivePaymentOrder] = useState<PaymentOrder | null>(null);
  const [displayName, setDisplayName] = useState('');
  const [savingName, setSavingName] = useState(false);
  const [savingBadge, setSavingBadge] = useState(false);
  const [upgrading, setUpgrading] = useState(false);
  const [payerPhone, setPayerPhone] = useState(user?.phone ?? '');
  const [msg, setMsg] = useState('');
  const [err, setErr] = useState('');

  const loadData = async () => {
    try {
      const [plansRes, upgRes] = await Promise.all([
        api.getMembershipPlans().catch(() => ({ plans: [] })),
        user?.token ? api.listMyUpgrades(user.token).catch(() => ({ upgrades: [] })) : Promise.resolve({ upgrades: [] }),
      ]);
      setPlans(plansRes.plans ?? []);
      setUpgrades(upgRes.upgrades ?? []);
    } catch {}
  };

  useEffect(() => {
    loadData();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [user?.token]);

  useEffect(() => {
    if (entitlements?.display_name) setDisplayName(entitlements.display_name);
    else if (user?.displayName || user?.name) setDisplayName(user.displayName || user.name || '');
  }, [entitlements?.display_name, user?.displayName, user?.name]);

  if (!user) return null;

  const curTier = entitlements?.membership_tier ?? user.membershipTier ?? 'normal';
  const nextTier = entitlements?.next_progressive_tier ?? null;
  const badgeVisible = entitlements?.show_membership_badge ?? user.showMembershipBadge ?? true;

  const handleSaveDisplayName = async () => {
    if (!displayName.trim()) return;
    setSavingName(true);
    setMsg('');
    setErr('');
    try {
      const res = await api.updateDisplayName(displayName.trim(), user.token);
      updateUserProfile({ name: res.display_name, displayName: res.display_name });
      await refreshEntitlements();
      setMsg('Display name updated. Verified legal name remains unchanged.');
    } catch (e: any) {
      setErr(e?.message ?? 'Could not update display name');
    } finally {
      setSavingName(false);
    }
  };

  const handleToggleBadge = async () => {
    setSavingBadge(true);
    setMsg('');
    setErr('');
    try {
      const nextVal = !badgeVisible;
      await api.setBadgeVisibility(nextVal, user.token);
      updateUserProfile({ showMembershipBadge: nextVal });
      await refreshEntitlements();
      setMsg(nextVal ? 'Public membership badge is now visible.' : 'Public membership badge hidden; all tier privileges remain active.');
    } catch (e: any) {
      setErr(e?.message ?? 'Could not update badge visibility');
    } finally {
      setSavingBadge(false);
    }
  };

  const handleInitiateNextUpgrade = async (target: 'gold' | 'premium' | 'ultra') => {
    setUpgrading(true);
    setMsg('');
    setErr('');
    try {
      const res = await api.initiateMembershipUpgrade({
        target_tier: target,
        provider_code: 'telebirr',
        duration_days: 30,
        payer_phone: payerPhone || user.phone,
        idempotency_key: `UI-${user.id}-${target}-${Date.now()}`,
      }, user.token);
      let paymentOrder = res.payment_order ?? null;
      const orderID = res.upgrade?.payment_order_id;
      if (!paymentOrder && orderID) {
        paymentOrder = await api.getPaymentOrder(orderID, user.token).catch(() => null);
      }
      setActivePaymentOrder(paymentOrder);
      setMsg(`${res.message} (Order: ${res.upgrade.payment_order_id}, State: ${res.upgrade.status})`);
      await loadData();
    } catch (e: any) {
      setErr(e?.message ?? 'Upgrade initiation failed');
    } finally {
      setUpgrading(false);
    }
  };

  const handleCancelUpgrade = async (uid: string) => {
    setErr('');
    try {
      await api.cancelMembershipUpgrade(uid, 'Cancelled from dashboard', user.token);
      await loadData();
      setMsg('Pending upgrade cancelled.');
    } catch (e: any) {
      setErr(e?.message ?? 'Failed to cancel upgrade');
    }
  };

  const capabilityModules = [
    { key: 'buyer', label: 'Buying', href: '/products?type=sale', icon: ShoppingBag, unlocked: true },
    { key: 'seller', label: 'Selling', href: '/seller/products', icon: Store, unlocked: true },
    { key: 'renter', label: 'Renting', href: '/products?type=rent', icon: Home, unlocked: true },
    { key: 'landlord', label: 'Property Management', href: '/seller/product/new?type=rent', icon: Building2, unlocked: true },
    { key: 'service_provider', label: 'Services & Announcements', href: '/seller/product/new?type=announce', icon: Megaphone, unlocked: true },
    { key: 'orders', label: 'Orders & Leads', href: '/seller/orders', icon: CreditCard, unlocked: Boolean(entitlements?.features?.can_view_orders) },
    { key: 'analytics', label: 'Analytics', href: '/seller/analytics', icon: BarChart2, unlocked: Boolean(entitlements?.features?.can_view_analytics) },
    { key: 'ultra', label: 'ULTRA Enterprise', href: '/seller/ultra', icon: Briefcase, unlocked: Boolean(entitlements?.features?.ultra_workspace_enabled) },
  ];

  const TierBadgeIcon = TIER_ICON[curTier];

  return (
    <div className="space-y-5" data-testid="master-account-panels">
      {/* Unified Master Account Capabilities Matrix */}
      <div className="bg-white dark:bg-zinc-900 border border-zinc-200 dark:border-zinc-800 rounded-2xl p-4 space-y-3">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <div>
            <p className="text-[10px] font-black uppercase tracking-widest text-[#1769E0]">Unified Master Account</p>
            <h2 className="text-sm font-black text-zinc-900 dark:text-white flex items-center gap-2">
              All Activities Under One Account
              <span className={`inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-[10px] font-black uppercase border ${TIER_COLOR[curTier]} border-current/25`}>
                {TierBadgeIcon && <TierBadgeIcon size={11} />} {curTier}
              </span>
            </h2>
          </div>

          {curTier !== 'normal' && (
            <button
              type="button"
              onClick={handleToggleBadge}
              disabled={savingBadge}
              className="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-xl border border-zinc-200 dark:border-zinc-700 text-xs font-bold hover:bg-zinc-100 dark:hover:bg-zinc-800"
            >
              {badgeVisible ? <Eye size={13} className="text-emerald-500" /> : <EyeOff size={13} className="text-zinc-400" />}
              {badgeVisible ? 'Public Badge: Shown' : 'Public Badge: Hidden'}
            </button>
          )}
        </div>

        <div className="grid grid-cols-2 sm:grid-cols-4 gap-2.5">
          {capabilityModules.map(mod => (
            <Link
              key={mod.key}
              href={mod.unlocked ? mod.href : '#membership-progression'}
              className={`p-3 rounded-xl border transition-all flex items-center gap-2.5 ${
                mod.unlocked
                  ? 'border-zinc-200 dark:border-zinc-800 hover:border-[#1769E0]/50 bg-zinc-50/70 dark:bg-white/[0.02]'
                  : 'border-zinc-200/50 dark:border-zinc-800/50 opacity-60 bg-zinc-100/40 dark:bg-white/[0.01]'
              }`}
            >
              <mod.icon size={15} className={mod.unlocked ? 'text-[#1769E0] shrink-0' : 'text-zinc-400 shrink-0'} />
              <div className="min-w-0 flex-1">
                <p className="text-xs font-bold text-zinc-900 dark:text-white truncate">{mod.label}</p>
                <p className="text-[10px] text-zinc-500">{mod.unlocked ? 'Active' : 'Upgrade Required'}</p>
              </div>
              {!mod.unlocked && <Lock size={11} className="text-zinc-400 shrink-0" />}
            </Link>
          ))}
        </div>
      </div>

      {/* Display Name vs Verified Legal Name Separation */}
      <div className="bg-white dark:bg-zinc-900 border border-zinc-200 dark:border-zinc-800 rounded-2xl p-4 grid grid-cols-1 md:grid-cols-2 gap-4">
        <div className="space-y-2">
          <label className="text-[10px] font-black uppercase tracking-wider text-zinc-500 flex items-center gap-1.5">
            <User size={12} /> Display Name (Editable Public Identity)
          </label>
          <div className="flex gap-2">
            <input
              value={displayName}
              onChange={e => setDisplayName(e.target.value)}
              className="flex-1 bg-zinc-50 dark:bg-zinc-800 border border-zinc-200 dark:border-zinc-700 rounded-xl px-3 py-2 text-xs outline-none focus:border-[#1769E0]"
              placeholder="Display name"
            />
            <button
              type="button"
              onClick={handleSaveDisplayName}
              disabled={savingName}
              className="px-3 py-2 rounded-xl bg-[#1769E0] text-white text-xs font-bold disabled:opacity-50"
            >
              {savingName ? 'Saving...' : 'Update'}
            </button>
          </div>
          <p className="text-[11px] text-zinc-500">All users including NORMAL accounts can update their public display name here.</p>
        </div>

        <div className="space-y-2">
          <label className="text-[10px] font-black uppercase tracking-wider text-zinc-500 flex items-center gap-1.5">
            <ShieldCheck size={12} /> Verified Legal Name (Read-Only Provider Record)
          </label>
          <div className="bg-zinc-50 dark:bg-zinc-800/60 border border-zinc-200 dark:border-zinc-700 rounded-xl px-3 py-2 text-xs flex items-center justify-between">
            <span className="font-semibold text-zinc-800 dark:text-zinc-200">
              {entitlements?.legal_name || 'Not yet retrieved from official National ID provider'}
            </span>
            <span className="text-[10px] font-bold uppercase px-2 py-0.5 rounded-full bg-zinc-200/70 dark:bg-zinc-700 text-zinc-700 dark:text-zinc-300">
              {entitlements?.identity_verification_status ?? 'unverified'}
            </span>
          </div>
          <p className="text-[11px] text-zinc-500">Populated strictly from verified NIDP responses; cannot be edited manually.</p>
        </div>
      </div>

      {/* Progressive Membership Journey: NORMAL -> GOLD -> PREMIUM -> ULTRA */}
      <div id="membership-progression" className="bg-white dark:bg-zinc-900 border border-zinc-200 dark:border-zinc-800 rounded-2xl p-4 space-y-4">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <div>
            <p className="text-[10px] font-black uppercase tracking-widest text-amber-500">Progressive Membership Path</p>
            <h3 className="text-sm font-black text-zinc-900 dark:text-white">NORMAL → GOLD → PREMIUM → ULTRA</h3>
          </div>
          {nextTier && (
            <span className="text-xs font-bold text-[#1769E0]">
              Next Allowed Step: <strong className="uppercase">{nextTier}</strong>
            </span>
          )}
        </div>

        <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-3">
          {plans.map(({ plan, entitlements: pEnt }) => {
            const isCurrent = curTier === plan.tier_code;
            const isNextAllowed = isValidProgressiveStep(curTier, plan.tier_code);
            const Icon = TIER_ICON[plan.tier_code] ?? Star;
            return (
              <div
                key={plan.tier_code}
                className={`rounded-2xl border p-3.5 flex flex-col justify-between space-y-3 ${
                  isCurrent
                    ? 'border-emerald-500/60 bg-emerald-500/5'
                    : isNextAllowed
                    ? 'border-[#1769E0]/60 bg-[#1769E0]/5'
                    : 'border-zinc-200 dark:border-zinc-800 opacity-75'
                }`}
              >
                <div className="space-y-1.5">
                  <div className="flex items-center justify-between">
                    <span className={`text-xs font-black uppercase flex items-center gap-1 ${TIER_COLOR[plan.tier_code]}`}>
                      <Icon size={13} /> {plan.display_name}
                    </span>
                    {isCurrent && <span className="text-[10px] font-black text-emerald-500">CURRENT</span>}
                  </div>
                  <p className="text-base font-black text-zinc-900 dark:text-white">
                    {plan.monthly_price_etb === 0 ? 'Free' : `ETB ${plan.monthly_price_etb.toLocaleString()} / mo`}
                  </p>
                  <p className="text-[11px] text-zinc-500 leading-snug">{plan.description}</p>
                  <div className="text-[10px] text-zinc-500 pt-1 space-y-0.5">
                    <p>Images/listing: <strong>{pEnt?.max_images ?? '—'}</strong> · Locations: <strong>{pEnt?.max_locations ?? '—'}</strong></p>
                    <p>Startup fee: <strong>{pEnt?.startup_fee_pct ?? '—'}%</strong></p>
                  </div>
                </div>

                {isNextAllowed ? (
                  <button
                    type="button"
                    onClick={() => handleInitiateNextUpgrade(plan.tier_code as 'gold' | 'premium' | 'ultra')}
                    disabled={upgrading}
                    className="w-full py-2 rounded-xl bg-[#1769E0] hover:bg-[#1055BD] text-white text-xs font-bold flex items-center justify-center gap-1 disabled:opacity-50"
                  >
                    {upgrading ? 'Processing...' : `Upgrade to ${plan.display_name}`} <ArrowRight size={12} />
                  </button>
                ) : !isCurrent && plan.tier_rank > (entitlements?.tier_rank ?? 0) ? (
                  <div className="text-[10px] font-semibold text-zinc-400 flex items-center gap-1">
                    <Lock size={11} /> Locked until previous tier completed
                  </div>
                ) : (
                  <div className="text-[10px] font-semibold text-emerald-500 flex items-center gap-1">
                    <CheckCircle2 size={11} /> Included
                  </div>
                )}
              </div>
            );
          })}
        </div>

        {/* Integrated KYC Gate for the next progressive tier */}
        {nextTier && (
          <TierUpgradeKYCGate
            targetTier={nextTier}
            track="seller"
            token={user.token}
            payerPhone={payerPhone}
            onPayerPhoneChange={setPayerPhone}
          />
        )}

        {/* Active/Historical Upgrade State Machine Log */}
        {upgrades.length > 0 && (
          <div className="space-y-2 pt-2 border-t border-zinc-200 dark:border-zinc-800">
            <p className="text-xs font-black uppercase tracking-wider text-zinc-500">Upgrade Transactions</p>
            <div className="space-y-1.5">
              {upgrades.slice(0, 5).map(u => (
                <div key={u.upgrade_uid} className="flex flex-wrap items-center justify-between gap-2 text-xs rounded-xl bg-zinc-50 dark:bg-zinc-800/50 px-3 py-2">
                  <div>
                    <span className="font-bold uppercase">{u.from_tier} → {u.to_tier}</span>{' '}
                    <span className="text-zinc-500">· ETB {u.amount.toLocaleString()} · {u.provider_code}</span>
                    {u.failure_reason && <p className="text-[10px] text-amber-500">{u.failure_reason}</p>}
                  </div>
                  <div className="flex items-center gap-2">
                    <span className={`px-2 py-0.5 rounded-full text-[10px] font-black uppercase ${
                      u.status === 'successful' ? 'bg-emerald-500/15 text-emerald-500' :
                      u.status === 'failed' || u.status === 'cancelled' || u.status === 'expired' ? 'bg-red-500/15 text-red-400' :
                      'bg-amber-500/15 text-amber-500'
                    }`}>
                      {u.status}
                    </span>
                    {['pending', 'awaiting_kyc', 'awaiting_payment', 'processing'].includes(u.status) && (
                      <button
                        type="button"
                        onClick={() => handleCancelUpgrade(u.upgrade_uid)}
                        className="text-red-400 hover:text-red-300 inline-flex items-center gap-1 text-[11px] font-bold"
                      >
                        <XCircle size={12} /> Cancel
                      </button>
                    )}
                  </div>
                </div>
              ))}
            </div>
          </div>
        )}

        {activePaymentOrder && ['CREATED', 'PENDING', 'PROCESSING'].includes(activePaymentOrder.status) && (
          <div className="space-y-3 rounded-xl border border-amber-500/30 bg-amber-500/5 p-3">
            <p className="text-xs text-zinc-600 dark:text-zinc-300">Payment order {activePaymentOrder.order_id} · {activePaymentOrder.status}</p>
            {!activePaymentOrder.is_demo && activePaymentOrder.provider !== 'demo_mock' && (
              <PaymentReferenceSubmission orderID={activePaymentOrder.order_id} provider={activePaymentOrder.provider} isDemo={activePaymentOrder.is_demo} token={user.token} />
            )}
          </div>
        )}

        {msg && <p className="text-xs font-semibold text-emerald-500">{msg}</p>}
        {err && (
          <div className="flex items-center gap-1.5 text-xs font-semibold text-red-500">
            <AlertCircle size={13} /> {err}
          </div>
        )}
      </div>
    </div>
  );
}
