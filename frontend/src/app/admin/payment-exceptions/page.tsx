'use client';

import { useCallback, useEffect, useState } from 'react';
import { AlertTriangle, CheckCircle2, ClipboardCheck, RefreshCw, ShieldAlert, XCircle } from 'lucide-react';
import { useAuth } from '@/context/AuthContext';
import { api } from '@/lib/api';
import type { PaymentVerificationCase } from '@/lib/api/admin';

const statusOptions = ['', 'awaiting_investigation', 'evidence_recorded', 'verified', 'rejected'];

export default function PaymentExceptionsPage() {
  const { user, hasAdminPermission } = useAuth();
  const userToken = user?.token;
  const canInvestigate = hasAdminPermission('finance.payment.investigate');
  const canVerify = hasAdminPermission('finance.payment.verify');
  const [cases, setCases] = useState<PaymentVerificationCase[]>([]);
  const [status, setStatus] = useState('awaiting_investigation');
  const [selected, setSelected] = useState<PaymentVerificationCase | null>(null);
  const [source, setSource] = useState<'provider_query' | 'settlement_record'>('provider_query');
  const [evidenceReference, setEvidenceReference] = useState('');
  const [verifiedAmount, setVerifiedAmount] = useState('');
  const [verifiedCurrency, setVerifiedCurrency] = useState('ETB');
  const [providerTransactionID, setProviderTransactionID] = useState('');
  const [investigationNotes, setInvestigationNotes] = useState('');
  const [decisionReason, setDecisionReason] = useState('');
  const [loading, setLoading] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const [message, setMessage] = useState('');

  const loadCases = useCallback(async () => {
    if (!userToken || (!canInvestigate && !canVerify)) return;
    setLoading(true);
    setError('');
    try {
      const result = await api.adminListPaymentVerificationCases(status, userToken);
      const nextCases = result?.cases ?? [];
      setCases(nextCases);
      setSelected(current => current ? nextCases.find(item => item.id === current.id) ?? null : null);
    } catch (err: any) {
      setCases([]);
      setError(err?.message || 'Could not load payment verification cases.');
    } finally {
      setLoading(false);
    }
  }, [canInvestigate, canVerify, status, userToken]);

  // The callback performs asynchronous I/O; its state updates are expected.
  // eslint-disable-next-line react-hooks/set-state-in-effect
  useEffect(() => { void loadCases(); }, [loadCases]);

  const recordEvidence = async () => {
    if (!selected || !user?.token) return;
    if (!evidenceReference.trim() || !providerTransactionID.trim() || !investigationNotes.trim() || Number(verifiedAmount) <= 0) {
      setError('Enter the evidence reference, actual provider transaction ID, amount, and investigation notes.');
      return;
    }
    setBusy(true);
    setError('');
    setMessage('');
    try {
      await api.adminRecordPaymentVerificationEvidence(selected.id, {
        source,
        evidence_reference: evidenceReference.trim(),
        verified_amount: Number(verifiedAmount),
        verified_currency: verifiedCurrency.trim().toUpperCase(),
        provider_transaction_id: providerTransactionID.trim(),
        notes: investigationNotes.trim(),
      }, user.token);
      setMessage('Evidence recorded. A different finance administrator must review the case.');
      await loadCases();
    } catch (err: any) {
      setError(err?.message || 'Could not record finance evidence.');
    } finally {
      setBusy(false);
    }
  };

  const decideCase = async (decision: 'verify' | 'reject') => {
    if (!selected || !user?.token) return;
    if (decisionReason.trim().length < 5) {
      setError('Enter a decision reason of at least 5 characters.');
      return;
    }
    setBusy(true);
    setError('');
    setMessage('');
    try {
      await api.adminDecidePaymentVerificationCase(selected.id, { decision, reason: decisionReason.trim() }, user.token);
      setMessage(decision === 'verify' ? 'Evidence independently reviewed; payment verified and membership activated.' : 'Case rejected; payment remains unverified.');
      setDecisionReason('');
      await loadCases();
    } catch (err: any) {
      setError(err?.message || 'Could not decide the payment case.');
    } finally {
      setBusy(false);
    }
  };

  if (!canInvestigate && !canVerify) {
    return <div className="rounded-2xl border border-red-900/60 bg-red-950/20 p-6 text-red-200">You do not have permission to view payment exception cases.</div>;
  }

  return (
    <main className="space-y-6">
      <header className="flex flex-wrap items-center justify-between gap-4">
        <div className="flex items-center gap-3">
          <div className="rounded-xl border border-amber-500/20 bg-amber-500/10 p-2"><ShieldAlert className="h-6 w-6 text-amber-300" /></div>
          <div>
            <h1 className="text-xl font-black text-white">Real Payment Exceptions</h1>
            <p className="text-sm text-zinc-400">Investigate evidence before resolving a pending membership payment.</p>
          </div>
        </div>
        <button onClick={() => void loadCases()} className="inline-flex items-center gap-2 rounded-lg bg-zinc-800 px-3 py-2 text-sm text-white" disabled={loading}>
          <RefreshCw className="h-4 w-4" /> Refresh
        </button>
      </header>

      <div className="flex flex-wrap gap-2">
        {statusOptions.map(option => (
          <button key={option || 'all'} onClick={() => setStatus(option)} className={`rounded-lg px-3 py-2 text-xs font-bold ${status === option ? 'bg-blue-600 text-white' : 'bg-zinc-800 text-zinc-400'}`}>
            {option ? option.replaceAll('_', ' ') : 'all cases'}
          </button>
        ))}
      </div>

      {error && <div role="alert" className="rounded-xl border border-red-900 bg-red-950/40 p-3 text-sm text-red-200">{error}</div>}
      {message && <div role="status" className="rounded-xl border border-emerald-900 bg-emerald-950/30 p-3 text-sm text-emerald-200">{message}</div>}

      <div className="rounded-2xl border border-amber-900/50 bg-amber-950/20 p-4 text-sm text-amber-100">
        <div className="flex items-start gap-2"><AlertTriangle className="mt-0.5 h-4 w-4 shrink-0" /><p>A user-submitted reference is an unverified claim. Verification requires provider query or settlement evidence, exact amount and currency, a unique provider transaction ID, and review by a second administrator.</p></div>
      </div>

      <section className="grid gap-5 xl:grid-cols-[minmax(0,1fr)_minmax(360px,0.85fr)]">
        <div className="overflow-hidden rounded-2xl border border-zinc-800 bg-zinc-900">
          {loading ? <p className="p-8 text-center text-zinc-400">Loading cases…</p> : cases.length === 0 ? <p className="p-8 text-center text-zinc-500">No cases in this view.</p> : (
            <div className="divide-y divide-zinc-800">
              {cases.map(item => (
                <button key={item.id} onClick={() => { setSelected(item); setError(''); setMessage(''); setEvidenceReference(item.evidence_reference ?? ''); setVerifiedAmount(item.verified_amount ? String(item.verified_amount) : ''); setVerifiedCurrency(item.verified_currency ?? item.currency); setProviderTransactionID(item.provider_transaction_id ?? ''); setInvestigationNotes(item.investigation_notes ?? ''); setDecisionReason(''); }} className={`block w-full p-4 text-left hover:bg-zinc-800/70 ${selected?.id === item.id ? 'bg-zinc-800/70' : ''}`}>
                  <div className="flex flex-wrap items-center justify-between gap-2">
                    <span className="font-mono text-sm font-bold text-white">{item.order_id}</span>
                    <span className="rounded-full bg-zinc-800 px-2 py-1 text-[10px] uppercase text-zinc-300">{item.status.replaceAll('_', ' ')}</span>
                  </div>
                  <div className="mt-2 flex flex-wrap gap-x-4 gap-y-1 text-xs text-zinc-400">
                    <span>{item.user_name || `User #${item.user_id}`}</span><span>{item.provider}</span><span>{item.currency} {item.amount.toFixed(2)}</span><span>Claim: {item.submitted_reference}</span>
                  </div>
                  {item.duplicate_of_case_id && <p className="mt-2 text-xs font-semibold text-amber-300">Possible duplicate of case #{item.duplicate_of_case_id}</p>}
                </button>
              ))}
            </div>
          )}
        </div>

        <div className="rounded-2xl border border-zinc-800 bg-zinc-900 p-5">
          {!selected ? <p className="text-sm text-zinc-500">Select a case to inspect its submitted claim and record evidence.</p> : (
            <div className="space-y-4">
              <div>
                <h2 className="text-lg font-bold text-white">Case #{selected.id}</h2>
                <p className="mt-1 text-xs text-zinc-400">Order {selected.order_id} · {selected.provider} · {selected.currency} {selected.amount.toFixed(2)}</p>
                <p className="mt-2 break-all rounded-lg bg-zinc-800 p-3 text-sm text-zinc-200">User claim: {selected.submitted_reference}</p>
                {selected.duplicate_of_case_id && <p className="mt-2 text-xs text-amber-300">Duplicate claim linked to case #{selected.duplicate_of_case_id}; this case cannot be manually verified.</p>}
              </div>

              {canInvestigate && (selected.status === 'awaiting_investigation' || selected.status === 'evidence_recorded') && (
                <div className="space-y-3 border-t border-zinc-800 pt-4">
                  <h3 className="flex items-center gap-2 font-bold text-white"><ClipboardCheck className="h-4 w-4" /> Record authoritative evidence</h3>
                  <label className="block text-xs text-zinc-400">Evidence source
                    <select value={source} onChange={event => setSource(event.target.value as 'provider_query' | 'settlement_record')} className="mt-1 w-full rounded-lg border border-zinc-700 bg-zinc-800 p-2 text-sm text-white">
                      <option value="provider_query">Authenticated provider query</option><option value="settlement_record">Approved settlement record</option>
                    </select>
                  </label>
                  <input value={evidenceReference} onChange={event => setEvidenceReference(event.target.value)} placeholder="Evidence reference (query or settlement record ID)" className="w-full rounded-lg border border-zinc-700 bg-zinc-800 p-2 text-sm text-white" />
                  <div className="grid grid-cols-[1fr_110px] gap-2">
                    <input type="number" min="0.01" step="0.01" value={verifiedAmount} onChange={event => setVerifiedAmount(event.target.value)} placeholder="Confirmed amount" className="w-full rounded-lg border border-zinc-700 bg-zinc-800 p-2 text-sm text-white" />
                    <input value={verifiedCurrency} onChange={event => setVerifiedCurrency(event.target.value)} aria-label="Verified currency" className="w-full rounded-lg border border-zinc-700 bg-zinc-800 p-2 text-sm text-white" />
                  </div>
                  <input value={providerTransactionID} onChange={event => setProviderTransactionID(event.target.value)} placeholder="Actual provider transaction ID" className="w-full rounded-lg border border-zinc-700 bg-zinc-800 p-2 text-sm text-white" />
                  <textarea value={investigationNotes} onChange={event => setInvestigationNotes(event.target.value)} placeholder="Investigation notes" rows={3} className="w-full rounded-lg border border-zinc-700 bg-zinc-800 p-2 text-sm text-white" />
                  <button onClick={() => void recordEvidence()} disabled={busy} className="w-full rounded-lg bg-blue-600 px-4 py-2 text-sm font-bold text-white disabled:opacity-50">Save evidence for independent review</button>
                </div>
              )}

              {canVerify && (selected.status === 'evidence_recorded' || selected.status === 'awaiting_investigation') && (
                <div className="space-y-3 border-t border-zinc-800 pt-4">
                  <h3 className="font-bold text-white">Independent decision</h3>
                  {selected.status === 'evidence_recorded' && <div className="rounded-lg bg-zinc-800 p-3 text-xs text-zinc-300">{selected.evidence_source}: {selected.evidence_reference}<br />Amount: {selected.verified_currency} {selected.verified_amount?.toFixed(2)}<br />Provider transaction: {selected.provider_transaction_id}<br />Investigator admin: #{selected.investigator_admin_id}</div>}
                  {selected.investigator_admin_id === user?.id && selected.status === 'evidence_recorded' && <p className="text-xs text-amber-300">You cannot verify evidence you recorded, but you can reject the claim with a reason.</p>}
                  <textarea value={decisionReason} onChange={event => setDecisionReason(event.target.value)} placeholder="Decision reason" rows={2} className="w-full rounded-lg border border-zinc-700 bg-zinc-800 p-2 text-sm text-white" />
                  <div className="flex gap-2">
                    {selected.status === 'evidence_recorded' && <button onClick={() => void decideCase('verify')} disabled={busy || selected.investigator_admin_id === user?.id || Boolean(selected.duplicate_of_case_id)} className="inline-flex flex-1 items-center justify-center gap-2 rounded-lg bg-emerald-700 px-3 py-2 text-sm font-bold text-white disabled:opacity-50"><CheckCircle2 className="h-4 w-4" /> Verify and activate</button>}
                    <button onClick={() => void decideCase('reject')} disabled={busy} className="inline-flex flex-1 items-center justify-center gap-2 rounded-lg bg-red-900 px-3 py-2 text-sm font-bold text-white disabled:opacity-50"><XCircle className="h-4 w-4" /> Reject claim</button>
                  </div>
                </div>
              )}

              {selected.decision_reason && <p className="rounded-lg bg-zinc-800 p-3 text-sm text-zinc-300">Decision: {selected.decision_reason}</p>}
            </div>
          )}
        </div>
      </section>
    </main>
  );
}
