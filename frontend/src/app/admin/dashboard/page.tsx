'use client';

import { useCallback, useEffect, useState, type ReactNode } from 'react';
import Link from 'next/link';
import { useAuth } from '@/context/AuthContext';
import { api } from '@/lib/api';
import { Spinner } from '@/components/ui/Spinner';
import { Activity, AlertCircle, Package, RefreshCw, Users } from 'lucide-react';

interface AnalyticsOverview {
  total_products?: number;
  approved_products?: number;
  pending_products?: number;
  expired_products?: number;
  total_sellers?: number;
  active_sellers?: number;
  total_buyers?: number;
  premium_buyers?: number;
}

interface MetricCardProps {
  label: string;
  value: number | undefined;
  detail: string;
  icon: ReactNode;
}

function MetricCard({ label, value, detail, icon }: MetricCardProps) {
  const displayValue = typeof value === 'number' && Number.isFinite(value)
    ? new Intl.NumberFormat('en-US').format(value)
    : 'Unavailable';

  return (
    <section className="rounded-2xl border border-zinc-800 bg-zinc-900/80 p-5">
      <div className="flex items-start justify-between gap-4">
        <div>
          <p className="text-sm text-zinc-400">{label}</p>
          <p className="mt-2 text-3xl font-semibold text-white">{displayValue}</p>
          <p className="mt-2 text-xs text-zinc-500">{detail}</p>
        </div>
        <div className="rounded-xl border border-zinc-700 bg-zinc-950 p-3 text-zinc-300">{icon}</div>
      </div>
    </section>
  );
}

export default function AdminDashboard() {
  const { user, hasAdminPermission } = useAuth();
  const [stats, setStats] = useState<AnalyticsOverview | null>(null);
  const [loading, setLoading] = useState(true);
  const [refreshing, setRefreshing] = useState(false);
  const [error, setError] = useState('');
  const [lastUpdated, setLastUpdated] = useState<Date | null>(null);

  const canViewAnalytics = hasAdminPermission('analytics');

  const load = useCallback(async (silent = false) => {
    if (!user?.token) {
      setLoading(false);
      return;
    }
    if (!canViewAnalytics) {
      setStats(null);
      setError('Analytics access is not assigned to this administrator.');
      setLoading(false);
      return;
    }

    if (silent) setRefreshing(true);
    else setLoading(true);
    setError('');
    try {
      const data = await api.adminAnalyticsOverview(user.token);
      setStats(data ?? null);
      setLastUpdated(new Date());
    } catch (err) {
      setStats(null);
      setError(err instanceof Error ? err.message : 'Analytics could not be loaded.');
    } finally {
      setLoading(false);
      setRefreshing(false);
    }
  }, [user?.token, canViewAnalytics]);

  useEffect(() => {
    void load();
  }, [load]);

  if (loading) {
    return <div className="flex min-h-64 items-center justify-center"><Spinner /></div>;
  }

  return (
    <main className="mx-auto max-w-7xl space-y-6 pb-10">
      <header className="flex flex-col gap-3 border-b border-zinc-800 pb-5 sm:flex-row sm:items-end sm:justify-between">
        <div>
          <p className="text-xs font-semibold uppercase tracking-wider text-zinc-500">Administration</p>
          <h1 className="mt-1 text-2xl font-semibold text-white">Platform overview</h1>
          <p className="mt-1 text-sm text-zinc-400">Counts are read from the current admin analytics API.</p>
        </div>
        <div className="flex items-center gap-3">
          {lastUpdated && <span className="text-xs text-zinc-500">Updated {lastUpdated.toLocaleTimeString()}</span>}
          <button
            type="button"
            onClick={() => void load(true)}
            disabled={refreshing || !canViewAnalytics}
            className="inline-flex items-center gap-2 rounded-lg border border-zinc-700 bg-zinc-900 px-3 py-2 text-sm text-zinc-200 hover:bg-zinc-800 disabled:opacity-50"
          >
            <RefreshCw size={15} className={refreshing ? 'animate-spin' : ''} />
            Refresh
          </button>
        </div>
      </header>

      {error && (
        <div role="alert" className="flex items-start gap-3 rounded-xl border border-amber-700/50 bg-amber-950/30 p-4 text-sm text-amber-200">
          <AlertCircle size={18} className="mt-0.5 shrink-0" />
          <div>
            <p className="font-medium">Overview data is unavailable</p>
            <p className="mt-1 text-amber-200/80">{error}</p>
          </div>
        </div>
      )}

      <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
        <MetricCard label="Listings" value={stats?.total_products} detail="All listing records" icon={<Package size={20} />} />
        <MetricCard label="Pending listings" value={stats?.pending_products} detail="Currently awaiting review" icon={<Activity size={20} />} />
        <MetricCard label="Active sellers" value={stats?.active_sellers} detail={`Of ${stats?.total_sellers ?? 'unavailable'} seller accounts`} icon={<Users size={20} />} />
        <MetricCard label="Buyers" value={stats?.total_buyers} detail={`${stats?.premium_buyers ?? 'Unavailable'} with a Gold or Premium tier`} icon={<Users size={20} />} />
      </div>

      <section className="rounded-2xl border border-zinc-800 bg-zinc-900/60 p-5">
        <h2 className="text-sm font-semibold text-white">Administration workspaces</h2>
        <p className="mt-1 text-sm text-zinc-400">Open an authorized work queue. Each API request checks access on the server.</p>
        <nav className="mt-4 flex flex-wrap gap-3" aria-label="Administration workspaces">
          {hasAdminPermission('pending') && <Link className="rounded-lg border border-zinc-700 px-3 py-2 text-sm text-zinc-200 hover:bg-zinc-800" href="/admin/products">Listing review</Link>}
          {hasAdminPermission('sellers') && <Link className="rounded-lg border border-zinc-700 px-3 py-2 text-sm text-zinc-200 hover:bg-zinc-800" href="/admin/sellers">Seller administration</Link>}
          {hasAdminPermission('finance') && <Link className="rounded-lg border border-zinc-700 px-3 py-2 text-sm text-zinc-200 hover:bg-zinc-800" href="/admin/finance">Finance workspace</Link>}
          {hasAdminPermission('logs') && <Link className="rounded-lg border border-zinc-700 px-3 py-2 text-sm text-zinc-200 hover:bg-zinc-800" href="/admin/logs">Audit logs</Link>}
        </nav>
      </section>
    </main>
  );
}
