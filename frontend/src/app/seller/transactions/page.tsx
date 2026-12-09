'use client';
import { useEffect, useState } from 'react';
import { useAuth } from '@/context/AuthContext';
import { api } from '@/lib/api';
import { Spinner } from '@/components/ui/Spinner';
import { Search, FileText, Lock, Star, ShieldAlert } from 'lucide-react';
import Link from 'next/link';
import { INPUT_CLS } from '@/lib/constants/styles';
import { useLocale } from '@/hooks/useLocale';
import { fmtTpl } from '@/lib/i18n';

export default function SellerTransactionsPage() {
  const { user } = useAuth();
  const { t } = useLocale();
  const u = (t as any).ui ?? {};
  const [txns, setTxns] = useState<any[]>([]);
  const [loading, setLoading] = useState(true);
  const [search, setSearch] = useState('');
  const [tierError, setTierError] = useState(false);

  useEffect(() => {
    if (!user) return;
    api.getSellerTransactions(user.token)
      .then(r => setTxns(r ?? []))
      .catch(err => {
        if (err?.message?.includes('gold tier') || err?.message?.includes('requires gold')) {
          setTierError(true);
        }
      })
      .finally(() => setLoading(false));
  }, [user]);

  if (loading) return <div className="flex items-center justify-center h-64"><Spinner /></div>;

  if (tierError) {
    return (
      <div className="flex flex-col items-center justify-center min-h-[50vh] gap-4 text-center px-4">
        <div className="w-16 h-16 rounded-2xl bg-yellow-100 dark:bg-yellow-900/30 flex items-center justify-center">
          <Lock size={28} className="text-yellow-500" />
        </div>
        <div>
          <h2 className="text-lg font-black text-zinc-900 dark:text-white">{u.gold_tier_required ?? 'Gold Tier Required'}</h2>
          <p className="text-sm text-zinc-500 mt-1 max-w-xs">
            {fmtTpl(
              u.reported_agreements_tier_desc ?? 'Reported agreement history is available with Gold membership and above.',
              { threshold: '' }
            )}
          </p>
        </div>
        <Link href="/seller/pay?upgrade=1"
          className="flex items-center gap-2 bg-yellow-500 hover:bg-yellow-400 text-white px-6 py-3 rounded-xl font-bold text-sm transition-colors">
          <Star size={15} /> {u.upgrade_to_gold ?? 'Upgrade to Gold'}
        </Link>
      </div>
    );
  }

  const filtered = txns.filter(tx =>
    !search || [tx.buyer_name, tx.buyer_phone].some((v: string) => v?.toLowerCase().includes(search.toLowerCase()))
  );

  return (
    <div className="space-y-5 max-w-4xl">
      <div>
        <h1 className="text-xl font-black text-zinc-900 dark:text-white">{u.reported_agreements_title ?? 'Reported Agreements'}</h1>
        <p className="text-xs text-zinc-500 mt-0.5">{txns.length}</p>
      </div>

      <div className="flex items-start gap-2 rounded-xl border border-amber-200 bg-amber-50 px-3 py-2.5 text-xs text-amber-800 dark:border-amber-900 dark:bg-amber-950/30 dark:text-amber-300">
        <ShieldAlert size={15} className="mt-0.5 shrink-0" />
        <p>{u.reported_agreements_disclaimer ?? 'These are seller-submitted reports. HUNTIQ has not verified an agreement or payment; reports do not change listing availability.'}</p>
      </div>

      {/* Search */}
      <div className="relative max-w-xs">
        <Search size={14} className="absolute left-3 top-1/2 -translate-y-1/2 text-zinc-400 pointer-events-none" />
        <input value={search} onChange={e => setSearch(e.target.value)}
          placeholder={u.search_by_buyer ?? 'Search by interested party...'}
          className={`pl-9 pr-3 py-2 ${INPUT_CLS}`} />
      </div>

      {/* Transactions */}
      {filtered.length === 0 ? (
        <div className="bg-white dark:bg-zinc-900 border border-zinc-200 dark:border-zinc-800 rounded-2xl p-12 text-center">
          <FileText size={32} className="mx-auto mb-3 text-zinc-300 dark:text-zinc-600" />
          <p className="text-zinc-400">{u.no_reported_agreements ?? 'No agreement reports yet'}</p>
        </div>
      ) : (
        <div className="bg-white dark:bg-zinc-900 border border-zinc-200 dark:border-zinc-800 rounded-2xl overflow-hidden">
          <div className="overflow-x-auto">
            <table className="w-full text-sm">
              <thead className="bg-zinc-50 dark:bg-zinc-800 border-b border-zinc-100 dark:border-zinc-700">
                <tr>
                  {[
                    u.tbl_product ?? 'Product',
                    u.tbl_buyer ?? 'Interested party',
                    u.phone ?? 'Phone',
                    u.reported_amount ?? 'Reported amount',
                    u.verification_status ?? 'Verification',
                    u.status_label ?? 'Report status',
                    u.tbl_date ?? 'Date',
                  ].map(h => (
                    <th key={h} className="px-4 py-3 text-left text-[10px] font-black uppercase tracking-widest text-zinc-400">{h}</th>
                  ))}
                </tr>
              </thead>
              <tbody className="divide-y divide-zinc-100 dark:divide-zinc-800">
                {filtered.map(tx => (
                  <tr key={tx.id} className="hover:bg-zinc-50 dark:hover:bg-zinc-800/50 transition-colors">
                    <td className="px-4 py-3 text-zinc-400 text-xs">#{tx.product_id}</td>
                    <td className="px-4 py-3 font-semibold text-zinc-800 dark:text-zinc-200">{tx.buyer_name}</td>
                    <td className="px-4 py-3 text-zinc-500 text-xs">{tx.buyer_phone}</td>
                    <td className="px-4 py-3 font-bold text-zinc-700 dark:text-zinc-300">ETB {Number(tx.amount).toLocaleString()}</td>
                    <td className="px-4 py-3 text-xs font-semibold text-amber-700 dark:text-amber-400">{u.agreement_unverified ?? 'Unverified report'}</td>
                    <td className="px-4 py-3">
                      <span className={`text-[10px] font-black px-2 py-0.5 rounded-full uppercase ${
                        tx.status === 'closed' || tx.status === 'completed' ? 'bg-zinc-100 dark:bg-zinc-800 text-zinc-600' : 'bg-yellow-100 dark:bg-yellow-900/30 text-yellow-600'
                      }`}>{tx.status}</span>
                    </td>
                    <td className="px-4 py-3 text-zinc-400 text-xs">{new Date(tx.created_at).toLocaleDateString()}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      )}
    </div>
  );
}
