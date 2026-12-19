'use client';

import { useEffect, useState } from 'react';
import { AlertTriangle, CheckCircle2, Search } from 'lucide-react';
import { api } from '@/lib/api';
import type { PaymentVerificationCase } from '@/lib/api/admin';

export function PaymentReferenceSubmission({ orderID, provider, isDemo, token }: { orderID: string; provider: string; isDemo: boolean; token: string }) {
  const [reference, setReference] = useState('');
  const [caseInfo, setCaseInfo] = useState<PaymentVerificationCase | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');

  useEffect(() => {
    let mounted = true;
    api.getPaymentReferenceCase(orderID, token)
      .then(result => { if (mounted) setCaseInfo(result.case); })
      .catch(() => { if (mounted) setCaseInfo(null); });
    return () => { mounted = false; };
  }, [orderID, token]);

  const submit = async () => {
    if (!reference.trim()) {
      setError('Enter the transaction reference shown by the payment provider.');
      return;
    }
    setBusy(true);
    setError('');
    try {
      const result = await api.submitPaymentReference(orderID, reference.trim(), token);
      setCaseInfo(result.case);
      setReference('');
    } catch (err: any) {
      setError(err?.message || 'Could not submit this reference.');
    } finally {
      setBusy(false);
    }
  };

  return (
    <div className="space-y-3 rounded-xl border border-amber-500/30 bg-amber-500/5 p-4">
      <div className="flex items-start gap-2 text-amber-800 dark:text-amber-200">
        <AlertTriangle className="mt-0.5 h-4 w-4 shrink-0" />
        <p className="text-xs">If you completed payment but it is still pending, submit the provider reference for investigation. This claim does not confirm payment or activate membership.</p>
      </div>
      {caseInfo && caseInfo.status !== 'rejected' ? (
        <div className="flex items-start gap-2 rounded-lg bg-zinc-100 p-3 text-xs text-zinc-700 dark:bg-zinc-800 dark:text-zinc-200">
          <CheckCircle2 className="mt-0.5 h-4 w-4 shrink-0 text-emerald-500" />
          <p>{caseInfo.status === 'verified'
            ? `Case #${caseInfo.id} was independently verified. Refresh the payment status to update this screen.`
            : `Reference received · case #${caseInfo.id} · ${caseInfo.status.replaceAll('_', ' ')}. Membership remains pending until independent evidence review.`}</p>
        </div>
      ) : (
        <>
          {caseInfo?.status === 'rejected' && <p className="text-xs text-zinc-500">The previous case was rejected. You may submit a corrected reference if appropriate.</p>}
          <div className="flex gap-2">
            <input value={reference} onChange={event => setReference(event.target.value)} maxLength={128} placeholder="Provider transaction reference" className="min-w-0 flex-1 rounded-lg border border-zinc-300 bg-white px-3 py-2 text-sm text-zinc-900 dark:border-zinc-700 dark:bg-zinc-900 dark:text-white" />
            <button type="button" onClick={() => void submit()} disabled={busy || isDemo || provider === 'demo_mock'} className="inline-flex items-center gap-1 rounded-lg bg-amber-600 px-3 py-2 text-xs font-bold text-white disabled:opacity-50">
              <Search className="h-3.5 w-3.5" /> Submit
            </button>
          </div>
        </>
      )}
      {error && <p role="alert" className="text-xs text-red-600">{error}</p>}
    </div>
  );
}
