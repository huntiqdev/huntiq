'use client';

import { useCallback, useEffect, useMemo, useState } from 'react';
import { AlertTriangle, Clipboard, KeyRound, RefreshCw, ShieldCheck, Trash2 } from 'lucide-react';
import { useAuth } from '@/context/AuthContext';
import { api } from '@/lib/api';
import type {
  DevelopmentOTPChallenge,
  DevelopmentOTPHistoryEntry,
  DevelopmentTestAccount,
} from '@/lib/api/admin';

const purposes = [
  { value: 'register', label: 'Registration' },
  { value: 'login', label: 'Login' },
  { value: 'reset_password', label: 'Password recovery' },
  { value: 'phone_change', label: 'Phone change' },
  { value: 'account_security', label: 'Sensitive account confirmation' },
];

export default function AdminTestOTPPage() {
  const { user, hasAdminPermission } = useAuth();
  const canGenerate = hasAdminPermission('development.otp.generate');
  const [accounts, setAccounts] = useState<DevelopmentTestAccount[]>([]);
  const [selectedUserID, setSelectedUserID] = useState('');
  const [purpose, setPurpose] = useState('register');
  const [challenge, setChallenge] = useState<DevelopmentOTPChallenge | null>(null);
  const [history, setHistory] = useState<DevelopmentOTPHistoryEntry[]>([]);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const [message, setMessage] = useState('');

  const selectedAccount = useMemo(
    () => accounts.find((account) => String(account.user_id) === selectedUserID) ?? null,
    [accounts, selectedUserID],
  );

  const loadAccounts = useCallback(async () => {
    if (!user?.token || !canGenerate) return;
    setBusy(true);
    setError('');
    try {
      const result = await api.adminListDevelopmentTestAccounts(user.token);
      const rows = result?.accounts ?? [];
      setAccounts(rows);
      setSelectedUserID((current) => current || (rows[0] ? String(rows[0].user_id) : ''));
    } catch (err: any) {
      setError(err?.message || 'Development OTP console is unavailable in this environment.');
    } finally {
      setBusy(false);
    }
  }, [user?.token, canGenerate]);

  const loadHistory = useCallback(async () => {
    if (!user?.token || !selectedUserID || !canGenerate) return;
    try {
      const result = await api.adminListDevelopmentOTPHistory(Number(selectedUserID), user.token);
      setHistory(result?.history ?? []);
    } catch {
      setHistory([]);
    }
  }, [user?.token, selectedUserID, canGenerate]);

  useEffect(() => { void loadAccounts(); }, [loadAccounts]);
  useEffect(() => {
    setChallenge(null);
    void loadHistory();
  }, [selectedUserID, purpose, loadHistory]);

  const runChallengeAction = async (action: 'generate' | 'show' | 'invalidate') => {
    if (!user?.token || !selectedUserID) return;
    setBusy(true);
    setError('');
    setMessage('');
    try {
      if (action === 'generate') {
        const result = await api.adminGenerateDevelopmentOTP(Number(selectedUserID), purpose, user.token);
        setChallenge(result?.challenge ?? null);
        setMessage('A test OTP was generated in memory and stored only as a hash for normal verification.');
      } else if (action === 'show') {
        const result = await api.adminGetDevelopmentOTP(Number(selectedUserID), purpose, user.token);
        setChallenge(result?.challenge ?? null);
        setMessage('Active test OTP loaded. It is available only in this development process until expiry.');
      } else {
        await api.adminInvalidateDevelopmentOTP(Number(selectedUserID), purpose, user.token);
        setChallenge(null);
        setMessage('The active test OTP was invalidated and cannot be verified.');
      }
      await loadHistory();
    } catch (err: any) {
      setChallenge(null);
      setError(err?.message || 'The development OTP action failed.');
    } finally {
      setBusy(false);
    }
  };

  const copyOTP = async () => {
    if (!challenge?.otp) return;
    try {
      await navigator.clipboard.writeText(challenge.otp);
      setMessage('Test OTP copied.');
    } catch {
      setError('Clipboard access was denied. Select and copy the test code manually.');
    }
  };

  if (!canGenerate) {
    return <div className="mx-auto max-w-3xl p-6 text-sm text-red-300">You do not have the development OTP permission.</div>;
  }

  return (
    <div className="mx-auto w-full max-w-5xl space-y-6 p-4 sm:p-6">
      <header className="flex flex-wrap items-start justify-between gap-4">
        <div className="flex items-center gap-3">
          <div className="rounded-xl border border-amber-500/25 bg-amber-500/10 p-3 text-amber-300"><KeyRound size={22} /></div>
          <div>
            <h1 className="text-2xl font-black text-white">Development OTP Console</h1>
            <p className="mt-1 text-sm text-slate-400">Generate and inspect OTPs for configured test accounts.</p>
          </div>
        </div>
        <span className="rounded-full border border-amber-500/40 bg-amber-500/10 px-3 py-1.5 text-xs font-bold tracking-wide text-amber-200">TEST ONLY</span>
      </header>

      <section className="flex gap-3 rounded-2xl border border-amber-500/30 bg-amber-950/20 p-4 text-sm text-amber-100">
        <AlertTriangle className="mt-0.5 shrink-0" size={18} />
        <p>This console is available only when the backend is explicitly enabled against an isolated development or test database. Codes are held in process memory, expire after five minutes, and are verified by the normal purpose-bound OTP endpoint.</p>
      </section>

      {error && <p role="alert" className="rounded-xl border border-red-500/30 bg-red-500/10 p-3 text-sm text-red-200">{error}</p>}
      {message && <p role="status" className="rounded-xl border border-emerald-500/30 bg-emerald-500/10 p-3 text-sm text-emerald-200">{message}</p>}

      <section className="grid gap-5 rounded-2xl border border-slate-800 bg-slate-950/60 p-5 lg:grid-cols-[1fr_1fr]">
        <div className="space-y-4">
          <label className="block space-y-2 text-sm text-slate-300">
            <span>Approved test account</span>
            <select
              value={selectedUserID}
              onChange={(event) => setSelectedUserID(event.target.value)}
              disabled={busy || accounts.length === 0}
              className="w-full rounded-xl border border-slate-700 bg-slate-900 px-3 py-2.5 text-white"
            >
              {accounts.length === 0 && <option value="">No configured test accounts</option>}
              {accounts.map((account) => (
                <option key={account.user_id} value={account.user_id}>
                  {account.display_name} · {account.role} · {account.phone_masked} · #{account.user_id}
                </option>
              ))}
            </select>
          </label>
          <label className="block space-y-2 text-sm text-slate-300">
            <span>OTP purpose</span>
            <select value={purpose} onChange={(event) => setPurpose(event.target.value)} disabled={busy} className="w-full rounded-xl border border-slate-700 bg-slate-900 px-3 py-2.5 text-white">
              {purposes.map((item) => <option key={item.value} value={item.value}>{item.label}</option>)}
            </select>
          </label>
          <div className="flex flex-wrap gap-2">
            <button type="button" disabled={busy || !selectedAccount} onClick={() => void runChallengeAction('generate')} className="rounded-xl bg-blue-600 px-4 py-2.5 text-sm font-bold text-white disabled:opacity-50">
              {busy ? 'Working…' : 'Generate test OTP'}
            </button>
            <button type="button" disabled={busy || !selectedAccount} onClick={() => void runChallengeAction('show')} className="rounded-xl border border-slate-700 px-4 py-2.5 text-sm font-semibold text-slate-200 disabled:opacity-50">
              <span className="inline-flex items-center gap-2"><RefreshCw size={15} /> Show active OTP</span>
            </button>
            <button type="button" disabled={busy || !selectedAccount} onClick={() => void runChallengeAction('invalidate')} className="rounded-xl border border-red-500/30 px-4 py-2.5 text-sm font-semibold text-red-200 disabled:opacity-50">
              <span className="inline-flex items-center gap-2"><Trash2 size={15} /> Invalidate</span>
            </button>
          </div>
        </div>

        <div className="flex min-h-48 flex-col justify-center rounded-xl border border-slate-800 bg-slate-900/70 p-5">
          {challenge ? (
            <>
              <div className="flex items-center gap-2 text-xs font-bold uppercase tracking-wider text-amber-300"><ShieldCheck size={15} /> Test OTP · {challenge.purpose}</div>
              <div className="mt-3 flex flex-wrap items-center gap-3">
                <output aria-label="Test OTP" className="font-mono text-4xl font-black tracking-[0.25em] text-white">{challenge.otp}</output>
                <button type="button" onClick={() => void copyOTP()} className="rounded-lg border border-slate-700 p-2 text-slate-300 hover:text-white" aria-label="Copy test OTP"><Clipboard size={17} /></button>
              </div>
              <p className="mt-3 text-xs text-slate-400">Expires {new Date(challenge.expires_at).toLocaleString()} · This code is not sent by SMS.</p>
            </>
          ) : (
            <p className="text-sm text-slate-500">Generate or load an active code for a configured test account.</p>
          )}
        </div>
      </section>

      <section className="overflow-hidden rounded-2xl border border-slate-800 bg-slate-950/60">
        <div className="border-b border-slate-800 px-5 py-4">
          <h2 className="font-bold text-white">Test OTP history</h2>
          <p className="mt-1 text-xs text-slate-500">This process-local history never includes OTP values.</p>
        </div>
        {history.length === 0 ? <p className="p-5 text-sm text-slate-500">No test OTP actions for this account.</p> : (
          <div className="overflow-x-auto">
            <table className="w-full text-left text-sm">
              <thead className="bg-slate-900/70 text-xs uppercase text-slate-500"><tr><th className="px-5 py-3">Purpose</th><th className="px-5 py-3">Status</th><th className="px-5 py-3">Created</th><th className="px-5 py-3">Expires</th></tr></thead>
              <tbody>{history.map((entry, index) => <tr key={`${entry.created_at}-${index}`} className="border-t border-slate-800/70 text-slate-300"><td className="px-5 py-3">{entry.purpose}</td><td className="px-5 py-3 capitalize">{entry.status}</td><td className="px-5 py-3">{new Date(entry.created_at).toLocaleString()}</td><td className="px-5 py-3">{new Date(entry.expires_at).toLocaleString()}</td></tr>)}</tbody>
            </table>
          </div>
        )}
      </section>
    </div>
  );
}
