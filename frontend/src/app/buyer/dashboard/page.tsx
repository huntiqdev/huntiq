'use client';
import { useEffect, useState } from 'react';
import { useAuth } from '@/context/AuthContext';
import { api } from '@/lib/api';
import { Spinner } from '@/components/ui/Spinner';
import Link from 'next/link';
import {
  ShoppingCart, Crown, Star, Gem, ArrowUpRight, Package,
  CheckCircle, Clock, Sparkles, Lock, Images, PhoneCall,
  ShoppingBag, Zap,
} from 'lucide-react';
import { MasterAccountPanels } from '@/components/shared/MasterAccountPanels';
import { nextProgressiveTier } from '@/lib/constants/tiers';
import { useLocale } from '@/hooks/useLocale';
import { fmtTpl } from '@/lib/i18n';

const TIER_COLOR: Record<string, string> = {
  normal: 'text-zinc-400',
  gold: 'text-yellow-500',
  premium: 'text-purple-500',
  ultra: 'text-emerald-500',
};

const TIER_GRADIENT: Record<string, string> = {
  normal: 'from-zinc-500 to-zinc-600',
  gold: 'from-yellow-400 via-amber-400 to-orange-400',
  premium: 'from-purple-500 via-violet-500 to-indigo-500',
  ultra: 'from-emerald-500 via-teal-500 to-cyan-500',
};

export default function BuyerDashboardPage() {
  const { user, buyerTier: rawBuyerTier, membershipTier } = useAuth();
  const buyerTier = membershipTier || rawBuyerTier || 'normal';
  const nextTier = nextProgressiveTier(buyerTier);
  const { t } = useLocale();
  const d = (t as any).dashboard ?? {};
  const u = (t as any).ui ?? {};
  const tierDict = (t as any).tier ?? {};

  const TIER_PERKS: Record<string, { icon: any; text: string; color: string }[]> = {
    normal: [
      { icon: Star, text: u.buyer_perk_1 ?? 'Browse all products & rentals', color: 'text-yellow-400' },
      { icon: Images, text: u.buyer_perk_2 ?? 'View standard product images', color: 'text-yellow-400' },
      { icon: ShoppingCart, text: u.buyer_perk_3 ?? 'Place direct orders & rental requests', color: 'text-yellow-400' },
      { icon: Crown, text: u.buyer_perk_4 ?? 'Upgrade to Gold to unlock progressive higher tiers', color: 'text-purple-400' },
    ],
    gold: [
      { icon: CheckCircle, text: u.gold_buyer_perk_1 ?? 'All Normal benefits included', color: 'text-yellow-400' },
      { icon: Images, text: u.gold_buyer_perk_2 ?? 'Unlock Gold seller & rental photos', color: 'text-yellow-400' },
      { icon: Star, text: u.gold_buyer_perk_3 ?? 'Verified Gold Buyer badge', color: 'text-yellow-400' },
    ],
    premium: [
      { icon: CheckCircle, text: u.premium_buyer_perk_1 ?? 'All Gold benefits included', color: 'text-purple-400' },
      { icon: Sparkles, text: u.premium_buyer_perk_2 ?? 'Unlock ALL Premium & Gold photos', color: 'text-purple-400' },
      { icon: Zap, text: u.premium_buyer_perk_3 ?? 'VIP priority support & alerts', color: 'text-purple-400' },
    ],
    ultra: [
      { icon: Gem, text: 'All Premium benefits + Enterprise Workspaces unlocked', color: 'text-emerald-400' },
      { icon: Sparkles, text: 'Custom Domains, Staff RBAC, API Keys & Automations', color: 'text-emerald-400' },
    ],
  };
  const [profile, setProfile] = useState<any>(null);
  const [orders, setOrders] = useState<any[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    if (!user) return;
    Promise.all([
      api.getBuyerProfile(user.token),
      api.getBuyerOrders(user.token),
    ]).then(([p, o]) => {
      setProfile(p);
      setOrders(o ?? []);
    }).catch(() => { }).finally(() => setLoading(false));
  }, [user]);

  if (loading) return <div className="flex items-center justify-center h-64"><Spinner /></div>;

  const pending = orders.filter(o => o.status === 'pending').length;
  const accepted = orders.filter(o => o.status === 'accepted').length;
  const completed = orders.filter(o => o.status === 'completed').length;
  const perks = TIER_PERKS[buyerTier] ?? TIER_PERKS.normal;
  const localizedTier = tierDict[buyerTier] ?? buyerTier;

  return (
    <div className="space-y-5 max-w-2xl">
      {/* Header */}
      <div>
        <h1 className="text-xl font-black text-zinc-900 dark:text-white">
          {profile?.name
            ? fmtTpl(u.welcome_user_tpl ?? 'Welcome, {name}', { name: profile.name })
            : (u.welcome ?? 'Welcome')}
        </h1>
        <div className="flex items-center gap-1.5 mt-0.5">
          {buyerTier === 'gold' && <Star size={11} className="text-yellow-500" />}
          {buyerTier === 'premium' && <Crown size={11} className="text-purple-500" />}
          {buyerTier === 'ultra' && <Gem size={11} className="text-emerald-500" />}
          <p className={`text-xs font-bold ${TIER_COLOR[buyerTier]}`}>
            {localizedTier} · {u.customer_buyer_renter ?? 'customer (Buyer & Renter)'}
          </p>
        </div>
      </div>

      {/* KPIs */}
      <div className="grid grid-cols-3 gap-2 sm:gap-3">
        {[
          { key: 'pending', label: u.pending_requests ?? 'Pending Requests', value: pending, color: 'text-blue-500', bg: 'bg-blue-100 dark:bg-blue-900/30' },
          { key: 'accepted', label: u.accepted_orders ?? 'Accepted Orders', value: accepted, color: 'text-green-500', bg: 'bg-green-100 dark:bg-green-900/30' },
          { key: 'completed', label: u.completed_deals ?? 'Completed Deals', value: completed, color: 'text-emerald-500', bg: 'bg-emerald-100 dark:bg-emerald-900/30' },
        ].map(({ key, label, value, color, bg }) => (
          <div key={key} className="hq-surface rounded-2xl p-2.5 sm:p-4 transition-all">
            <div className={`w-7 h-7 sm:w-8 sm:h-8 rounded-xl ${bg} flex items-center justify-center mb-1.5 sm:mb-2`}>
              {key === 'pending' && <Clock size={13} className={color} />}
              {key === 'accepted' && <CheckCircle size={13} className={color} />}
              {key === 'completed' && <Sparkles size={13} className={color} />}
            </div>
            <p className={`text-lg sm:text-2xl font-black ${color}`}>{value}</p>
            <p className="text-[10px] sm:text-xs text-zinc-500 dark:text-zinc-400 mt-0.5 leading-tight">{label}</p>
          </div>
        ))}
      </div>

      {/* Tier card */}
      <div className="bg-[#0d1117] border border-white/8 rounded-2xl overflow-hidden">
        <div className={`h-1 bg-gradient-to-r ${TIER_GRADIENT[buyerTier]}`} />
        <div className="p-4 space-y-3">
          <div className="flex items-center justify-between">
            <div className="flex items-center gap-2.5">
              <div className={`w-9 h-9 rounded-xl bg-gradient-to-br ${TIER_GRADIENT[buyerTier] ?? TIER_GRADIENT.normal} flex items-center justify-center shadow-lg`}>
                {buyerTier === 'ultra' ? <Gem size={16} className="text-white" /> : buyerTier === 'premium' ? <Crown size={16} className="text-white" /> : <Star size={16} className="text-white" />}
              </div>
              <div>
                <p className="text-[10px] font-black uppercase tracking-widest text-white/30">{d.customer_access_tier ?? 'Customer Access Tier'}</p>
                <p className="text-sm font-black text-white">
                  {fmtTpl(u.tier_member_tpl ?? '{tier} Member', { tier: localizedTier })}
                </p>
              </div>
            </div>
            {nextTier && (
              <Link href="/buyer/upgrade"
                className="flex items-center gap-1.5 bg-[#1769E0] hover:bg-[#1055BD] text-white px-3 py-1.5 rounded-xl text-xs font-bold transition-all tap-bounce active:scale-95 shadow-md shadow-[#1769E0]/20 capitalize">
                Upgrade to {nextTier} <ArrowUpRight size={11} />
              </Link>
            )}
          </div>

          <div className="grid grid-cols-1 gap-1.5">
            {perks.map((p, i) => (
              <div key={i} className="flex items-center gap-2 bg-white/[0.03] border border-white/5 rounded-xl px-3 py-2">
                {buyerTier === 'ultra' || buyerTier === 'premium' || (buyerTier === 'gold' && p.color === 'text-yellow-400')
                  ? <CheckCircle size={11} className={p.color} />
                  : <Lock size={9} className="text-white/20 shrink-0" />
                }
                <p.icon size={11} className={`${p.color} shrink-0`} />
                <span className="text-[10px] text-white/50">{p.text}</span>
              </div>
            ))}
          </div>
        </div>
      </div>

      {/* Unified Master Account & Progressive Membership Suite */}
      <MasterAccountPanels />

      {/* Quick links: Buy vs Rent */}
      <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
        <Link href="/buyer/orders"
          className="flex items-center gap-3 bg-white dark:bg-zinc-900 border border-zinc-200 dark:border-zinc-800 rounded-2xl p-4 hover:shadow-md transition-all tap-bounce active:scale-95">
          <div className="w-9 h-9 rounded-xl bg-blue-100 dark:bg-blue-900/30 flex items-center justify-center text-blue-600 shrink-0">
            <ShoppingCart size={16} />
          </div>
          <div className="flex-1 min-w-0">
            <p className="font-bold text-zinc-900 dark:text-white text-sm">{d.my_purchases_orders ?? 'My Purchases & Orders'}</p>
            <p className="text-xs text-zinc-400">{orders.length} total request{orders.length !== 1 ? 's' : ''}</p>
          </div>
          <ArrowUpRight size={14} className="text-zinc-300 shrink-0" />
        </Link>
        <Link href="/products?type=rent"
          className="flex items-center gap-3 bg-white dark:bg-zinc-900 border border-zinc-200 dark:border-zinc-800 rounded-2xl p-4 hover:shadow-md transition-all tap-bounce active:scale-95">
          <div className="w-9 h-9 rounded-xl bg-teal-100 dark:bg-teal-900/30 flex items-center justify-center text-teal-600 shrink-0">
            <Package size={16} />
          </div>
          <div className="flex-1 min-w-0">
            <p className="font-bold text-zinc-900 dark:text-white text-sm">{d.browse_rentals ?? 'Browse Rental Properties'}</p>
            <p className="text-xs text-zinc-400">{d.leases_landlords ?? 'Leases & Landlord listings'}</p>
          </div>
          <ArrowUpRight size={14} className="text-zinc-300 shrink-0" />
        </Link>
      </div>

      {/* Recent orders — with product title and empty state */}
      <div className="bg-white dark:bg-zinc-900 border border-zinc-200 dark:border-zinc-800 rounded-2xl overflow-hidden">
        <div className="flex items-center justify-between px-5 py-4 border-b border-zinc-100 dark:border-zinc-800">
          <h2 className="font-bold text-zinc-900 dark:text-white text-sm">{d.recent_requests ?? 'Recent Requests'}</h2>
          {orders.length > 0 && (
            <Link href="/buyer/orders" className="text-xs text-[#1769E0] font-bold hover:underline">{u.view_all ?? 'View all →'}</Link>
          )}
        </div>

        {orders.length === 0 ? (
          <div className="flex flex-col items-center justify-center py-12 gap-3 text-zinc-400">
            <ShoppingBag size={28} className="opacity-30" />
            <p className="text-sm font-semibold">{d.no_requests_yet ?? 'No order requests yet'}</p>
            <Link href="/products"
              className="text-xs text-[#1769E0] font-bold hover:underline flex items-center gap-1">
              {u.browse_products ?? 'Browse products'} <ArrowUpRight size={11} />
            </Link>
          </div>
        ) : (
          <div className="divide-y divide-zinc-100 dark:divide-zinc-800">
            {orders.slice(0, 5).map((o: any) => (
              <div key={o.id} className="flex items-center gap-3 px-5 py-3">
                <div className="flex-1 min-w-0">
                  <p className="text-sm font-semibold text-zinc-800 dark:text-zinc-200 truncate">
                    {o.product_title || `Product #${o.product_id}`}
                  </p>
                  <p className="text-xs text-zinc-400">
                    {o.product_price ? `ETB ${Number(o.product_price).toLocaleString()} · ` : ''}
                    {new Date(o.created_at).toLocaleDateString()}
                  </p>
                </div>
                <span className={`text-[10px] font-black px-2 py-0.5 rounded-full uppercase shrink-0 ${o.status === 'pending' ? 'bg-blue-100 dark:bg-blue-900/30 text-blue-600' :
                  o.status === 'accepted' ? 'bg-green-100 dark:bg-green-900/30 text-green-600' :
                    o.status === 'completed' ? 'bg-emerald-100 dark:bg-emerald-900/30 text-emerald-600' :
                      o.status === 'rejected' ? 'bg-red-100 dark:bg-red-900/30 text-red-500' :
                        'bg-zinc-100 dark:bg-zinc-800 text-zinc-500'
                  }`}>{o.status}</span>
              </div>
            ))}
          </div>
        )}
      </div>
    </div>
  );
}
