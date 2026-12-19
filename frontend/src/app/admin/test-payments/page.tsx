'use client';

import { useCallback, useEffect, useState } from 'react';
import { AlertTriangle, CheckCircle2, Clock3, RefreshCw, Search, XCircle } from 'lucide-react';
import { useAuth } from '@/context/AuthContext';
import { api } from '@/lib/api';
import type { DevelopmentPaymentOrder } from '@/lib/api/admin';

const statuses = ['', 'PENDING', 'SUCCESSFUL', 'FAILED', 'EXPIRED'];

export default function AdminTestPaymentsPage() {
  const { user, hasAdminPermission } = useAuth();
  const canApprove = hasAdminPermission('development.payment.approve');
  const [payments, setPayments] = useState<DevelopmentPaymentOrder[]>([]);
  const [search, setSearch] = useState('');
  const [status, setStatus] = useState('PENDING');
  const [reason, setReason] = useState('');
  const [displayReference, setDisplayReference] = useState('');
  const [busyOrder, setBusyOrder] = useState('');
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');
  const [message, setMessage] = useState('');

  const loadPayments = useCallback(async () => {
    if (!user?.token || !canApprove) return;
    setLoading(true);
    setError('');
    try {
      const result = await api.adminListDevelopmentPayments({ search, status }, user.token);
      setPayments(result?.payments ?? []);
    } catch (err: any) {
      setPayments([]);
      setError(err?.message || 'The development payment simulator is unavailable in this environment.');
    } finally {
      setLoading(false);
    }
  }, [user?.token, canApprove, search, status]);

  useEffect(() => { void loadPayments(); }, [loadPayments]);

  const decide = async (order: DevelopmentPaymentOrder, action: 'approve' | 'reject' | 'expire') => {
    if (!user?.token || reason.trim().length === 0) return;
    setBusyOrder(order.order_id);
    setError('');
    setMessage('');
    try {
      await api.adminDecideDevelopmentPayment(order.order_id, {
        action,
        reason: reason.trim(),
        display_reference: displayReference.trim() || undefined,
      }, user.token);
      setMessage(`TEST ONLY decision recorded for ${order.order_id}.`);
      setReason('');
      setDisplayReference('');
      await loadPayments();
    } catch (err: any) {
      setError(err?.message || 'The simulator decision failed.');
    } finally {
      setBusyOrder('');
    }
  };

  if (!canApprove) {
    return <div className="mx-auto max-w-3xl p-6 text-sm text-red-300">You do not have the development payment permission.</div>;
  }

  return (
    <div className="mx-auto w-full max-w-7xl space-y-6 p-4 sm:p-6">
      <header className="flex flex-wrap items-start justify-between gap-4">
        <div>
          <h1 className="text-2xl font-black text-white">Development Test Payments</h1>
          <p className="mt-1 text-sm text-slate-400">Review simulated membership requests for configured test accounts.</p>
        </div>
        <span className="rounded-full border border-amber-500/40 bg-amber-500/10 px-3 py-1.5 text-xs font-bold tracking-wide text-amber-200">TEST ONLY · NO MONEY MOVES</span>
      </header>

      <section className="flex gap-3 rounded-2xl border border-amber-500/30 bg-amber-950/20 p-4 text-sm text-amber-100">
        <AlertTriangle className="mt-0.5 shrink-0" size={18} />
        <p>Simulator actions apply only to allowlisted accounts in an isolated development or test database. Each decision is audited with its membership activation in one transaction. This permission does not grant real finance approval.</p>
      </section>

      {error && <p role="alert" className="rounded-xl border border-red-500/30 bg-red-500/10 p-3 text-sm text-red-200">{error}</p>}
      {message && <p role="status" className="rounded-xl border border-emerald-500/30 bg-emerald-500/10 p-3 text-sm text-emerald-200">{message}</p>}

      <section className="grid gap-3 rounded-2xl border border-slate-800 bg-slate-950/60 p-4 md:grid-cols-[1fr_190px_auto]">
        <label className="flex items-center gap-2 rounded-xl border border-slate-700 bg-slate-900 px-3 text-slate-400">
          <Search size={16} />
          <input value={search} onChange={(event) => setSearch(event.target.value)} placeholder="Search test account or payment reference" className="w-full bg-transparent py-2.5 text-sm text-white outline-none" />
        </label>
        <select value={status} onChange={(event) => setStatus(event.target.value)} className="rounded-xl border border-slate-700 bg-slate-900 px-3 py-2.5 text-sm text-white">
          {statuses.map((value) => <option key={value || 'all'} value={value}>{value || 'All history'}</option>)}
        </select>
        <button type="button" onClick={() => void loadPayments()} disabled={loading} className="inline-flex items-center justify-center gap-2 rounded-xl border border-slate-700 px-4 py-2.5 text-sm font-semibold text-slate-200 disabled:opacity-50">
          <RefreshCw size={15} className={loading ? 'animate-spin' : ''} /> Refresh
        </button>
      </section>

      <section className="grid gap-4 lg:grid-cols-2">
        <label className="space-y-2 text-sm text-slate-300">
          <span>Decision reason <span className="text-red-300">required</span></span>
          <input value={reason} onChange={(event) => setReason(event.target.value)} maxLength={1000} placeholder="Record the reason for the simulator decision" className="w-full rounded-xl border border-slate-700 bg-slate-900 px-3 py-2.5 text-white" />
        </label>
        <label className="space-y-2 text-sm text-slate-300">
          <span>Optional demonstration reference</span>
          <input value={displayReference} onChange={(event) => setDisplayReference(event.target.value)} maxLength={128} placeholder="Shown separately from provider references" className="w-full rounded-xl border border-slate-700 bg-slate-900 px-3 py-2.5 text-white" />
        </label>
      </section>

      {payments.length === 0 && !loading ? (
        <div className="rounded-2xl border border-slate-800 bg-slate-950/60 p-8 text-center text-sm text-slate-400">No matching test payment requests.</div>
      ) : (
        <section className="space-y-3">
          {payments.map((payment) => {
            const pending = payment.status === 'PENDING' || payment.status === 'CREATED';
            const busy = busyOrder === payment.order_id;
            return (
              <article key={payment.order_id} className="rounded-2xl border border-slate-800 bg-slate-950/60 p-4 sm:p-5">
                <div className="flex flex-wrap items-start justify-between gap-4">
                  <div>
                    <div className="flex flex-wrap items-center gap-2">
                      <h2 className="font-mono text-sm font-bold text-white">{payment.order_id}</h2>
                      <span className="rounded-full border border-amber-500/30 bg-amber-500/10 px-2 py-0.5 text-[10px] font-black uppercase text-amber-200">Test payment</span>
                      <span className="rounded-full bg-slate-800 px-2 py-0.5 text-[10px] font-bold uppercase text-slate-300">{payment.status}</span>
                    </div>
                    <p className="mt-2 text-sm text-slate-200">{payment.user_name || `Test account #${payment.user_id}`} · {payment.user_phone}</p>
                    <p className="mt-1 text-xs text-slate-400">{payment.title} · {payment.target_tier?.toUpperCase()} · {payment.amount.toFixed(2)} {payment.currency}</p>
                    <p className="mt-1 text-xs text-slate-500">Created {new Date(payment.created_at).toLocaleString()}</p>
                    <p className="mt-2 text-xs text-slate-500">Internal reference: {payment.order_id} · Provider reference: none</p>
                    {payment.simulator_tx_id && <p className="mt-1 text-xs text-slate-300">Simulator transaction: <span className="font-mono">{payment.simulator_tx_id}</span></p>}
                    {payment.simulator_display_reference && <p className="mt-1 text-xs text-slate-300">Demo display reference: <span className="font-mono">{payment.simulator_display_reference}</span></p>}
                    {payment.failure_reason && <p className="mt-2 text-xs text-red-300">{payment.failure_reason}</p>}
                  </div>
                  <div className="flex flex-wrap gap-2">
                    <button type="button" disabled={!pending || busy || !reason.trim()} onClick={() => void decide(payment, 'approve')} className="inline-flex items-center gap-1.5 rounded-xl bg-emerald-700 px-3 py-2 text-xs font-bold text-white disabled:opacity-40"><CheckCircle2 size={14} /> Approve test</button>
                    <button type="button" disabled={!pending || busy || !reason.trim()} onClick={() => void decide(payment, 'reject')} className="inline-flex items-center gap-1.5 rounded-xl border border-red-500/30 px-3 py-2 text-xs font-bold text-red-200 disabled:opacity-40"><XCircle size={14} /> Reject</button>
                    <button type="button" disabled={!pending || busy || !reason.trim()} onClick={() => void decide(payment, 'expire')} className="inline-flex items-center gap-1.5 rounded-xl border border-slate-700 px-3 py-2 text-xs font-bold text-slate-300 disabled:opacity-40"><Clock3 size={14} /> Expire</button>
                  </div>
                </div>
              </article>
            );
          })}
        </section>
      )}
    </div>
  );
}
