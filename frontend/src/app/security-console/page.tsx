'use client';

import { useCallback, useEffect, useState } from 'react';
import Link from 'next/link';
import { useRouter } from 'next/navigation';
import { useAuth } from '@/context/AuthContext';
import { api } from '@/lib/api';
import { Spinner } from '@/components/ui/Spinner';
import { AlertCircle, ArrowRight, RefreshCw, ShieldCheck, XCircle } from 'lucide-react';
import { HuntiqLogo } from '@/components/ui/HuntiqLogo';

interface ActiveAdminSession {
  id: number;
  user_id: number;
  name: string;
  email?: string;
  admin_role: string;
  portal: string;
  ip_address?: string;
  geo_location?: string;
  device_id?: string;
  device_name?: string;
  browser?: string;
  os?: string;
  is_trusted: boolean;
  last_active_at: string;
  absolute_expires_at: string;
}

interface SecurityZone {
  id: number;
  code: string;
  name: string;
  description: string;
  required_role: string;
  is_active: boolean;
  members: Array<{ admin_id: number; name: string; email?: string; admin_role: string; granted_at: string }>;
}

interface AdminLog {
  id: number;
  action: string;
  notes?: string;
  ip_address?: string;
  created_at: string;
}

function errorMessage(error: unknown) {
  return error instanceof Error ? error.message : 'Request failed.';
}

export default function SecurityConsolePage() {
  const router = useRouter();
  const { user, loading: authLoading, logout, hasAdminPermission } = useAuth();
  const [sessions, setSessions] = useState<ActiveAdminSession[]>([]);
  const [zones, setZones] = useState<SecurityZone[]>([]);
  const [auditEvents, setAuditEvents] = useState<AdminLog[]>([]);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [loading, setLoading] = useState(true);
  const [refreshing, setRefreshing] = useState(false);
  const [revoking, setRevoking] = useState<number | null>(null);
  const [notice, setNotice] = useState('');

  const canEnter = hasAdminPermission('trust_safety') || hasAdminPermission('logs') || hasAdminPermission('operations');

  useEffect(() => {
    if (!authLoading && (!user || !canEnter)) router.replace('/security-console/login');
  }, [user, authLoading, canEnter, router]);

  const loadData = useCallback(async (quiet = false) => {
    if (!user?.token) {
      setLoading(false);
      return;
    }
    if (quiet) setRefreshing(true);
    else setLoading(true);
    setErrors({});
    const [sessionResult, zoneResult, logResult] = await Promise.allSettled([
      api.adminGetActiveAdminSessions(user.token),
      api.adminListSecurityZones(user.token),
      api.adminGetLogs({ limit: 20 }, user.token),
    ]);

    const nextErrors: Record<string, string> = {};
    if (sessionResult.status === 'fulfilled') setSessions(Array.isArray(sessionResult.value) ? sessionResult.value : []);
    else { setSessions([]); nextErrors.sessions = errorMessage(sessionResult.reason); }
    if (zoneResult.status === 'fulfilled') setZones(Array.isArray(zoneResult.value) ? zoneResult.value : []);
    else { setZones([]); nextErrors.zones = errorMessage(zoneResult.reason); }
    if (logResult.status === 'fulfilled') setAuditEvents(Array.isArray(logResult.value?.logs) ? logResult.value.logs : []);
    else { setAuditEvents([]); nextErrors.audit = errorMessage(logResult.reason); }
    setErrors(nextErrors);
    setLoading(false);
    setRefreshing(false);
  }, [user?.token]);

  useEffect(() => {
    void loadData();
  }, [loadData]);

  const revokeSession = async (session: ActiveAdminSession) => {
    if (!user?.token || !window.confirm(`Revoke session ${session.id} for ${session.name}?`)) return;
    setRevoking(session.id);
    setNotice('');
    try {
      await api.adminRevokeSession(session.id, 'Revoked from Security Console', user.token);
      setNotice(`Session ${session.id} was revoked by the server.`);
      await loadData(true);
    } catch (error) {
      setErrors((current) => ({ ...current, action: errorMessage(error) }));
    } finally {
      setRevoking(null);
    }
  };

  if (authLoading || loading) {
    return <div className="flex min-h-screen items-center justify-center bg-zinc-950"><Spinner /></div>;
  }

  return (
    <main className="min-h-screen bg-zinc-950 text-zinc-100">
      <header className="border-b border-zinc-800 bg-zinc-950/90 px-4 py-4 lg:px-8">
        <div className="mx-auto flex max-w-7xl flex-wrap items-center justify-between gap-4">
          <div className="flex items-center gap-3">
            <HuntiqLogo size="sm" href="/security-console" />
            <div><p className="text-xs font-semibold uppercase tracking-wider text-zinc-500">Security console</p><h1 className="text-xl font-semibold text-white">Sessions and audit</h1></div>
          </div>
          <div className="flex items-center gap-3">
            <button type="button" onClick={() => void loadData(true)} disabled={refreshing} className="inline-flex items-center gap-2 rounded-lg border border-zinc-700 px-3 py-2 text-sm hover:bg-zinc-900 disabled:opacity-50"><RefreshCw size={15} className={refreshing ? 'animate-spin' : ''} /> Refresh</button>
            <button type="button" onClick={() => void logout()} className="rounded-lg border border-zinc-700 px-3 py-2 text-sm text-zinc-300 hover:bg-zinc-900">Sign out</button>
          </div>
        </div>
      </header>

      <div className="mx-auto max-w-7xl space-y-6 px-4 py-8 lg:px-8">
        <p className="text-sm text-zinc-400">Session and audit data is loaded from protected admin APIs. IP blocking, platform shutdown, and attack telemetry are not available through these APIs.</p>
        {notice && <div role="status" className="rounded-xl border border-emerald-800 bg-emerald-950/30 p-3 text-sm text-emerald-200">{notice}</div>}
        {errors.action && <ErrorBanner title="Session revocation failed" message={errors.action} />}

        <section className="rounded-2xl border border-zinc-800 bg-zinc-900/60 p-5">
          <div className="flex items-center gap-2"><ShieldCheck size={18} className="text-emerald-400" /><h2 className="font-semibold text-white">Active administrator sessions</h2></div>
          <p className="mt-1 text-xs text-zinc-500">Up to 100 active sessions reported by the backend.</p>
          {errors.sessions ? <ErrorBanner title="Session data unavailable" message={errors.sessions} /> : sessions.length === 0 ? <p className="mt-4 text-sm text-zinc-400">No active sessions were returned.</p> : (
            <div className="mt-4 overflow-x-auto">
              <table className="w-full min-w-[800px] text-left text-sm">
                <thead className="text-xs uppercase text-zinc-500"><tr><th className="p-2">Administrator</th><th className="p-2">Portal / role</th><th className="p-2">Device</th><th className="p-2">Network</th><th className="p-2">Last active</th><th className="p-2">Action</th></tr></thead>
                <tbody className="divide-y divide-zinc-800">
                  {sessions.map((session) => <tr key={session.id}>
                    <td className="p-2"><p className="font-medium text-zinc-200">{session.name || `Admin ${session.user_id}`}</p><p className="text-xs text-zinc-500">{session.email || 'Email unavailable'}</p></td>
                    <td className="p-2 text-zinc-300">{session.portal || 'Unknown'}<p className="text-xs text-zinc-500">{session.admin_role}</p></td>
                    <td className="p-2 text-zinc-300">{session.device_name || 'Unknown device'}<p className="text-xs text-zinc-500">{[session.browser, session.os].filter(Boolean).join(' / ') || 'Details unavailable'}</p></td>
                    <td className="p-2 text-zinc-300">{session.ip_address || 'Unavailable'}<p className="text-xs text-zinc-500">{session.geo_location || 'Location unavailable'}</p></td>
                    <td className="p-2 text-zinc-400">{session.last_active_at ? new Date(session.last_active_at).toLocaleString() : 'Unavailable'}</td>
                    <td className="p-2"><button type="button" onClick={() => void revokeSession(session)} disabled={revoking === session.id} className="inline-flex items-center gap-1 rounded-lg border border-red-900/70 px-2.5 py-1.5 text-xs text-red-300 hover:bg-red-950/40 disabled:opacity-50"><XCircle size={14} />{revoking === session.id ? 'Revoking…' : 'Revoke'}</button></td>
                  </tr>)}
                </tbody>
              </table>
            </div>
          )}
        </section>

        <div className="grid gap-6 lg:grid-cols-2">
          <section className="rounded-2xl border border-zinc-800 bg-zinc-900/60 p-5">
            <h2 className="font-semibold text-white">Security zones</h2>
            {errors.zones ? <ErrorBanner title="Security zone data unavailable" message={errors.zones} /> : zones.length === 0 ? <p className="mt-4 text-sm text-zinc-400">No security zones were returned.</p> : (
              <ul className="mt-4 space-y-3">{zones.map((zone) => <li key={zone.id} className="rounded-xl border border-zinc-800 bg-zinc-950/50 p-4">
                <div className="flex items-center justify-between gap-3"><h3 className="font-medium text-zinc-200">{zone.name}</h3><span className={`rounded-full px-2 py-0.5 text-xs ${zone.is_active ? 'bg-emerald-950 text-emerald-300' : 'bg-zinc-800 text-zinc-400'}`}>{zone.is_active ? 'Active' : 'Inactive'}</span></div>
                <p className="mt-1 text-xs text-zinc-500">{zone.code} · Required role: {zone.required_role || 'Not specified'}</p>
                <p className="mt-2 text-sm text-zinc-400">{zone.description || 'No description'}</p>
                <p className="mt-2 text-xs text-zinc-500">{zone.members?.length ?? 0} assigned members</p>
              </li>)}</ul>
            )}
          </section>

          <section className="rounded-2xl border border-zinc-800 bg-zinc-900/60 p-5">
            <h2 className="font-semibold text-white">Recent admin audit records</h2>
            <p className="mt-1 text-xs text-zinc-500">These are administrative audit rows, not an attack detection feed.</p>
            {errors.audit ? <ErrorBanner title="Audit records unavailable" message={errors.audit} /> : auditEvents.length === 0 ? <p className="mt-4 text-sm text-zinc-400">No audit records were returned.</p> : (
              <ul className="mt-4 divide-y divide-zinc-800">{auditEvents.map((event) => <li key={event.id} className="py-3">
                <p className="text-sm font-medium text-zinc-200">{event.action || 'Action not recorded'}</p>
                <p className="mt-1 text-xs text-zinc-400">{event.notes || 'No notes recorded'}</p>
                <p className="mt-1 text-xs text-zinc-600">{event.created_at ? new Date(event.created_at).toLocaleString() : 'Timestamp unavailable'}{event.ip_address ? ` · ${event.ip_address}` : ''}</p>
              </li>)}</ul>
            )}
          </section>
        </div>

        <Link href="/executive-console" className="inline-flex items-center gap-2 text-sm text-zinc-400 hover:text-white">Executive console <ArrowRight size={14} /></Link>
      </div>
    </main>
  );
}

function ErrorBanner({ title, message }: { title: string; message: string }) {
  return <div role="alert" className="mt-4 flex gap-3 rounded-xl border border-amber-800/60 bg-amber-950/30 p-3 text-sm text-amber-200"><AlertCircle size={17} className="shrink-0" /><div><p className="font-medium">{title}</p><p className="mt-1 text-amber-200/80">{message}</p></div></div>;
}
