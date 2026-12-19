'use client';

import { useCallback, useEffect, useState, type ReactNode } from 'react';
import Link from 'next/link';
import { useRouter } from 'next/navigation';
import { useAuth } from '@/context/AuthContext';
import { api } from '@/lib/api';
import { Spinner } from '@/components/ui/Spinner';
import { AlertCircle, ArrowRight, Package, RefreshCw, Users } from 'lucide-react';
import { HuntiqLogo } from '@/components/ui/HuntiqLogo';

interface ExecutiveOverview {
  total_products?: number;
  pending_products?: number;
  approved_products?: number;
  total_sellers?: number;
  active_sellers?: number;
  total_buyers?: number;
}

function CountCard({ label, value, detail }: { label: string; value?: number; detail: string }) {
  const count = typeof value === 'number' && Number.isFinite(value)
    ? new Intl.NumberFormat('en-US').format(value)
    : 'Unavailable';
  return (
    <section className="rounded-2xl border border-zinc-800 bg-zinc-900/70 p-5">
      <p className="text-sm text-zinc-400">{label}</p>
      <p className="mt-2 text-3xl font-semibold text-white">{count}</p>
      <p className="mt-2 text-xs text-zinc-500">{detail}</p>
    </section>
  );
}

export default function ExecutiveConsolePage() {
  const router = useRouter();
  const { user, loading: authLoading, logout, hasAdminPermission } = useAuth();
  const [overview, setOverview] = useState<ExecutiveOverview | null>(null);
  const [loading, setLoading] = useState(true);
  const [refreshing, setRefreshing] = useState(false);
  const [error, setError] = useState('');
  const [updatedAt, setUpdatedAt] = useState<Date | null>(null);

  const canEnterConsole = hasAdminPermission('analytics');

  useEffect(() => {
    if (!authLoading && (!user || !canEnterConsole)) router.replace('/executive-console/login');
  }, [user, authLoading, canEnterConsole, router]);

  const loadOverview = useCallback(async (quiet = false) => {
    if (!user?.token) {
      setLoading(false);
      return;
    }
    if (quiet) setRefreshing(true);
    else setLoading(true);
    setError('');
    try {
      const result = await api.adminAnalyticsOverview(user.token);
      setOverview(result ?? null);
      setUpdatedAt(new Date());
    } catch (err) {
      setOverview(null);
      setError(err instanceof Error ? err.message : 'Executive overview is unavailable.');
    } finally {
      setLoading(false);
      setRefreshing(false);
    }
  }, [user?.token]);

  useEffect(() => {
    void loadOverview();
  }, [loadOverview]);

  if (authLoading || loading) {
    return <div className="flex min-h-screen items-center justify-center bg-zinc-950"><Spinner /></div>;
  }

  return (
    <main className="min-h-screen bg-zinc-950 text-zinc-100">
      <header className="border-b border-zinc-800 bg-zinc-950/90 px-4 py-4 lg:px-8">
        <div className="mx-auto flex max-w-7xl flex-wrap items-center justify-between gap-4">
          <div className="flex items-center gap-3">
            <HuntiqLogo size="sm" href="/executive-console" />
            <div>
              <p className="text-xs font-semibold uppercase tracking-wider text-zinc-500">Executive console</p>
              <h1 className="text-xl font-semibold text-white">Governance overview</h1>
            </div>
          </div>
          <div className="flex items-center gap-3">
            {updatedAt && <span className="text-xs text-zinc-500">Updated {updatedAt.toLocaleTimeString()}</span>}
            <button type="button" onClick={() => void loadOverview(true)} disabled={refreshing} className="inline-flex items-center gap-2 rounded-lg border border-zinc-700 px-3 py-2 text-sm hover:bg-zinc-900 disabled:opacity-50">
              <RefreshCw size={15} className={refreshing ? 'animate-spin' : ''} /> Refresh
            </button>
            <button type="button" onClick={() => void logout()} className="rounded-lg border border-zinc-700 px-3 py-2 text-sm text-zinc-300 hover:bg-zinc-900">Sign out</button>
          </div>
        </div>
      </header>

      <div className="mx-auto max-w-7xl space-y-6 px-4 py-8 lg:px-8">
        <div>
          <p className="text-sm text-zinc-400">Current counts from the administrative analytics endpoint. Performance and financial measures are not instrumented in this view.</p>
          {updatedAt && <p className="mt-1 text-xs text-zinc-500">Counts are not time-filtered.</p>}
        </div>

        {error && <div role="alert" className="flex gap-3 rounded-xl border border-amber-700/50 bg-amber-950/30 p-4 text-sm text-amber-200"><AlertCircle size={18} className="shrink-0" /><span>Overview data is unavailable: {error}</span></div>}

        <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
          <CountCard label="Listings" value={overview?.total_products} detail="All stored listing records" />
          <CountCard label="Pending listings" value={overview?.pending_products} detail="Awaiting a moderation decision" />
          <CountCard label="Approved listings" value={overview?.approved_products} detail="Approved listing records" />
          <CountCard label="Sellers" value={overview?.total_sellers} detail="Seller accounts" />
          <CountCard label="Active sellers" value={overview?.active_sellers} detail="Seller accounts marked active" />
          <CountCard label="Buyers" value={overview?.total_buyers} detail="Non-administrator user accounts" />
        </div>

        <section className="rounded-2xl border border-zinc-800 bg-zinc-900/60 p-5">
          <h2 className="font-semibold text-white">Department workspaces</h2>
          <div className="mt-4 grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
            <WorkspaceLink href="/security-console" label="Security" icon={<Users size={18} />} />
            <WorkspaceLink href="/platform-console" label="Platform" icon={<Package size={18} />} />
            <WorkspaceLink href="/operations-console" label="Operations" icon={<ArrowRight size={18} />} />
            {hasAdminPermission('finance') && <WorkspaceLink href="/admin/finance" label="Finance" icon={<ArrowRight size={18} />} />}
          </div>
        </section>
      </div>
    </main>
  );
}

function WorkspaceLink({ href, label, icon }: { href: string; label: string; icon: ReactNode }) {
  return <Link href={href} className="flex items-center justify-between rounded-xl border border-zinc-700 px-4 py-3 text-sm text-zinc-200 hover:border-zinc-500 hover:bg-zinc-800/70">{label}<span className="text-zinc-400">{icon}</span></Link>;
}
