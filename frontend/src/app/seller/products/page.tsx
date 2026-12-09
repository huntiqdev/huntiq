'use client';
import { useEffect, useState, useCallback, Suspense } from 'react';
import { useAuth } from '@/context/AuthContext';
import { useSearchParams, useRouter } from 'next/navigation';
import { api, type UploadEligibility } from '@/lib/api';
import { Spinner } from '@/components/ui/Spinner';
import { Modal } from '@/components/ui/Modal';
import { ProductForm } from '@/components/seller/ProductForm';
import Link from 'next/link';
import { Plus, Pencil, Trash2, Search, Image as ImageIcon, AlertCircle, Clock, DollarSign, Megaphone, Lock, CreditCard, ShieldCheck } from 'lucide-react';
import { resolveImageUrl } from '@/lib/utils/imageUrl';
import { useLocale } from '@/hooks/useLocale';
import { usePaymentSettings } from '@/hooks/usePaymentSettings';
import { fmtTpl } from '@/lib/i18n';

const STATUS_STYLE: Record<string, string> = {
  pending:  'bg-yellow-100 dark:bg-yellow-900/30 text-yellow-700 dark:text-yellow-400',
  approved: 'bg-green-100 dark:bg-green-900/30 text-green-700 dark:text-green-400',
  rejected: 'bg-red-100 dark:bg-red-900/30 text-red-700 dark:text-red-400',
  expired:  'bg-zinc-100 dark:bg-zinc-800 text-zinc-500',
  sold:     'bg-emerald-100 dark:bg-emerald-900/30 text-emerald-700 dark:text-emerald-400',
};

function daysRemaining(expiresAt: string | null | undefined): number | null {
  if (!expiresAt) return null;
  const diff = new Date(expiresAt).getTime() - Date.now();
  return Math.max(0, Math.ceil(diff / 86_400_000));
}

function SellerProductsContent() {
  const { user, sellerPreference } = useAuth();
  const { t } = useLocale();
  const { settings } = usePaymentSettings();
  const u = (t as any).ui ?? {};
  const tierDict = (t as any).tier ?? {};
  const sn = (t as any).seller_nav ?? {};
  const searchParams = useSearchParams();
  const router = useRouter();
  const isRentMode = searchParams.get('preference') === 'rent' || sellerPreference === 'rent';
  const isBothMode = sellerPreference === 'both';
  const pageTitle = isRentMode ? (sn.properties_rentals ?? 'My Properties & Rentals') : isBothMode ? (sn.my_products ?? 'My Listings') : (sn.my_products ?? 'My Products');
  const addBtnLabel = isRentMode ? (u.rent_asset_btn?.replace(/^\+\s*/, '') ?? 'Add Rental Property') : isBothMode ? (u.add_listing?.replace(/^\+\s*/, '') ?? 'Add Listing') : (u.add_product?.replace(/^\+\s*/, '') ?? 'Add Product');

  const [products, setProducts] = useState<any[]>([]);
  const [loading, setLoading] = useState(true);
  const [showCreate, setShowCreate] = useState(false);
  const [intentCondition, setIntentCondition] = useState<string | undefined>();
  const [editing, setEditing] = useState<any | null>(null);
  const [filter, setFilter] = useState('all');
  const [search, setSearch] = useState('');
  const [error, setError] = useState('');

  const [confirmDelete, setConfirmDelete] = useState<number | null>(null);
  const [eligibility, setEligibility] = useState<UploadEligibility | null>(null);
  const [availabilityUpdating, setAvailabilityUpdating] = useState<number | null>(null);

  const load = useCallback(() => {
    if (!user) return;
    Promise.all([
      api.getSellerProductsDetailed(user.token),
      api.getSellerUploadEligibility(user.token).catch(() => null),
    ])
      .then(([p, el]) => {
        setProducts(p ?? []);
        setEligibility(el);
      })
      .finally(() => setLoading(false));
  }, [user]);

  useEffect(() => { load(); }, [load]);

  // Auto-open add product modal when coming from /sell with intent
  useEffect(() => {
    if (searchParams.get('new') === '1') {
      const cond = searchParams.get('condition') ?? undefined;
      setIntentCondition(cond);
      setShowCreate(true);
    }
  }, []); // eslint-disable-line react-hooks/exhaustive-deps

  const handleDelete = async (id: number) => {
    if (!user) return;
    if (confirmDelete !== id) { setConfirmDelete(id); return; }
    setConfirmDelete(null);
    try {
      await api.deleteSellerProduct(id, user.token);
      setProducts(prev => prev.filter(p => p.id !== id));
      load();
    } catch (err: any) { setError(err.message); }
  };

  const setAvailability = async (id: number, status: string) => {
    if (!user) return;
    setAvailabilityUpdating(id);
    setError('');
    try {
      await api.setSellerProductAvailability(id, status, user.token);
      setProducts(prev => prev.map(p => p.id === id ? { ...p, availability_status: status } : p));
    } catch (err: any) {
      setError(err?.message || 'Could not update listing availability');
    } finally {
      setAvailabilityUpdating(null);
    }
  };

  const FILTERS = ['all', 'pending', 'approved', 'rejected', 'expired'];
  const ACTIVITY_TABS = ['all', 'sale', 'rent', 'announce'] as const;
  const [activityFilter, setActivityFilter] = useState<'all' | 'sale' | 'rent' | 'announce'>('all');

  const filtered = products
    .filter(p => activityFilter === 'all' || (p.listing_type || 'sale') === activityFilter)
    .filter(p => filter === 'all' || p.status === filter)
    .filter(p => !search || p.title.toLowerCase().includes(search.toLowerCase()));

  const counts = FILTERS.reduce((acc, s) => {
    acc[s] = s === 'all' ? products.length : products.filter(p => p.status === s).length;
    return acc;
  }, {} as Record<string, number>);

  if (loading) return <div className="flex items-center justify-center h-64"><Spinner /></div>;

  return (
    <div className="space-y-4 max-w-4xl">
      <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
        <div>
          <h1 className="text-xl font-black text-zinc-900 dark:text-white">{pageTitle}</h1>
          <p className="text-xs text-zinc-500 mt-0.5">
            {fmtTpl(u.my_products_sub_tpl ?? '{total} total · {active} active · {tier} tier (max {maxImages} images/product)', {
              total: products.length,
              active: counts.approved ?? 0,
              tier: tierDict[user?.tier || 'normal'] ?? (user?.tier || 'Normal'),
              maxImages: user?.tier === 'premium' ? settings.premium_max_images : user?.tier === 'gold' ? settings.gold_max_images : settings.normal_max_images,
            })}
          </p>
        </div>
        <div className="flex flex-wrap gap-2">
          <button onClick={() => setShowCreate(true)}
            className="flex items-center gap-1.5 text-white px-3.5 py-2.5 min-h-[42px] rounded-xl text-xs font-bold transition-all shadow-sm bg-[#1769E0] hover:bg-[#1055BD]">
            <Plus size={14} /> {addBtnLabel}
          </button>
          <button onClick={() => router.push('/seller/product/new?type=rent')}
            className="flex items-center gap-1.5 text-white px-3 py-2.5 min-h-[42px] rounded-xl text-xs font-bold transition-all shadow-sm bg-teal-600 hover:bg-teal-700">
            <Plus size={14} /> {u.badge_rent ?? 'Rent'}
          </button>
          <button onClick={() => router.push('/seller/product/new?type=announce')}
            className="flex items-center gap-1.5 text-white px-3 py-2.5 min-h-[42px] rounded-xl text-xs font-bold transition-all shadow-sm bg-indigo-600 hover:bg-indigo-700">
            <Plus size={14} /> {u.badge_announce ?? 'Announce'}
          </button>
        </div>
      </div>

      {error && (
        <div className="flex items-center gap-2 bg-red-50 dark:bg-red-900/20 border border-red-200 dark:border-red-800 rounded-xl px-3 py-2">
          <AlertCircle size={14} className="text-red-500 shrink-0" />
          <p className="text-sm text-red-600 dark:text-red-400">{error}</p>
        </div>
      )}

      {eligibility && eligibility.payment_required && !eligibility.can_upload && (
        <div
          data-testid="reupload-payment-gate-banner"
          className="flex flex-col sm:flex-row sm:items-center justify-between gap-3 rounded-2xl border border-amber-300 dark:border-amber-700/60 bg-amber-50 dark:bg-amber-950/30 p-4"
        >
          <div className="flex items-start gap-3">
            <div className="w-9 h-9 rounded-xl bg-amber-500/20 text-amber-600 dark:text-amber-400 flex items-center justify-center shrink-0">
              <Lock size={18} />
            </div>
            <div>
              <p className="text-xs font-black uppercase tracking-wider text-amber-800 dark:text-amber-300">
                {fmtTpl(u.reupload_lock_title_tpl ?? 'Re-upload Payment Required (ETB {fee})', {
                  fee: eligibility.upload_fee_etb.toLocaleString(),
                })}{' '}
                ({tierDict[eligibility.tier] ?? eligibility.tier})
              </p>
              <p className="text-xs text-amber-700 dark:text-amber-200/80 mt-0.5">
                {fmtTpl(u.reupload_lock_desc_tpl ?? 'You deleted a previously published listing. To publish another item, please complete the single re-upload fee of ETB {fee}.', {
                  fee: eligibility.upload_fee_etb.toLocaleString(),
                })}
              </p>
            </div>
          </div>
          <Link
            href="/seller/pay?mode=reupload"
            className="inline-flex items-center justify-center gap-1.5 px-4 py-2.5 rounded-xl bg-amber-600 hover:bg-amber-500 text-white text-xs font-black whitespace-nowrap shrink-0 shadow-sm"
          >
            <CreditCard size={14} />{' '}
            {fmtTpl(u.pay_unlock_btn_tpl ?? 'Pay ETB {fee} to Unlock Re-upload →', {
              fee: eligibility.upload_fee_etb.toLocaleString(),
            })}
          </Link>
        </div>
      )}

      {eligibility && eligibility.paid_upload_credits > 0 && (
        <div className="flex items-center justify-between gap-2 rounded-2xl border border-emerald-300 dark:border-emerald-700/50 bg-emerald-50 dark:bg-emerald-950/30 px-4 py-2.5 text-xs">
          <div className="flex items-center gap-2 text-emerald-700 dark:text-emerald-300 font-bold">
            <ShieldCheck size={15} />
            <span>
              {fmtTpl(u.upload_pass_active_tpl ?? 'Re-upload Pass Active (ETB {fee} verified)', {
                fee: eligibility.upload_fee_etb.toLocaleString(),
              })}{' '}
              ({eligibility.paid_upload_credits})
            </span>
          </div>
        </div>
      )}

      {/* Activity Pillar Tabs */}
      <div className="flex gap-1.5 flex-wrap">
        {ACTIVITY_TABS.map(act => (
          <button key={act} onClick={() => setActivityFilter(act)}
            className={`px-3 py-1.5 rounded-xl text-xs font-bold uppercase tracking-wider transition-all ${
              activityFilter === act
                ? act === 'rent' ? 'bg-teal-600 text-white' : act === 'announce' ? 'bg-indigo-600 text-white' : 'bg-[#1769E0] text-white'
                : 'bg-zinc-100 dark:bg-zinc-800 text-zinc-600 dark:text-zinc-300'
            }`}>
            {act === 'all' ? (u.all_activities ?? 'All Activities') : act === 'rent' ? (u.badge_rent ?? 'RENT') : act === 'announce' ? (u.badge_announce ?? 'ANNOUNCE') : (u.badge_sale ?? 'SALE')}
          </button>
        ))}
      </div>

      {/* Filters */}
      <div className="flex flex-col sm:flex-row gap-2.5">
        <div className="relative flex-1 w-full sm:max-w-xs">
          <Search size={14} className="absolute left-3 top-1/2 -translate-y-1/2 text-zinc-400 pointer-events-none" />
          <input value={search} onChange={e => setSearch(e.target.value)}
            placeholder={u.search ?? 'Search products...'}
            className="w-full pl-9 pr-3 py-2 text-base sm:text-sm min-h-[42px] border border-zinc-200 dark:border-zinc-700 rounded-xl outline-none focus:ring-2 focus:ring-orange-600 bg-zinc-50 dark:bg-zinc-800 transition-all text-zinc-900 dark:text-zinc-100" />
        </div>
        <div className="flex gap-1.5 flex-wrap">
          {FILTERS.map(s => (
            <button key={s} onClick={() => setFilter(s)}
              className={`px-3 py-1.5 min-h-[36px] rounded-xl text-xs font-bold capitalize transition-all tap-bounce active:scale-95 ${
                filter === s ? 'bg-orange-600 text-white shadow-sm' : 'bg-zinc-100 dark:bg-zinc-800 text-zinc-600 dark:text-zinc-400 hover:bg-zinc-200 dark:hover:bg-zinc-700'
              }`}>
              {(u[`status_${s}`] ?? s)} ({counts[s]})
            </button>
          ))}
        </div>
      </div>

      {/* Product list */}
      {filtered.length === 0 ? (
        <div className="bg-white dark:bg-zinc-900 border border-zinc-200 dark:border-zinc-800 rounded-2xl p-12 text-center">
          <p className="text-zinc-400">{u.no_products ?? 'No products found'}</p>
        </div>
      ) : (
        <div className="space-y-3">
          {filtered.map(p => {
            const days = daysRemaining(p.expires_at);
            const urgent = days !== null && days <= 3 && p.status === 'approved';
            const canDelete = true; // Users on Normal, Gold, and Premium can delete anytime (re-upload requires payment)
            const canEdit = p.status === 'pending' || p.status === 'rejected';

            return (
              <div key={p.id} className={`bg-white dark:bg-zinc-900 border rounded-2xl p-4 hover:shadow-md transition-all ${
                urgent ? 'border-red-200 dark:border-red-800' : 'border-zinc-200 dark:border-zinc-800'
              }`}>
                <div className="flex gap-4">
                  {p.images?.[0] ? (
                    <img src={resolveImageUrl(p.images[0].image_url)} alt={p.title}
                      className="w-16 h-16 rounded-xl object-cover bg-zinc-100 shrink-0" />
                  ) : p.listing_type === 'announce' ? (
                    <div className="w-16 h-16 rounded-xl bg-gradient-to-br from-indigo-600 to-blue-700 text-white flex items-center justify-center shrink-0">
                      <Megaphone size={20} />
                    </div>
                  ) : (
                    <div className="w-16 h-16 rounded-xl bg-zinc-100 dark:bg-zinc-800 flex items-center justify-center shrink-0">
                      <ImageIcon size={20} className="text-zinc-300" />
                    </div>
                  )}

                  <div className="flex-1 min-w-0">
                    <div className="flex items-start justify-between gap-2">
                      <div className="min-w-0">
                        <div className="flex items-center gap-1.5 flex-wrap">
                          <span className={`text-[9px] font-black px-1.5 py-0.5 rounded uppercase ${
                            p.listing_type === 'rent' ? 'bg-teal-100 text-teal-700 dark:bg-teal-900/40 dark:text-teal-300'
                            : p.listing_type === 'announce' ? 'bg-indigo-100 text-indigo-700 dark:bg-indigo-900/40 dark:text-indigo-300'
                            : 'bg-blue-100 text-blue-700 dark:bg-blue-900/40 dark:text-blue-300'
                          }`}>
                            {p.listing_type || 'sale'}
                          </span>
                          <p className="font-bold text-zinc-900 dark:text-white truncate">{p.title}</p>
                        </div>
                        <p className="text-sm text-orange-600 font-bold mt-0.5">
                          {p.listing_type === 'rent' && p.rental_price != null
                            ? `ETB ${Number(p.rental_price).toLocaleString()} / ${p.rental_duration_unit || 'month'}`
                            : p.listing_type === 'announce' && (!p.price || Number(p.price) <= 0)
                            ? 'Contact / Apply'
                            : `ETB ${Number(p.price ?? 0).toLocaleString()}`}
                        </p>
                      </div>
                      <span className={`text-[10px] font-black px-2 py-0.5 rounded-full uppercase shrink-0 ${STATUS_STYLE[p.status] ?? 'bg-zinc-100 text-zinc-500'}`}>
                        {p.status}
                      </span>
                    </div>

                    {/* Time remaining + fee row */}
                    <div className="flex flex-wrap items-center gap-3 mt-1.5">
                      {days !== null && p.status === 'approved' && (
                        <span className={`flex items-center gap-1 text-xs font-bold ${urgent ? 'text-red-500' : 'text-green-600'}`}>
                          <Clock size={11} />
                          {days === 0 ? 'Expires today!' : `${days} days left`}
                        </span>
                      )}
                      {p.status === 'expired' && (
                        <span className="flex items-center gap-1 text-xs text-zinc-400">
                          <Clock size={11} /> Expired {p.expires_at ? new Date(p.expires_at).toLocaleDateString() : ''}
                        </span>
                      )}
                      {p.total_fee_amount != null && (
                        <span className={`flex items-center gap-1 text-xs font-bold ${
                          p.fee_paid ? 'text-green-500' : p.fee_payment_pending ? 'text-yellow-500' : 'text-red-500'
                        }`}>
                          <DollarSign size={11} />
                          Fee: ETB {Number(p.total_fee_amount).toLocaleString()}
                          {p.total_fee_percent != null && ` (${p.total_fee_percent}%)`}
                          {p.fee_paid ? ' ✓ verified' : p.fee_payment_pending ? ' ⏳ pending verification' : ' — unpaid'}
                        </span>
                      )}
                      <span className="text-xs text-zinc-400">{new Date(p.created_at).toLocaleDateString()}</span>
                    </div>

                    {p.admin_notes && (
                      <div className="mt-2 flex items-start gap-1.5 bg-amber-50 dark:bg-amber-900/20 border border-amber-200 dark:border-amber-800 rounded-lg px-2.5 py-1.5">
                        <AlertCircle size={12} className="text-amber-600 shrink-0 mt-0.5" />
                        <p className="text-xs text-amber-700 dark:text-amber-400">{p.admin_notes}</p>
                      </div>
                    )}
                  </div>
                </div>

                {/* Actions */}
                <div className="flex gap-2 mt-3 pt-3 border-t border-zinc-100 dark:border-zinc-800">
                  {p.status === 'approved' && (
                    <label className="flex items-center gap-2 text-[11px] font-semibold text-zinc-500">
                      {u.availability_label ?? 'Availability'}
                      <select
                        value={p.availability_status || 'available'}
                        disabled={availabilityUpdating === p.id}
                        onChange={e => setAvailability(p.id, e.target.value)}
                        className="max-w-[210px] min-h-[36px] rounded-lg border border-zinc-200 dark:border-zinc-700 bg-white dark:bg-zinc-800 px-2 text-xs text-zinc-800 dark:text-zinc-200"
                        aria-label={u.availability_label ?? 'Listing availability'}
                      >
                        <option value="available">{u.availability_available ?? 'Available'}</option>
                        <option value="temporarily_unavailable">{u.availability_temporary ?? 'Temporarily unavailable'}</option>
                        <option value="owner_confirmed_unavailable">{u.availability_owner_unavailable ?? 'Owner confirmed unavailable'}</option>
                        <option value="withdrawn">{u.availability_withdrawn ?? 'Withdrawn'}</option>
                      </select>
                    </label>
                  )}
                  {canEdit && (
                    <button onClick={() => setEditing(p)}
                      className="flex items-center gap-1.5 px-3 py-1.5 rounded-lg bg-zinc-100 dark:bg-zinc-800 hover:bg-orange-100 dark:hover:bg-orange-900/30 text-zinc-600 dark:text-zinc-400 hover:text-orange-600 text-xs font-bold transition-all">
                      <Pencil size={12} /> {u.edit ?? 'Edit'}
                    </button>
                  )}
                  {canDelete && (
                    <button onClick={() => handleDelete(p.id)}
                      data-testid={`seller-delete-product-${p.id}`}
                      className={`flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-xs font-bold transition-all ${
                        confirmDelete === p.id
                          ? 'bg-red-500 text-white hover:bg-red-600'
                          : 'bg-zinc-100 dark:bg-zinc-800 hover:bg-red-100 dark:hover:bg-red-900/30 text-zinc-600 dark:text-zinc-400 hover:text-red-600'
                      }`}>
                      <Trash2 size={12} />
                      {confirmDelete === p.id ? (u.delete_confirm_pay_warn ?? 'Confirm delete? (Re-upload requires payment)') : (u.delete ?? 'Delete')}
                    </button>
                  )}
                  {confirmDelete === p.id && (
                    <button onClick={() => setConfirmDelete(null)}
                      className="px-3 py-1.5 rounded-lg text-xs font-bold text-zinc-400 hover:text-zinc-600 transition-colors">
                      {(t as any).referral?.cancel ?? 'Cancel'}
                    </button>
                  )}
                </div>
              </div>
            );
          })}
        </div>
      )}

      {showCreate && (
        <Modal
          title={isRentMode ? (u.new_listing_rent_title ?? 'Add New Rental Property / Asset') : isBothMode ? (u.create_new_listing ?? 'Add New Listing') : (u.add_new_product ?? 'Add New Product')}
          onClose={() => { setShowCreate(false); setIntentCondition(undefined); }}
        >
          <ProductForm
            listingType={isRentMode ? 'rent' : 'sale'}
            initialCondition={intentCondition}
            onSuccess={() => {
              setShowCreate(false);
              setIntentCondition(undefined);
              // If opened via ?new=1 intent (from dashboard/sell page), go to dashboard after success
              if (searchParams.get('new') === '1') {
                router.push('/seller/dashboard');
              } else {
                load();
              }
            }}
          />
        </Modal>
      )}
      {editing && (
        <Modal
          title={editing?.listing_type === 'rent' ? "Edit Rental Property" : "Edit Product"}
          onClose={() => setEditing(null)}
        >
          <ProductForm product={editing} onSuccess={() => { setEditing(null); load(); }} />
        </Modal>
      )}
    </div>
  );
}

export default function SellerProductsPage() {
  return (
    <Suspense fallback={<div className="flex items-center justify-center h-64"><Spinner /></div>}>
      <SellerProductsContent />
    </Suspense>
  );
}
