'use client';

import { useState, useEffect, useCallback } from 'react';
import { api } from '@/lib/api';
import { useLocale } from '@/hooks/useLocale';
import { Search, X, Layers, ChevronLeft, ChevronRight, Check } from 'lucide-react';

export interface CatalogItem {
  id: number;
  parent_id?: number | null;
  name_en: string;
  name_am?: string;
  name_om?: string;
  name_ti?: string;
  slug: string;
  level: number;
  path?: string;
  is_leaf?: boolean;
}

interface Props {
  open: boolean;
  onClose: () => void;
  onSelect: (cat: CatalogItem) => void;
  selectedId?: number | null;
}

const LETTERS = ['#', ...'ABCDEFGHIJKLMNOPQRSTUVWXYZ'.split('')];

export function CategoryCatalogModal({ open, onClose, onSelect, selectedId }: Props) {
  const { locale } = useLocale();
  const [query, setQuery] = useState('');
  const [debouncedQuery, setDebouncedQuery] = useState('');
  const [letter, setLetter] = useState('');
  const [leafOnly, setLeafOnly] = useState(false);
  const [page, setPage] = useState(1);
  const [loading, setLoading] = useState(false);
  const [items, setItems] = useState<CatalogItem[]>([]);
  const [total, setTotal] = useState(0);
  const [totalPages, setTotalPages] = useState(1);
  const [error, setError] = useState('');

  useEffect(() => {
    const t = setTimeout(() => {
      setDebouncedQuery(query.trim());
      setPage(1);
    }, 250);
    return () => clearTimeout(t);
  }, [query]);

  const loadCatalog = useCallback(async () => {
    if (!open) return;
    setLoading(true);
    setError('');
    try {
      const res = await api.browseCategoryCatalog({
        q: debouncedQuery || undefined,
        letter: letter && letter !== '#' ? letter : undefined,
        lang: locale,
        page,
        limit: 24,
        leafOnly,
      });
      setItems(res?.items ?? []);
      setTotal(res?.total ?? 0);
      setTotalPages(Math.max(1, res?.total_pages ?? 1));
    } catch (e: any) {
      setError(e?.message || 'Failed to load category catalog');
    } finally {
      setLoading(false);
    }
  }, [open, debouncedQuery, letter, locale, page, leafOnly]);

  useEffect(() => {
    loadCatalog();
  }, [loadCatalog]);

  if (!open) return null;

  const localizedName = (item: CatalogItem) => {
    if (locale === 'am' && item.name_am) return item.name_am;
    if (locale === 'om' && item.name_om) return item.name_om;
    if (locale === 'ti' && item.name_ti) return item.name_ti;
    return item.name_en;
  };

  return (
    <div className="fixed inset-0 z-50 flex items-end sm:items-center justify-center p-0 sm:p-4">
      <div className="absolute inset-0 bg-black/60 backdrop-blur-sm" onClick={onClose} />
      <div className="relative z-10 w-full sm:max-w-3xl hq-surface-raised rounded-t-3xl sm:rounded-3xl shadow-2xl max-h-[88dvh] flex flex-col overflow-hidden">
        {/* Header */}
        <div className="p-4 sm:p-5 border-b border-zinc-100 dark:border-zinc-800 flex items-center justify-between gap-3">
          <div className="flex items-center gap-2.5 min-w-0">
            <div className="w-9 h-9 rounded-xl bg-[#1769E0]/10 text-[#1769E0] flex items-center justify-center shrink-0">
              <Layers size={18} />
            </div>
            <div className="min-w-0">
              <h3 className="font-bold text-sm sm:text-base text-zinc-900 dark:text-white truncate">
                Full Marketplace Taxonomy Catalog
              </h3>
              <p className="text-[11px] text-zinc-500 dark:text-zinc-400">
                {total.toLocaleString()} matching categories · Server-paginated A–Z directory
              </p>
            </div>
          </div>
          <button
            type="button"
            onClick={onClose}
            className="p-2 rounded-xl hover:bg-zinc-100 dark:hover:bg-zinc-800 text-zinc-500 transition-colors cursor-pointer"
            aria-label="Close catalog"
          >
            <X size={18} />
          </button>
        </div>

        {/* Search & Filters */}
        <div className="p-3 sm:p-4 border-b border-zinc-100 dark:border-zinc-800 space-y-3 bg-zinc-50/70 dark:bg-zinc-950/40">
          <div className="flex flex-col sm:flex-row gap-2">
            <div className="relative flex-1">
              <Search size={15} className="absolute left-3 top-1/2 -translate-y-1/2 text-zinc-400" />
              <input
                type="text"
                value={query}
                onChange={e => setQuery(e.target.value)}
                placeholder="Search any category in English, አማርኛ, Afaan Oromo, ትግርኛ..."
                className="hq-input pl-9 pr-3 py-2 text-base sm:text-sm"
              />
            </div>
            <button
              type="button"
              onClick={() => {
                setLeafOnly(v => !v);
                setPage(1);
              }}
              className={`px-3 py-2 rounded-xl text-xs font-semibold border transition-colors cursor-pointer whitespace-nowrap ${leafOnly
                ? 'border-[#1769E0] bg-[#1769E0]/10 text-[#1769E0]'
                : 'border-zinc-200 dark:border-zinc-700 bg-white dark:bg-zinc-900 text-zinc-600 dark:text-zinc-300'
                }`}
            >
              {leafOnly ? 'Specific Leaf Only ✓' : 'All Levels'}
            </button>
          </div>

          {/* A-Z Ribbon */}
          <div className="flex gap-1 overflow-x-auto pb-1 no-scrollbar">
            {LETTERS.map(l => {
              const active = (l === '#' && !letter) || letter === l;
              return (
                <button
                  key={l}
                  type="button"
                  onClick={() => {
                    setLetter(l === '#' ? '' : l);
                    setPage(1);
                  }}
                  className={`px-2 py-1 rounded-lg text-[11px] font-bold shrink-0 transition-colors cursor-pointer ${active
                    ? 'bg-[#1769E0] text-white'
                    : 'bg-white dark:bg-zinc-800 text-zinc-600 dark:text-zinc-300 border border-zinc-200 dark:border-zinc-700 hover:border-[#1769E0]'
                    }`}
                >
                  {l === '#' ? 'All' : l}
                </button>
              );
            })}
          </div>
        </div>

        {/* Results Grid */}
        <div className="flex-1 overflow-y-auto p-3 sm:p-4">
          {error && (
            <p className="text-xs text-red-500 bg-red-50 dark:bg-red-900/20 p-3 rounded-xl mb-3">{error}</p>
          )}
          {loading ? (
            <div className="grid grid-cols-1 sm:grid-cols-2 gap-2">
              {Array.from({ length: 8 }).map((_, idx) => (
                <div key={idx} className="h-14 rounded-xl bg-zinc-100 dark:bg-zinc-800 animate-pulse" />
              ))}
            </div>
          ) : items.length === 0 ? (
            <div className="text-center py-12 text-xs text-zinc-500">
              No matching categories found. Try clearing your letter filter or searching another term.
            </div>
          ) : (
            <div className="grid grid-cols-1 sm:grid-cols-2 gap-2">
              {items.map(item => {
                const isSelected = selectedId === item.id;
                const display = localizedName(item);
                return (
                  <button
                    key={item.id}
                    type="button"
                    onClick={() => {
                      onSelect(item);
                      onClose();
                    }}
                    className={`p-3 rounded-xl border text-left transition-all flex items-start justify-between gap-2 cursor-pointer ${isSelected
                      ? 'border-[#1769E0] bg-[#1769E0]/10'
                      : 'border-zinc-200 dark:border-zinc-800 hover:border-[#1769E0] hover:bg-zinc-50 dark:hover:bg-zinc-800/60'
                      }`}
                  >
                    <div className="min-w-0">
                      <p className="text-xs sm:text-sm font-bold text-zinc-900 dark:text-zinc-100 truncate">
                        {display}
                      </p>
                      {display !== item.name_en && (
                        <p className="text-[11px] text-zinc-500 truncate">{item.name_en}</p>
                      )}
                      <div className="flex items-center gap-1.5 mt-1 text-[10px] text-zinc-400">
                        <span>Level {item.level}</span>
                        <span>·</span>
                        <span className="truncate">{item.slug}</span>
                        {item.is_leaf && (
                          <span className="px-1.5 py-0.2 rounded bg-emerald-500/10 text-emerald-600 dark:text-emerald-400 font-semibold">
                            Leaf
                          </span>
                        )}
                      </div>
                    </div>
                    {isSelected && <Check size={16} className="text-[#1769E0] shrink-0 mt-0.5" />}
                  </button>
                );
              })}
            </div>
          )}
        </div>

        {/* Pagination Footer */}
        <div className="p-3 sm:p-4 border-t border-zinc-100 dark:border-zinc-800 flex items-center justify-between gap-2 bg-white dark:bg-zinc-900">
          <span className="text-xs text-zinc-500">
            Page <strong>{page}</strong> of <strong>{totalPages.toLocaleString()}</strong>
          </span>
          <div className="flex items-center gap-2">
            <button
              type="button"
              disabled={page <= 1 || loading}
              onClick={() => setPage(p => Math.max(1, p - 1))}
              className="px-3 py-1.5 rounded-xl border border-zinc-200 dark:border-zinc-700 text-xs font-semibold flex items-center gap-1 disabled:opacity-40 cursor-pointer"
            >
              <ChevronLeft size={14} /> Prev
            </button>
            <button
              type="button"
              disabled={page >= totalPages || loading}
              onClick={() => setPage(p => Math.min(totalPages, p + 1))}
              className="px-3 py-1.5 rounded-xl border border-zinc-200 dark:border-zinc-700 text-xs font-semibold flex items-center gap-1 disabled:opacity-40 cursor-pointer"
            >
              Next <ChevronRight size={14} />
            </button>
          </div>
        </div>
      </div>
    </div>
  );
}
