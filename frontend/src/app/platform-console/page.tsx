'use client';

import { useCallback, useEffect, useState, type ReactNode } from 'react';
import Link from 'next/link';
import { useRouter } from 'next/navigation';
import { useAuth } from '@/context/AuthContext';
import { api } from '@/lib/api';
import { Spinner } from '@/components/ui/Spinner';
import { AlertCircle, ArrowRight, Database, FolderTree, MapPin, RefreshCw } from 'lucide-react';
import { HuntiqLogo } from '@/components/ui/HuntiqLogo';

interface MasterDataStatus {
  locations_count?: number;
  active_locations?: number;
  categories_count?: number;
  active_categories?: number;
  supported_languages?: string[];
}

function CountCard({ label, value, icon }: { label: string; value?: number; icon: ReactNode }) {
  const count = typeof value === 'number' && Number.isFinite(value)
    ? new Intl.NumberFormat('en-US').format(value)
    : 'Unavailable';
  return (
    <section className="rounded-2xl border border-zinc-800 bg-zinc-900/70 p-5">
      <div className="flex items-start justify-between gap-4">
        <div><p className="text-sm text-zinc-400">{label}</p><p className="mt-2 text-3xl font-semibold text-white">{count}</p></div>
        <span className="rounded-xl border border-zinc-700 bg-zinc-950 p-3 text-zinc-300">{icon}</span>
      </div>
    </section>
  );
}

export default function PlatformConsolePage() {
  const router = useRouter();
  const { user, hasAdminPermission, loading: authLoading } = useAuth();
  const [status, setStatus] = useState<MasterDataStatus | null>(null);
  const [loading, setLoading] = useState(true);
  const [refreshing, setRefreshing] = useState(false);
  const [error, setError] = useState('');

  const canEnter = hasAdminPermission('locations') || hasAdminPermission('categories');

  useEffect(() => {
    if (!authLoading && (!user || !canEnter)) router.replace('/platform-console/login');
  }, [user, authLoading, canEnter, router]);

  const loadStatus = useCallback(async (quiet = false) => {
    if (!user?.token) {
      setLoading(false);
      return;
    }
    if (quiet) setRefreshing(true);
    else setLoading(true);
    setError('');
    try {
      const result = await api.adminMasterDataStatus(user.token);
      setStatus(result ?? null);
    } catch (err) {
      setStatus(null);
      setError(err instanceof Error ? err.message : 'Master data status could not be loaded.');
    } finally {
      setLoading(false);
      setRefreshing(false);
    }
  }, [user?.token]);

  useEffect(() => {
    void loadStatus();
  }, [loadStatus]);

  if (authLoading || loading) {
    return <div className="flex min-h-screen items-center justify-center bg-zinc-950"><Spinner /></div>;
  }

  return (
    <main className="min-h-screen bg-zinc-950 text-zinc-100">
      <header className="border-b border-zinc-800 bg-zinc-950/90 px-4 py-4 lg:px-8">
        <div className="mx-auto flex max-w-7xl flex-wrap items-center justify-between gap-4">
          <div className="flex items-center gap-3">
            <HuntiqLogo size="sm" href="/platform-console" />
            <div><p className="text-xs font-semibold uppercase tracking-wider text-zinc-500">Platform console</p><h1 className="text-xl font-semibold text-white">Master data status</h1></div>
          </div>
          <button type="button" onClick={() => void loadStatus(true)} disabled={refreshing} className="inline-flex items-center gap-2 rounded-lg border border-zinc-700 px-3 py-2 text-sm hover:bg-zinc-900 disabled:opacity-50">
            <RefreshCw size={15} className={refreshing ? 'animate-spin' : ''} /> Refresh
          </button>
        </div>
      </header>

      <div className="mx-auto max-w-7xl space-y-6 px-4 py-8 lg:px-8">
        <p className="text-sm text-zinc-400">These counts come from the location and category registries. This API does not report service health or database migration status.</p>
        {error && <div role="alert" className="flex gap-3 rounded-xl border border-amber-700/50 bg-amber-950/30 p-4 text-sm text-amber-200"><AlertCircle size={18} className="shrink-0" /><span>Master data status is unavailable: {error}</span></div>}

        <div className="grid gap-4 sm:grid-cols-2">
          <CountCard label="Location records" value={status?.locations_count} icon={<MapPin size={20} />} />
          <CountCard label="Active locations" value={status?.active_locations} icon={<MapPin size={20} />} />
          <CountCard label="Category records" value={status?.categories_count} icon={<FolderTree size={20} />} />
          <CountCard label="Active categories" value={status?.active_categories} icon={<FolderTree size={20} />} />
        </div>

        <section className="rounded-2xl border border-zinc-800 bg-zinc-900/60 p-5">
          <div className="flex items-start gap-3">
            <Database size={18} className="mt-0.5 text-zinc-400" />
            <div>
              <h2 className="font-semibold text-white">Administrative platform data</h2>
              <p className="mt-1 text-sm text-zinc-400">Supported interface languages: {status?.supported_languages?.join(', ') || 'Unavailable'}</p>
              <p className="mt-1 text-xs text-zinc-500">The status endpoint currently covers locations and categories only.</p>
            </div>
          </div>
          <nav className="mt-4 flex flex-wrap gap-3" aria-label="Platform administration">
            <Link href="/admin/locations" className="inline-flex items-center gap-2 rounded-lg border border-zinc-700 px-3 py-2 text-sm text-zinc-200 hover:bg-zinc-800">Locations <ArrowRight size={14} /></Link>
            <Link href="/admin/categories" className="inline-flex items-center gap-2 rounded-lg border border-zinc-700 px-3 py-2 text-sm text-zinc-200 hover:bg-zinc-800">Categories <ArrowRight size={14} /></Link>
            <Link href="/admin/settings" className="inline-flex items-center gap-2 rounded-lg border border-zinc-700 px-3 py-2 text-sm text-zinc-200 hover:bg-zinc-800">Settings <ArrowRight size={14} /></Link>
          </nav>
        </section>
      </div>
    </main>
  );
}
