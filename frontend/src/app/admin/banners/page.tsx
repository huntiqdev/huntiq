'use client';

/**
 * Admin › Hero Banners
 * ─────────────────────
 * Full CRUD for hero_banners table (GET/POST/PUT/DELETE /api/admin/banners).
 * Admin can:
 *   • Add image or video banners for 'buyer' or 'seller' home-page slots
 *   • Set title, subtitle, link URL, promotion overlay text
 *   • Toggle active / inactive
 *   • Set sort order (lower = shown first)
 *   • Schedule start/end dates
 * Changes are reflected on the home page immediately on next page load.
 */

import { useEffect, useState } from 'react';
import { useAuth } from '@/context/AuthContext';
import { api } from '@/lib/api';
import {
  Image as ImageIcon, Video, Plus, Pencil, Trash2,
  Eye, EyeOff, RefreshCw, Save, X, CheckCircle2, AlertCircle,
  ArrowUp, ArrowDown, ExternalLink,
} from 'lucide-react';

// ── Types ─────────────────────────────────────────────────────────────────────

interface Banner {
  id: number;
  banner_type: 'buyer' | 'seller';
  media_type: 'image' | 'video';
  media_url: string;
  title: string;
  subtitle: string;
  link_url: string;
  promotion_text: string;
  is_active: boolean;
  sort_order: number;
  starts_at?: string;
  ends_at?: string;
  created_at: string;
  updated_at: string;
}

const EMPTY_FORM: Omit<Banner, 'id' | 'created_at' | 'updated_at'> = {
  banner_type: 'seller',
  media_type: 'image',
  media_url: '',
  title: '',
  subtitle: '',
  link_url: '',
  promotion_text: '',
  is_active: true,
  sort_order: 0,
  starts_at: '',
  ends_at: '',
};

// ── Component ─────────────────────────────────────────────────────────────────

export default function AdminBannersPage() {
  const { user } = useAuth();
  const token = user?.token;

  const [banners,   setBanners]   = useState<Banner[]>([]);
  const [loading,   setLoading]   = useState(true);
  const [saving,    setSaving]    = useState(false);
  const [deleting,  setDeleting]  = useState<number | null>(null);
  const [error,     setError]     = useState('');
  const [success,   setSuccess]   = useState('');

  // Form state — null = closed
  const [form,      setForm]      = useState<Omit<Banner, 'id' | 'created_at' | 'updated_at'> | null>(null);
  const [editingId, setEditingId] = useState<number | null>(null);

  // Filter
  const [typeFilter, setTypeFilter] = useState<'all' | 'buyer' | 'seller'>('all');

  const load = async () => {
    if (!token) return;
    setLoading(true);
    setError('');
    try {
      const data = await api.adminGetBanners(token);
      setBanners(Array.isArray(data) ? (data as Banner[]) : []);
    } catch (e: any) {
      setError(e?.message ?? 'Failed to load banners');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => { void load(); }, [token]); // eslint-disable-line react-hooks/exhaustive-deps

  const openCreate = () => {
    setEditingId(null);
    setForm({ ...EMPTY_FORM });
    setError('');
    setSuccess('');
  };

  const openEdit = (b: Banner) => {
    setEditingId(b.id);
    const toLocalInput = (v?: string) => {
      if (!v) return '';
      const d = new Date(v);
      return isNaN(d.getTime()) ? '' :
        `${d.getFullYear()}-${String(d.getMonth()+1).padStart(2,'0')}-${String(d.getDate()).padStart(2,'0')}T${String(d.getHours()).padStart(2,'0')}:${String(d.getMinutes()).padStart(2,'0')}`;
    };
    setForm({
      banner_type:    b.banner_type,
      media_type:     b.media_type,
      media_url:      b.media_url,
      title:          b.title,
      subtitle:       b.subtitle,
      link_url:       b.link_url,
      promotion_text: b.promotion_text,
      is_active:      b.is_active,
      sort_order:      b.sort_order,
      starts_at:      toLocalInput(b.starts_at),
      ends_at:        toLocalInput(b.ends_at),
    });
    setError('');
    setSuccess('');
  };

  const closeForm = () => {
    setForm(null);
    setEditingId(null);
  };

  const handleSave = async () => {
    if (!token || !form) return;
    if (!form.media_url.trim()) { setError('Media URL is required.'); return; }
    setSaving(true);
    setError('');
    setSuccess('');
    try {
      const toISO = (v: string | undefined | null) => {
        if (!v) return null;
        const d = new Date(v);
        return isNaN(d.getTime()) ? null : d.toISOString();
      };
      const payload = {
        ...form,
        starts_at: toISO(form.starts_at),
        ends_at:   toISO(form.ends_at),
      };
      if (editingId !== null) {
        await api.adminUpdateBanner(editingId, payload, token);
        setSuccess('Banner updated.');
      } else {
        await api.adminCreateBanner(payload, token);
        setSuccess('Banner created.');
      }
      closeForm();
      await load();
    } catch (e: any) {
      setError(e?.message ?? 'Save failed.');
    } finally {
      setSaving(false);
    }
  };

  const handleDelete = async (id: number) => {
    if (!token) return;
    if (!confirm('Delete this banner permanently?')) return;
    setDeleting(id);
    setError('');
    try {
      await api.adminDeleteBanner(id, token);
      setBanners(prev => prev.filter(b => b.id !== id));
      setSuccess('Banner deleted.');
    } catch (e: any) {
      setError(e?.message ?? 'Delete failed.');
    } finally {
      setDeleting(null);
    }
  };

  const handleToggle = async (b: Banner) => {
    if (!token) return;
    try {
      await api.adminUpdateBanner(b.id, { ...b, is_active: !b.is_active }, token);
      setBanners(prev => prev.map(x => x.id === b.id ? { ...x, is_active: !x.is_active } : x));
    } catch (e: any) {
      setError(e?.message ?? 'Toggle failed.');
    }
  };

  const setField = <K extends keyof typeof EMPTY_FORM>(k: K, v: (typeof EMPTY_FORM)[K]) =>
    setForm(f => f ? { ...f, [k]: v } : f);

  const displayed = typeFilter === 'all' ? banners : banners.filter(b => b.banner_type === typeFilter);

  // ── Render ─────────────────────────────────────────────────────────────────

  return (
    <div className="p-4 sm:p-6 max-w-5xl mx-auto">

      {/* Header */}
      <div className="flex flex-wrap items-center justify-between gap-3 mb-6">
        <div>
          <h1 className="text-xl sm:text-2xl font-black text-zinc-900 dark:text-white flex items-center gap-2">
            <ImageIcon size={22} className="text-[#1769E0]" /> Hero Banners
          </h1>
          <p className="text-xs text-zinc-500 dark:text-zinc-400 mt-0.5">
            Manage home-page banners. Changes go live immediately on next page load.
          </p>
        </div>
        <div className="flex gap-2">
          <button onClick={() => load()} title="Refresh" className="p-2 rounded-xl border border-zinc-200 dark:border-zinc-700 hover:bg-zinc-100 dark:hover:bg-zinc-800 transition-all">
            <RefreshCw size={15} className={loading ? 'animate-spin' : ''} />
          </button>
          <button
            onClick={openCreate}
            className="inline-flex items-center gap-1.5 px-4 py-2 rounded-xl bg-[#1769E0] hover:bg-[#1055BD] text-white text-xs font-black transition-all"
          >
            <Plus size={14} /> New Banner
          </button>
        </div>
      </div>

      {/* Feedback */}
      {error   && <div className="mb-4 flex items-center gap-2 p-3 rounded-xl bg-red-50 dark:bg-red-950/40 border border-red-200 dark:border-red-800 text-xs text-red-700 dark:text-red-300"><AlertCircle size={14}/>{error}</div>}
      {success && <div className="mb-4 flex items-center gap-2 p-3 rounded-xl bg-emerald-50 dark:bg-emerald-950/40 border border-emerald-200 dark:border-emerald-800 text-xs text-emerald-700 dark:text-emerald-300"><CheckCircle2 size={14}/>{success}</div>}

      {/* Type filter */}
      <div className="flex gap-1.5 mb-4">
        {(['all','seller','buyer'] as const).map(v => (
          <button key={v} onClick={() => setTypeFilter(v)}
            className={`px-3 py-1 rounded-full text-[11px] font-black border transition-all ${typeFilter === v ? 'bg-[#1769E0] text-white border-[#1769E0]' : 'bg-zinc-50 dark:bg-zinc-800 text-zinc-500 border-zinc-200 dark:border-zinc-700'}`}>
            {v === 'all' ? 'All' : v === 'seller' ? '🏪 Seller (home page)' : '🛍️ Buyer'}
          </button>
        ))}
      </div>

      {/* ── Create / Edit Form ── */}
      {form && (
        <div className="mb-6 rounded-2xl border border-blue-200 dark:border-blue-900 bg-blue-50/50 dark:bg-blue-950/20 p-5 space-y-4">
          <div className="flex items-center justify-between">
            <h2 className="font-black text-sm text-zinc-900 dark:text-white">{editingId ? 'Edit Banner' : 'New Banner'}</h2>
            <button onClick={closeForm} className="text-zinc-400 hover:text-red-500 transition-colors"><X size={16}/></button>
          </div>

          <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
            {/* Banner type */}
            <div>
              <label className="text-[11px] font-black uppercase tracking-wider text-zinc-500 block mb-1">Banner Type *</label>
              <select value={form.banner_type} onChange={e => setField('banner_type', e.target.value as 'buyer'|'seller')}
                className="w-full border border-zinc-200 dark:border-zinc-700 rounded-xl px-3 py-2 text-sm bg-white dark:bg-zinc-800 outline-none focus:ring-2 focus:ring-[#1769E0]">
                <option value="seller">🏪 Seller (shown on home page banner)</option>
                <option value="buyer">🛍️ Buyer (secondary buyer slot)</option>
              </select>
            </div>

            {/* Media type */}
            <div>
              <label className="text-[11px] font-black uppercase tracking-wider text-zinc-500 block mb-1">Media Type *</label>
              <div className="flex gap-2">
                {(['image','video'] as const).map(mt => (
                  <button key={mt} type="button" onClick={() => setField('media_type', mt)}
                    className={`flex-1 flex items-center justify-center gap-1.5 py-2 rounded-xl border text-xs font-bold transition-all ${form.media_type===mt ? 'bg-[#1769E0] text-white border-[#1769E0]' : 'bg-white dark:bg-zinc-800 text-zinc-600 border-zinc-200 dark:border-zinc-700'}`}>
                    {mt === 'image' ? <ImageIcon size={13}/> : <Video size={13}/>}
                    {mt === 'image' ? 'Image' : 'Video'}
                  </button>
                ))}
              </div>
            </div>

            {/* Media URL — full width */}
            <div className="sm:col-span-2">
              <label className="text-[11px] font-black uppercase tracking-wider text-zinc-500 block mb-1">
                {form.media_type === 'image' ? 'Image URL *' : 'Video URL *'}
              </label>
              <input value={form.media_url} onChange={e => setField('media_url', e.target.value)}
                placeholder={form.media_type === 'image' ? 'https://…/banner.jpg' : 'https://…/banner.mp4'}
                className="w-full border border-zinc-200 dark:border-zinc-700 rounded-xl px-3 py-2 text-sm bg-white dark:bg-zinc-800 outline-none focus:ring-2 focus:ring-[#1769E0]" />
              {form.media_url && form.media_type === 'image' && (
                <div className="mt-2 relative h-24 w-full rounded-xl overflow-hidden border border-zinc-200 dark:border-zinc-700 bg-zinc-100 dark:bg-zinc-800">
                  {/* eslint-disable-next-line @next/next/no-img-element */}
                  <img src={form.media_url} alt="preview" className="w-full h-full object-cover" onError={e => { (e.currentTarget as HTMLElement).style.opacity = '0.2'; }} />
                  <span className="absolute bottom-1 right-1 text-[9px] bg-black/60 text-white px-1.5 py-0.5 rounded">Preview</span>
                </div>
              )}
            </div>

            {/* Title */}
            <div>
              <label className="text-[11px] font-black uppercase tracking-wider text-zinc-500 block mb-1">Title (overlay, optional)</label>
              <input value={form.title} onChange={e => setField('title', e.target.value)}
                placeholder="e.g. Ramadan Special Deals"
                className="w-full border border-zinc-200 dark:border-zinc-700 rounded-xl px-3 py-2 text-sm bg-white dark:bg-zinc-800 outline-none focus:ring-2 focus:ring-[#1769E0]" />
            </div>

            {/* Subtitle */}
            <div>
              <label className="text-[11px] font-black uppercase tracking-wider text-zinc-500 block mb-1">Subtitle (optional)</label>
              <input value={form.subtitle} onChange={e => setField('subtitle', e.target.value)}
                placeholder="e.g. Up to 50% off selected items"
                className="w-full border border-zinc-200 dark:border-zinc-700 rounded-xl px-3 py-2 text-sm bg-white dark:bg-zinc-800 outline-none focus:ring-2 focus:ring-[#1769E0]" />
            </div>

            {/* Promotion text */}
            <div>
              <label className="text-[11px] font-black uppercase tracking-wider text-zinc-500 block mb-1">Promotion Badge (optional)</label>
              <input value={form.promotion_text} onChange={e => setField('promotion_text', e.target.value)}
                placeholder="e.g. FREE DELIVERY THIS WEEK"
                className="w-full border border-zinc-200 dark:border-zinc-700 rounded-xl px-3 py-2 text-sm bg-white dark:bg-zinc-800 outline-none focus:ring-2 focus:ring-[#1769E0]" />
            </div>

            {/* Link URL */}
            <div>
              <label className="text-[11px] font-black uppercase tracking-wider text-zinc-500 block mb-1">Click-Through URL (optional)</label>
              <input value={form.link_url} onChange={e => setField('link_url', e.target.value)}
                placeholder="/products?category=…"
                className="w-full border border-zinc-200 dark:border-zinc-700 rounded-xl px-3 py-2 text-sm bg-white dark:bg-zinc-800 outline-none focus:ring-2 focus:ring-[#1769E0]" />
            </div>

            {/* Sort order */}
            <div>
              <label className="text-[11px] font-black uppercase tracking-wider text-zinc-500 block mb-1">Sort Order (lower = first)</label>
              <input type="number" value={form.sort_order} onChange={e => setField('sort_order', Number(e.target.value))}
                className="w-full border border-zinc-200 dark:border-zinc-700 rounded-xl px-3 py-2 text-sm bg-white dark:bg-zinc-800 outline-none focus:ring-2 focus:ring-[#1769E0]" />
            </div>

            {/* Active toggle */}
            <div className="flex items-center gap-3 pt-2">
              <button type="button" onClick={() => setField('is_active', !form.is_active)}
                className={`relative w-10 h-5 rounded-full transition-colors ${form.is_active ? 'bg-emerald-500' : 'bg-zinc-300 dark:bg-zinc-600'}`}>
                <span className={`absolute top-0.5 w-4 h-4 rounded-full bg-white shadow transition-all ${form.is_active ? 'left-5' : 'left-0.5'}`} />
              </button>
              <span className="text-xs font-bold text-zinc-700 dark:text-zinc-200">{form.is_active ? 'Active (visible)' : 'Inactive (hidden)'}</span>
            </div>

            {/* Schedule */}
            <div>
              <label className="text-[11px] font-black uppercase tracking-wider text-zinc-500 block mb-1">Start Date (optional)</label>
              <input type="datetime-local" value={form.starts_at ?? ''} onChange={e => setField('starts_at', e.target.value)}
                className="w-full border border-zinc-200 dark:border-zinc-700 rounded-xl px-3 py-2 text-sm bg-white dark:bg-zinc-800 outline-none focus:ring-2 focus:ring-[#1769E0]" />
            </div>
            <div>
              <label className="text-[11px] font-black uppercase tracking-wider text-zinc-500 block mb-1">End Date (optional)</label>
              <input type="datetime-local" value={form.ends_at ?? ''} onChange={e => setField('ends_at', e.target.value)}
                className="w-full border border-zinc-200 dark:border-zinc-700 rounded-xl px-3 py-2 text-sm bg-white dark:bg-zinc-800 outline-none focus:ring-2 focus:ring-[#1769E0]" />
            </div>
          </div>

          <div className="flex gap-2 pt-1">
            <button onClick={handleSave} disabled={saving}
              className="inline-flex items-center gap-1.5 px-5 py-2.5 rounded-xl bg-[#1769E0] hover:bg-[#1055BD] text-white text-xs font-black transition-all disabled:opacity-60">
              <Save size={13}/>{saving ? 'Saving…' : editingId ? 'Save Changes' : 'Create Banner'}
            </button>
            <button onClick={closeForm} className="px-4 py-2.5 rounded-xl border border-zinc-200 dark:border-zinc-700 text-xs font-bold text-zinc-600 dark:text-zinc-300 hover:bg-zinc-100 dark:hover:bg-zinc-800 transition-all">
              Cancel
            </button>
          </div>
        </div>
      )}

      {/* ── Banner List ── */}
      {loading ? (
        <div className="text-center py-16 text-zinc-400"><RefreshCw size={20} className="animate-spin mx-auto mb-2" /><p className="text-sm">Loading banners…</p></div>
      ) : displayed.length === 0 ? (
        <div className="text-center py-16 border-2 border-dashed border-zinc-200 dark:border-zinc-700 rounded-2xl text-zinc-400">
          <ImageIcon size={32} className="mx-auto mb-3 opacity-30" />
          <p className="font-bold text-sm">No banners yet</p>
          <p className="text-xs mt-1">Create a banner to display on the home page.</p>
        </div>
      ) : (
        <div className="space-y-3">
          {displayed.map(b => (
            <div key={b.id} className={`flex gap-3 items-center p-3 rounded-2xl border transition-all ${b.is_active ? 'border-zinc-200 dark:border-zinc-700 bg-white dark:bg-zinc-900' : 'border-zinc-200/60 dark:border-zinc-800 bg-zinc-50 dark:bg-zinc-900/50 opacity-60'}`}>
              {/* Thumbnail */}
              <div className="shrink-0 w-20 h-14 sm:w-28 sm:h-16 rounded-xl overflow-hidden bg-zinc-100 dark:bg-zinc-800 relative">
                {b.media_type === 'image' && b.media_url ? (
                  // eslint-disable-next-line @next/next/no-img-element
                  <img src={b.media_url} alt={b.title} className="w-full h-full object-cover" onError={e => { (e.currentTarget as HTMLElement).style.display = 'none'; }} />
                ) : b.media_type === 'video' ? (
                  <div className="w-full h-full flex items-center justify-center"><Video size={20} className="text-zinc-400"/></div>
                ) : (
                  <div className="w-full h-full flex items-center justify-center"><ImageIcon size={20} className="text-zinc-300"/></div>
                )}
                <span className="absolute top-1 left-1 text-[9px] font-black px-1.5 py-0.5 rounded bg-black/60 text-white uppercase">{b.banner_type}</span>
              </div>

              {/* Info */}
              <div className="flex-1 min-w-0">
                <div className="flex items-center gap-2 flex-wrap">
                  <span className={`text-[9px] font-black uppercase px-2 py-0.5 rounded-full ${b.is_active ? 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/40 dark:text-emerald-300' : 'bg-zinc-200 text-zinc-500 dark:bg-zinc-700 dark:text-zinc-400'}`}>
                    {b.is_active ? '● Active' : '○ Inactive'}
                  </span>
                  <span className="text-[9px] font-bold text-zinc-400">Sort: {b.sort_order}</span>
                  {b.starts_at && <span className="text-[9px] text-zinc-400">From {new Date(b.starts_at).toLocaleDateString()}</span>}
                  {b.ends_at   && <span className="text-[9px] text-zinc-400">Until {new Date(b.ends_at).toLocaleDateString()}</span>}
                </div>
                <p className="font-bold text-sm text-zinc-900 dark:text-white mt-0.5 truncate">
                  {b.title || <span className="text-zinc-400 italic font-normal">No title</span>}
                </p>
                {b.subtitle && <p className="text-xs text-zinc-500 truncate">{b.subtitle}</p>}
                {b.promotion_text && (
                  <span className="inline-block mt-0.5 text-[9px] font-black px-2 py-0.5 rounded-full bg-orange-100 text-orange-700 dark:bg-orange-900/40 dark:text-orange-300">
                    🎁 {b.promotion_text}
                  </span>
                )}
                <p className="text-[10px] text-zinc-400 mt-0.5 truncate">{b.media_url}</p>
              </div>

              {/* Actions */}
              <div className="flex flex-col sm:flex-row gap-1.5 shrink-0">
                <button onClick={() => handleToggle(b)} title={b.is_active ? 'Deactivate' : 'Activate'}
                  className="p-2 rounded-xl border border-zinc-200 dark:border-zinc-700 hover:bg-zinc-100 dark:hover:bg-zinc-800 transition-all">
                  {b.is_active ? <EyeOff size={13}/> : <Eye size={13}/>}
                </button>
                {b.link_url && (
                  <a href={b.link_url} target="_blank" rel="noopener noreferrer" title="Preview link"
                    className="p-2 rounded-xl border border-zinc-200 dark:border-zinc-700 hover:bg-zinc-100 dark:hover:bg-zinc-800 transition-all">
                    <ExternalLink size={13}/>
                  </a>
                )}
                <button onClick={() => openEdit(b)} title="Edit"
                  className="p-2 rounded-xl border border-zinc-200 dark:border-zinc-700 hover:bg-blue-50 dark:hover:bg-blue-950/40 hover:border-blue-300 transition-all">
                  <Pencil size={13}/>
                </button>
                <button onClick={() => handleDelete(b.id)} disabled={deleting === b.id} title="Delete"
                  className="p-2 rounded-xl border border-zinc-200 dark:border-zinc-700 hover:bg-red-50 dark:hover:bg-red-950/40 hover:border-red-300 hover:text-red-600 transition-all disabled:opacity-50">
                  <Trash2 size={13}/>
                </button>
              </div>
            </div>
          ))}
        </div>
      )}

      <p className="mt-6 text-[11px] text-zinc-400 text-center">
        Changes are live immediately. Max active banners per type is controlled in Platform Settings → <code className="font-mono bg-zinc-100 dark:bg-zinc-800 px-1 rounded">max_banners_seller</code> / <code className="font-mono bg-zinc-100 dark:bg-zinc-800 px-1 rounded">max_banners_buyer</code>.
      </p>
    </div>
  );
}
