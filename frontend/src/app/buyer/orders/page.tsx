'use client';
import { useEffect, useState } from 'react';
import { useAuth } from '@/context/AuthContext';
import { useLocale } from '@/hooks/useLocale';
import { api } from '@/lib/api';
import { Spinner } from '@/components/ui/Spinner';
import { MessageSquare, RefreshCw, X } from 'lucide-react';
import { ORDER_STATUS } from '@/lib/constants/statuses';

const STATUS_NAMES: Record<string, Record<string, string>> = {
  en: { all: 'All', pending: 'Pending', contacted: 'Contacted', accepted: 'Accepted', closed: 'Closed', completed: 'Closed', declined: 'Declined', cancelled: 'Cancelled' },
  am: { all: 'ሁሉም', pending: 'በመጠባበቅ ላይ', contacted: 'ተገናኝቷል', accepted: 'ተቀባይነት አግኝቷል', closed: 'ተዘግቷል', completed: 'ተዘግቷል', declined: 'ውድቅ ተደርጓል', cancelled: 'ተሰርዟል' },
  or: { all: 'Hunda', pending: 'Eeggamaa', contacted: 'Wal qunnamaniiru', accepted: 'Fudhatameera', closed: 'Cufameera', completed: 'Cufameera', declined: 'Didameera', cancelled: 'Haqameera' },
  ti: { all: 'ኩሉ', pending: 'ይጽበ ኣሎ', contacted: 'ርክብ ተገይሩ', accepted: 'ተቐባልነት ረኺቡ', closed: 'ተዓጽዩ', completed: 'ተዓጽዩ', declined: 'ተነጺጉ', cancelled: 'ተሰሪዙ' },
};

export default function BuyerOrdersPage() {
  const { user } = useAuth();
  const { locale } = useLocale();
  const lang = STATUS_NAMES[locale] ? locale : 'en';
  const statusMap = STATUS_NAMES[lang] || STATUS_NAMES.en;

  const [orders, setOrders]   = useState<any[]>([]);
  const [loading, setLoading] = useState(true);
  const [filter, setFilter]   = useState('all');
  const [acting, setActing] = useState<number | null>(null);
  const [error, setError] = useState('');

  const load = () => {
    if (!user) return;
    setLoading(true);
    api.getBuyerOrders(user.token)
      .then(o => setOrders(o ?? []))
      .finally(() => setLoading(false));
  };

  useEffect(() => { load(); }, [user]); // eslint-disable-line

  const filtered = filter === 'all' ? orders : orders.filter(o => o.status === filter);
  const statuses = ['all', ...Array.from(new Set(orders.map(o => o.status)))];

  const cancelEnquiry = async (id: number) => {
    if (!user) return;
    setActing(id); setError('');
    try {
      await api.cancelBuyerOrder(id, user.token);
      setOrders(prev => prev.map(o => o.id === id ? { ...o, status: 'cancelled' } : o));
    } catch (err: any) { setError(err?.message || 'Could not cancel enquiry'); }
    finally { setActing(null); }
  };

  if (loading) return <div className="flex items-center justify-center h-64"><Spinner /></div>;

  const titleText =
      lang === 'am' ? 'የእኔ ጥያቄዎች' : lang === 'or' ? 'Gaaffilee Koo' : lang === 'ti' ? 'ሕቶታተይ' : 'My Enquiries';
  const subtitleText =
    lang === 'am'
      ? `ከ${orders.length} ውስጥ ${filtered.length} ጥያቄዎች`
      : lang === 'or'
      ? `gaaffilee ${orders.length} keessaa ${filtered.length}`
      : lang === 'ti'
      ? `ካብ ${orders.length} ${filtered.length} ሕቶታት`
      : `${filtered.length} of ${orders.length} requests`;
  const emptyText =
    lang === 'am' ? 'ምንም ጥያቄዎች እስካሁን የሉም' : lang === 'or' ? 'Hamma yoonaatti gaaffiin hin jiru' : lang === 'ti' ? 'ክሳብ ሕጂ ዝቐረበ ሕቶ የለን' : `No ${filter === 'all' ? '' : filter} requests yet`;
  const productLabel =
    lang === 'am' ? 'ምርት' : lang === 'or' ? 'Oomisha' : lang === 'ti' ? 'ፍርያት' : 'Product';
  const offerLabel =
    lang === 'am' ? 'የቀረበ ዋጋ' : lang === 'or' ? 'Gatii Dhiyaate' : lang === 'ti' ? 'ዝቐረበ ዋጋ' : 'Offer';
  const sellerLabel =
    lang === 'am' ? 'ሻጭ' : lang === 'or' ? 'Gurguraa' : lang === 'ti' ? 'ሸያጢ' : 'Seller';
  const lifecycleNote = lang === 'am'
    ? 'HUNTIQ በቀጥታ ያገናኝዎታል። የጥያቄ ሁኔታ ርክብን ብቻ ይከታተላል፤ ስምምነትን ወይም ክፍያን አያረጋግጥም።'
    : lang === 'or'
    ? 'HUNTIQ kallattiin isin wal qunnamsiisa. Haalli gaaffii qunnamtii qofa agarsiisa; waliigaltee yookaan kaffaltii hin mirkaneessu.'
    : lang === 'ti'
    ? 'HUNTIQ ብቐጥታ የራኽበኩም። ኩነታት ሕቶ ርክብ ጥራይ ይከታተል፤ ስምምዕ ወይ ክፍሊት ኣየረጋግጽን።'
    : 'HUNTIQ connects you directly. Enquiry status tracks contact only; it does not confirm an agreement or payment.';
  const cancelLabel = lang === 'am' ? 'ጥያቄውን ሰርዝ' : lang === 'or' ? 'Gaaffii haqii' : lang === 'ti' ? 'ነቲ ሕቶ ሰርዞ' : 'Cancel enquiry';

  return (
    <div className="space-y-5 max-w-2xl">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-xl font-black text-zinc-900 dark:text-white">{titleText}</h1>
          <p className="text-xs text-zinc-500 mt-0.5">{subtitleText}</p>
        </div>
        <button onClick={load} className="p-2.5 rounded-xl bg-zinc-100 dark:bg-zinc-800 text-zinc-500 hover:text-zinc-700 dark:hover:text-white transition-all tap-bounce active:scale-90 min-h-[38px] min-w-[38px] flex items-center justify-center" aria-label="Refresh enquiries">
          <RefreshCw size={14} />
        </button>
      </div>

      <div className="p-3 bg-blue-50/60 dark:bg-blue-950/30 border border-blue-200 dark:border-blue-800/50 rounded-2xl text-xs text-blue-800 dark:text-blue-300 flex items-center gap-2">
        <span className="text-base">📢</span>
        <span>{lifecycleNote}</span>
      </div>
      {error && <p role="alert" className="text-xs text-red-600">{error}</p>}

      {/* Status filter */}
      <div className="flex gap-1.5 flex-wrap">
        {statuses.map(s => (
          <button key={s} onClick={() => setFilter(s)}
            className={`px-3.5 py-2 min-h-[36px] rounded-xl text-xs font-bold capitalize transition-all tap-bounce active:scale-95 ${
              filter === s
                ? 'bg-[#1769E0] text-white shadow-sm'
                : 'bg-zinc-100 dark:bg-zinc-800 text-zinc-500 hover:text-zinc-700 dark:hover:text-white'
            }`}>
            {statusMap[s] || s}
          </button>
        ))}
      </div>

      {filtered.length === 0 ? (
        <div className="flex flex-col items-center justify-center h-48 gap-3 text-zinc-400">
          <MessageSquare size={32} className="opacity-30" />
          <p className="text-sm">{emptyText}</p>
        </div>
      ) : (
        <div className="space-y-3">
          {filtered.map((o: any) => (
            <div key={o.id} className="bg-white dark:bg-zinc-900 border border-zinc-200 dark:border-zinc-800 rounded-2xl p-4">
              <div className="flex items-start justify-between gap-3">
                <div className="flex-1 min-w-0">
                  <div className="flex items-center gap-2 flex-wrap">
                    <p className="font-bold text-zinc-900 dark:text-white text-sm">{productLabel} #{o.product_id}</p>
                    <span className={`text-[10px] font-black px-2 py-0.5 rounded-full uppercase ${(ORDER_STATUS[o.status] ?? ORDER_STATUS.pending).color}`}>
                      {statusMap[o.status] || o.status}
                    </span>
                  </div>
                  {o.offer_price && !isNaN(Number(o.offer_price)) && (
                    <p className="text-xs text-zinc-500 mt-1">{offerLabel}: ETB {Number(o.offer_price).toLocaleString()}</p>
                  )}
                  {o.message && (
                    <p className="text-xs text-zinc-400 mt-1 italic">"{o.message}"</p>
                  )}
                  {o.seller_note && (
                    <p className="text-xs text-zinc-500 mt-1 bg-zinc-50 dark:bg-zinc-800 rounded-lg px-2.5 py-1.5">
                      {sellerLabel}: "{o.seller_note}"
                    </p>
                  )}
                  {(o.status === 'pending' || o.status === 'contacted' || o.status === 'accepted') && (
                    <button onClick={() => cancelEnquiry(o.id)} disabled={acting === o.id}
                      className="inline-flex items-center gap-1 mt-3 rounded-lg border border-zinc-200 dark:border-zinc-700 px-3 py-1.5 text-xs font-semibold text-zinc-600 dark:text-zinc-300 disabled:opacity-50">
                      <X size={12} /> {cancelLabel}
                    </button>
                  )}
                </div>
                <p className="text-[10px] text-zinc-400 shrink-0 whitespace-nowrap">
                  {new Date(o.created_at).toLocaleDateString('en-GB', { day: '2-digit', month: 'short', year: '2-digit' })}
                </p>
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}
