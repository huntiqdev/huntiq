'use client';
import { useEffect, useState } from 'react';
import { useAuth } from '@/context/AuthContext';
import { api, MembershipPlan, MembershipUpgradeTransaction } from '@/lib/api';
import { TrendingUp, CheckCircle, XCircle, RefreshCw, ShieldCheck, Sliders, Ban, UserCheck } from 'lucide-react';
import { Spinner } from '@/components/ui/Spinner';

const STATUS_TABS = ['pending', 'approved', 'rejected'];
const UNIFIED_STATUSES = ['all', 'pending', 'awaiting_kyc', 'awaiting_payment', 'processing', 'successful', 'failed', 'cancelled', 'expired'];

export default function AdminUpgradesPage() {
  const { user } = useAuth();
  const [sellerStatus, setSellerStatus] = useState('pending');
  const [buyerStatus, setBuyerStatus] = useState('pending');
  const [unifiedStatus, setUnifiedStatus] = useState('all');
  const [kycStatus, setKycStatus] = useState('all');
  const [sellerReqs, setSellerReqs] = useState<any[]>([]);
  const [buyerReqs, setBuyerReqs] = useState<any[]>([]);
  const [unifiedUpgrades, setUnifiedUpgrades] = useState<MembershipUpgradeTransaction[]>([]);
  const [plans, setPlans] = useState<MembershipPlan[]>([]);
  const [entitlements, setEntitlements] = useState<any[]>([]);
  const [kycSessions, setKycSessions] = useState<any[]>([]);
  const [entForm, setEntForm] = useState({ tier_code: 'gold', feature_key: '', int_value: '', numeric_value: '', bool_value: '' });
  const [notice, setNotice] = useState('');
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  const load = async () => {
    if (!user?.token) return;
    setLoading(true);
    setError('');
    try {
      const [s, b, uRes, pRes, kRes] = await Promise.allSettled([
        api.adminListUpgradeRequests(sellerStatus, user.token),
        api.adminListBuyerUpgradeRequests(buyerStatus, user.token),
        api.adminListMembershipUpgrades(unifiedStatus, 1, user.token),
        api.adminListMembershipPlans(user.token),
        api.adminListIdentitySessions(kycStatus, 1, user.token),
      ]);
      if (s.status === 'fulfilled') setSellerReqs(s.value ?? []);
      if (b.status === 'fulfilled') {
        const res = b.value as any;
        setBuyerReqs(Array.isArray(res) ? res : (res?.requests ?? []));
      }
      if (uRes.status === 'fulfilled') setUnifiedUpgrades(uRes.value?.upgrades ?? []);
      if (pRes.status === 'fulfilled') {
        setPlans(pRes.value?.plans ?? []);
        setEntitlements(pRes.value?.entitlements ?? []);
      }
      if (kRes.status === 'fulfilled') setKycSessions(kRes.value?.sessions ?? []);
    } catch (err: any) { setError(err.message); }
    finally { setLoading(false); }
  };

  useEffect(() => { load(); }, [user, sellerStatus, buyerStatus, unifiedStatus, kycStatus]); // eslint-disable-line

  const approveSeller = async (id: number) => {
    if (!user?.token) return;
    await api.adminApproveUpgrade(id, user.token);
    load();
  };

  const rejectSeller = async (id: number) => {
    if (!user?.token) return;
    const reason = prompt('Rejection reason:');
    if (reason === null) return;
    await api.adminRejectUpgrade(id, reason, user.token);
    load();
  };

  const approveBuyer = async (id: number) => {
    if (!user?.token) return;
    await api.adminApproveBuyerUpgrade(id, user.token);
    load();
  };

  const rejectBuyer = async (id: number) => {
    if (!user?.token) return;
    const reason = prompt('Rejection reason:');
    if (reason === null) return;
    await api.adminRejectBuyerUpgrade(id, reason, user.token);
    load();
  };

  const updatePlanPrice = async (p: MembershipPlan) => {
    if (!user?.token) return;
    const nextPrice = prompt(`Monthly price ETB for ${p.tier_code.toUpperCase()}:`, String(p.monthly_price_etb));
    if (nextPrice === null) return;
    const val = Number(nextPrice);
    if (Number.isNaN(val) || val < 0) return;
    await api.adminUpdateMembershipPlan(p.tier_code, { monthly_price_etb: val }, user.token);
    setNotice(`Updated ${p.tier_code.toUpperCase()} monthly price to ETB ${val}.`);
    load();
  };

  const saveEntitlement = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!user?.token || !entForm.feature_key.trim()) return;
    await api.adminUpsertEntitlement({
      tier_code: entForm.tier_code,
      feature_key: entForm.feature_key.trim(),
      int_value: entForm.int_value !== '' ? Number(entForm.int_value) : null,
      numeric_value: entForm.numeric_value !== '' ? Number(entForm.numeric_value) : null,
      bool_value: entForm.bool_value === 'true' ? true : entForm.bool_value === 'false' ? false : null,
    }, user.token);
    setNotice(`Entitlement ${entForm.tier_code}.${entForm.feature_key} saved.`);
    setEntForm({ tier_code: entForm.tier_code, feature_key: '', int_value: '', numeric_value: '', bool_value: '' });
    load();
  };

  const toggleAccountStatus = async (userId: number, active: boolean) => {
    if (!user?.token) return;
    const reason = prompt(active ? 'Reason for restoring account:' : 'Reason for suspending account:');
    if (!reason) return;
    await api.adminSetAccountStatus(userId, active, reason, user.token);
    setNotice(`Account #${userId} ${active ? 'restored' : 'suspended'}.`);
    load();
  };

  const tierBadge = (tier: string) => ({
    normal:  'bg-zinc-800 text-zinc-300 border border-zinc-700',
    gold:    'bg-yellow-900/40 text-yellow-400 border border-yellow-500/20',
    premium: 'bg-purple-900/40 text-purple-400 border border-purple-500/20',
    ultra:   'bg-emerald-900/40 text-emerald-400 border border-emerald-500/20',
  }[tier] ?? 'bg-zinc-700 text-zinc-300');

  return (
    <div className="space-y-8">
      <div className="flex items-center justify-between">
        <div className="flex items-center gap-3">
          <div className="w-12 h-12 bg-yellow-600/10 border border-yellow-500/20 rounded-2xl flex items-center justify-center">
            <TrendingUp size={22} className="text-yellow-400" />
          </div>
          <div>
            <h1 className="text-xl font-black text-white">Membership, Plan & Identity Governance</h1>
            <p className="text-xs text-zinc-400">Progressive upgrades (NORMAL → GOLD → PREMIUM → ULTRA), DB entitlements, and NIDP audit</p>
          </div>
        </div>
        <button onClick={load} className="flex items-center gap-2 px-4 py-2 bg-zinc-800 hover:bg-zinc-700 text-zinc-300 rounded-xl text-sm font-bold transition-colors">
          <RefreshCw size={14} /> Refresh
        </button>
      </div>

      {notice && <p className="text-emerald-400 text-sm bg-emerald-900/20 border border-emerald-500/30 rounded-xl px-4 py-3">{notice}</p>}
      {error && <p className="text-red-400 text-sm bg-red-900/20 border border-red-500/30 rounded-xl px-4 py-3">{error}</p>}

      {/* DB Plans & Entitlements Governance */}
      <section className="space-y-4">
        <div className="flex items-center gap-2">
          <Sliders size={15} className="text-emerald-400" />
          <h2 className="font-black text-sm text-white uppercase tracking-wider">Membership Plans & Dynamic Entitlements</h2>
        </div>
        <div className="grid grid-cols-1 md:grid-cols-4 gap-3">
          {plans.map(p => (
            <div key={p.tier_code} className="bg-zinc-900 border border-zinc-800 rounded-2xl p-4 space-y-2">
              <div className="flex items-center justify-between">
                <span className={`px-2 py-0.5 rounded-full text-xs font-bold uppercase ${tierBadge(p.tier_code)}`}>{p.display_name}</span>
                <span className="text-[10px] text-zinc-500">Rank {p.tier_rank}</span>
              </div>
              <p className="text-lg font-black text-white">ETB {Number(p.monthly_price_etb).toLocaleString()} <span className="text-xs font-normal text-zinc-500">/ mo</span></p>
              <p className="text-[11px] text-zinc-400 line-clamp-2">{p.description}</p>
              <button onClick={() => updatePlanPrice(p)}
                className="w-full py-1.5 rounded-lg bg-zinc-800 hover:bg-zinc-700 text-xs font-bold text-zinc-200">
                Edit Monthly Price
              </button>
            </div>
          ))}
        </div>

        <form onSubmit={saveEntitlement} className="bg-zinc-900 border border-zinc-800 rounded-2xl p-4 grid grid-cols-1 sm:grid-cols-6 gap-2.5 items-end">
          <div>
            <label className="text-[10px] uppercase font-bold text-zinc-500 block mb-1">Tier</label>
            <select value={entForm.tier_code} onChange={e => setEntForm(f => ({ ...f, tier_code: e.target.value }))}
              className="w-full bg-zinc-800 border border-zinc-700 rounded-lg px-2.5 py-2 text-xs text-white">
              {['normal', 'gold', 'premium', 'ultra'].map(t => <option key={t} value={t}>{t.toUpperCase()}</option>)}
            </select>
          </div>
          <div className="sm:col-span-2">
            <label className="text-[10px] uppercase font-bold text-zinc-500 block mb-1">Feature Key</label>
            <input value={entForm.feature_key} onChange={e => setEntForm(f => ({ ...f, feature_key: e.target.value }))}
              placeholder="e.g. max_images or ultra_workspace_enabled"
              className="w-full bg-zinc-800 border border-zinc-700 rounded-lg px-2.5 py-2 text-xs text-white" />
          </div>
          <div>
            <label className="text-[10px] uppercase font-bold text-zinc-500 block mb-1">Int Value</label>
            <input value={entForm.int_value} onChange={e => setEntForm(f => ({ ...f, int_value: e.target.value }))}
              placeholder="optional" className="w-full bg-zinc-800 border border-zinc-700 rounded-lg px-2.5 py-2 text-xs text-white" />
          </div>
          <div>
            <label className="text-[10px] uppercase font-bold text-zinc-500 block mb-1">Bool Value</label>
            <select value={entForm.bool_value} onChange={e => setEntForm(f => ({ ...f, bool_value: e.target.value }))}
              className="w-full bg-zinc-800 border border-zinc-700 rounded-lg px-2.5 py-2 text-xs text-white">
              <option value="">(unchanged)</option>
              <option value="true">true</option>
              <option value="false">false</option>
            </select>
          </div>
          <button type="submit" className="py-2 px-3 rounded-lg bg-[#1769E0] hover:bg-[#1055BD] text-white text-xs font-bold">
            Upsert Rule ({entitlements.length})
          </button>
        </form>
      </section>

      {/* Progressive Upgrade Transactions State Machine */}
      <section>
        <div className="flex flex-wrap items-center justify-between gap-2 mb-3">
          <h2 className="font-black text-sm text-white uppercase tracking-wider">Progressive Membership Upgrade Transactions</h2>
          <div className="flex flex-wrap gap-1">
            {UNIFIED_STATUSES.map(s => (
              <button key={s} onClick={() => setUnifiedStatus(s)}
                className={`px-2.5 py-1 rounded-lg text-[11px] font-bold capitalize transition-all ${unifiedStatus === s ? 'bg-orange-600 text-white' : 'bg-zinc-800 text-zinc-400 hover:bg-zinc-700'}`}>
                {s.replace('_', ' ')}
              </button>
            ))}
          </div>
        </div>
        <div className="bg-zinc-900 border border-zinc-800 rounded-2xl overflow-x-auto">
          {loading ? <div className="p-6 flex justify-center"><Spinner /></div> : unifiedUpgrades.length === 0 ? (
            <div className="p-6 text-center text-zinc-500 text-sm">No progressive membership upgrade transactions for filter</div>
          ) : (
            <table className="w-full text-sm">
              <thead>
                <tr className="border-b border-zinc-800 text-zinc-500 text-xs uppercase font-bold">
                  <th className="px-4 py-3 text-left">Upgrade UID</th>
                  <th className="px-4 py-3 text-left">Account</th>
                  <th className="px-4 py-3 text-left">Transition</th>
                  <th className="px-4 py-3 text-left">Amount</th>
                  <th className="px-4 py-3 text-left">State</th>
                  <th className="px-4 py-3 text-left">Failure Reason</th>
                  <th className="px-4 py-3 text-right">Governance</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-zinc-800/50">
                {unifiedUpgrades.map(u => (
                  <tr key={u.upgrade_uid} className="hover:bg-zinc-800/30">
                    <td className="px-4 py-3 font-mono text-xs text-zinc-400">{u.upgrade_uid}</td>
                    <td className="px-4 py-3 text-xs text-white">#{u.user_id} {u.user_name || ''} · {u.user_phone || ''}</td>
                    <td className="px-4 py-3">
                      <span className={`px-2 py-0.5 rounded-full text-xs font-bold uppercase ${tierBadge(u.from_tier)}`}>{u.from_tier}</span>
                      <span className="mx-1.5 text-zinc-500">→</span>
                      <span className={`px-2 py-0.5 rounded-full text-xs font-bold uppercase ${tierBadge(u.to_tier)}`}>{u.to_tier}</span>
                    </td>
                    <td className="px-4 py-3 font-mono text-xs text-emerald-400">ETB {Number(u.amount).toLocaleString()}</td>
                    <td className="px-4 py-3">
                      <span className="px-2 py-0.5 rounded-full text-[11px] font-bold uppercase bg-zinc-800 text-zinc-300">{u.status}</span>
                    </td>
                    <td className="px-4 py-3 text-xs text-amber-400 max-w-[200px] truncate">{u.failure_reason || '—'}</td>
                    <td className="px-4 py-3 text-right space-x-2">
                      <button onClick={() => toggleAccountStatus(u.user_id, false)} className="text-red-400 hover:underline text-xs inline-flex items-center gap-1"><Ban size={11} /> Suspend</button>
                      <button onClick={() => toggleAccountStatus(u.user_id, true)} className="text-emerald-400 hover:underline text-xs inline-flex items-center gap-1"><UserCheck size={11} /> Restore</button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          )}
        </div>
      </section>

      {/* NIDP Identity Verification Sessions */}
      <section>
        <div className="flex flex-wrap items-center justify-between gap-2 mb-3">
          <h2 className="font-black text-sm text-white uppercase tracking-wider flex items-center gap-2">
            <ShieldCheck size={14} className="text-cyan-400" /> National ID (NIDP) Sessions
          </h2>
          <div className="flex flex-wrap gap-1">
            {['all', 'unavailable', 'awaiting_provider_otp', 'reconciliation_required', 'verified', 'failed'].map(s => (
              <button key={s} onClick={() => setKycStatus(s)}
                className={`px-2.5 py-1 rounded-lg text-[11px] font-bold capitalize transition-all ${kycStatus === s ? 'bg-cyan-600 text-white' : 'bg-zinc-800 text-zinc-400 hover:bg-zinc-700'}`}>
                {s.replace(/_/g, ' ')}
              </button>
            ))}
          </div>
        </div>
        <div className="bg-zinc-900 border border-zinc-800 rounded-2xl overflow-x-auto">
          {kycSessions.length === 0 ? (
            <div className="p-6 text-center text-zinc-500 text-sm">No NIDP verification sessions recorded yet</div>
          ) : (
            <table className="w-full text-sm">
              <thead>
                <tr className="border-b border-zinc-800 text-zinc-500 text-xs uppercase font-bold">
                  <th className="px-4 py-3 text-left">Session UID</th>
                  <th className="px-4 py-3 text-left">User</th>
                  <th className="px-4 py-3 text-left">Provider Status</th>
                  <th className="px-4 py-3 text-left">Legal Name (Provider)</th>
                  <th className="px-4 py-3 text-left">Created</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-zinc-800/50">
                {kycSessions.map((s: any, idx: number) => (
                  <tr key={s.session_uid || idx} className="hover:bg-zinc-800/30">
                    <td className="px-4 py-3 font-mono text-xs text-zinc-400">{s.session_uid}</td>
                    <td className="px-4 py-3 text-xs text-white">#{s.user_id} {s.user_phone || ''}</td>
                    <td className="px-4 py-3 text-xs font-bold uppercase text-cyan-400">{s.status}</td>
                    <td className="px-4 py-3 text-xs text-zinc-300">{s.retrieved_legal_name || '—'}</td>
                    <td className="px-4 py-3 text-xs text-zinc-500">{s.created_at ? new Date(s.created_at).toLocaleString() : '—'}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          )}
        </div>
      </section>

      {/* Legacy Seller upgrades */}
      <section>
        <div className="flex items-center justify-between mb-3">
          <h2 className="font-black text-sm text-white uppercase tracking-wider">Seller Upgrades</h2>
          <div className="flex gap-1">
            {STATUS_TABS.map(s => (
              <button key={s} onClick={() => setSellerStatus(s)}
                className={`px-3 py-1 rounded-lg text-xs font-bold capitalize transition-all ${sellerStatus === s ? 'bg-orange-600 text-white' : 'bg-zinc-800 text-zinc-400 hover:bg-zinc-700'}`}>
                {s}
              </button>
            ))}
          </div>
        </div>
        <RequestTable
          loading={loading} data={sellerReqs} mode="seller"
          onApprove={approveSeller} onReject={rejectSeller} tierBadge={tierBadge}
        />
      </section>

      {/* Buyer upgrades */}
      <section>
        <div className="flex items-center justify-between mb-3">
          <h2 className="font-black text-sm text-white uppercase tracking-wider">Buyer Upgrades</h2>
          <div className="flex gap-1">
            {STATUS_TABS.map(s => (
              <button key={s} onClick={() => setBuyerStatus(s)}
                className={`px-3 py-1 rounded-lg text-xs font-bold capitalize transition-all ${buyerStatus === s ? 'bg-orange-600 text-white' : 'bg-zinc-800 text-zinc-400 hover:bg-zinc-700'}`}>
                {s}
              </button>
            ))}
          </div>
        </div>
        <RequestTable
          loading={loading} data={buyerReqs} mode="buyer"
          onApprove={approveBuyer} onReject={rejectBuyer} tierBadge={tierBadge}
        />
      </section>
    </div>
  );
}

function RequestTable({ loading, data, mode, onApprove, onReject, tierBadge }: {
  loading: boolean; data: any[]; mode: 'seller' | 'buyer';
  onApprove: (id: number) => void; onReject: (id: number) => void;
  tierBadge: (tier: string) => string;
}) {
  if (loading) return <div className="p-6 flex justify-center"><Spinner /></div>;
  if (data.length === 0) return (
    <div className="bg-zinc-900 border border-zinc-800 rounded-2xl p-6 text-center text-zinc-500 text-sm">
      No {mode} upgrade requests
    </div>
  );

  return (
    <div className="bg-zinc-900 border border-zinc-800 rounded-2xl overflow-hidden">
      <table className="w-full text-sm">
        <thead>
          <tr className="border-b border-zinc-800 text-zinc-500 text-xs uppercase font-bold">
            <th className="px-5 py-3 text-left">{mode === 'seller' ? 'Seller' : 'Buyer'}</th>
            <th className="px-5 py-3 text-left">Target Tier</th>
            <th className="px-5 py-3 text-left">Amount</th>
            <th className="px-5 py-3 text-left">Method</th>
            <th className="px-5 py-3 text-left">Reference</th>
            <th className="px-5 py-3 text-left">Date</th>
            <th className="px-5 py-3 text-left">Status</th>
            <th className="px-5 py-3 text-right">Actions</th>
          </tr>
        </thead>
        <tbody className="divide-y divide-zinc-800/50">
          {data.map((r: any, i: number) => (
            <tr key={i} className="hover:bg-zinc-800/30">
              <td className="px-5 py-3 font-mono text-xs text-zinc-400">
                #{r.user_id ?? r.seller_id ?? r.buyer_id}
                {r.user_name && <span className="text-white ml-1">{r.user_name}</span>}
              </td>
              <td className="px-5 py-3">
                <span className={`px-2 py-0.5 rounded-full text-xs font-bold capitalize ${tierBadge(r.requested_tier)}`}>
                  {r.requested_tier}
                </span>
              </td>
              <td className="px-5 py-3 font-mono font-bold text-emerald-400">
                ETB {Number(r.amount).toLocaleString()}
              </td>
              <td className="px-5 py-3 text-zinc-400 capitalize text-xs">{r.payment_method}</td>
              <td className="px-5 py-3 font-mono text-xs text-zinc-400 max-w-[120px] truncate">{r.reference || '—'}</td>
              <td className="px-5 py-3 text-xs text-zinc-500">
                {r.created_at ? new Date(r.created_at).toLocaleDateString() : '—'}
              </td>
              <td className="px-5 py-3">
                <span className={`px-2 py-0.5 rounded-full text-xs font-bold capitalize ${
                  r.status === 'approved' ? 'bg-emerald-900/40 text-emerald-400' :
                  r.status === 'rejected' ? 'bg-red-900/40 text-red-400' :
                  'bg-amber-900/40 text-amber-400'
                }`}>{r.status}</span>
              </td>
              <td className="px-5 py-3 text-right">
                {r.status === 'pending' && (
                  <div className="flex items-center justify-end gap-2">
                    <button onClick={() => onApprove(r.id)}
                      className="px-3 py-1 bg-emerald-600/20 text-emerald-400 border border-emerald-500/20 rounded-lg text-xs font-bold hover:bg-emerald-600/30 flex items-center gap-1">
                      <CheckCircle size={11} /> Approve
                    </button>
                    <button onClick={() => onReject(r.id)}
                      className="px-3 py-1 bg-red-600/20 text-red-400 border border-red-500/20 rounded-lg text-xs font-bold hover:bg-red-600/30 flex items-center gap-1">
                      <XCircle size={11} /> Reject
                    </button>
                  </div>
                )}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
