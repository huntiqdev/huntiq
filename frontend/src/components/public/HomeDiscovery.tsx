'use client';

import { useEffect, useState, useCallback } from 'react';
import { useRouter } from 'next/navigation';
import { ArrowRight, MapPin, Search, X } from 'lucide-react';
import { LocationSelector, type LocationValue } from '@/components/location/LocationSelector';
import { useLocale } from '@/hooks/useLocale';
import { api } from '@/lib/api';
import { CLASSIFICATION_SYSTEMS, getClassificationSystemName } from '@/lib/classificationSystems';
import { buildDiscoverySearchURL } from '@/lib/discovery-search.mjs';

type CategoryOption = {
  id: number;
  slug: string;
  name?: string;
  name_en?: string;
  name_am?: string;
  name_om?: string;
  name_ti?: string;
  classification_system_code?: string;
  system_code?: string;
};

const LISTING_TYPES = [
  { value: 'all',      labelKey: 'home_discovery_all_kinds',     fallback: 'All'          },
  { value: 'sale',     labelKey: 'mode_sale',                    fallback: 'For Sale'     },
  { value: 'rent',     labelKey: 'mode_rent',                    fallback: 'For Rent'     },
  { value: 'announce', labelKey: 'home_discovery_opportunities', fallback: 'Services'     },
] as const;

export function HomeDiscovery() {
  const { t, locale } = useLocale();
  const ui = (t as any).ui ?? {};
  const router = useRouter();

  const [query,            setQuery]            = useState('');
  const [location,         setLocation]         = useState<LocationValue>({});
  const [listingType,      setListingType]      = useState<'all' | 'sale' | 'rent' | 'announce'>('all');
  const [categoryOptions,  setCategoryOptions]  = useState<CategoryOption[]>([]);
  const [selectedCategory, setSelectedCategory] = useState<CategoryOption | null>(null);
  const [error,            setError]            = useState('');

  useEffect(() => {
    const term = query.trim();
    if (term.length < 2 || selectedCategory) return;
    let active = true;
    const timer = setTimeout(() => {
      api.searchCategories(term, locale, 8)
        .then((items: CategoryOption[]) => { if (active) setCategoryOptions(Array.isArray(items) ? items : []); })
        .catch(() => { if (active) setCategoryOptions([]); });
    }, 220);
    return () => { active = false; clearTimeout(timer); };
  }, [query, locale, selectedCategory]);

  const categoryName = (item: CategoryOption) => {
    const key = locale === 'or' ? 'om' : locale;
    const loc = item[`name_${key}` as keyof CategoryOption];
    return typeof loc === 'string' && loc ? loc : item.name ?? item.name_en ?? item.slug;
  };

  const submit = (e: React.FormEvent) => {
    e.preventDefault();
    setError('');
    try {
      router.push(buildDiscoverySearchURL({ query, location, categoryId: selectedCategory?.id, listingType }));
    } catch {
      setError(ui.home_discovery_location_required ?? 'Choose a location first.');
    }
  };

  const handleLocationChange = useCallback((v: LocationValue) => {
    setLocation(v);
    setError('');
  }, []);

  return (
    <section className="w-full" aria-label={ui.home_discovery_eyebrow ?? 'Local discovery'}>
      <form onSubmit={submit} className="rounded-2xl border border-blue-200/70 dark:border-blue-900/60 bg-white dark:bg-zinc-900 shadow-md p-4 space-y-3">

        {/* Location */}
        <div>
          <p className="text-[11px] font-black uppercase tracking-widest text-[#1769E0] dark:text-[#38A5FF] flex items-center gap-1.5 mb-2">
            <MapPin size={13} /> {ui.home_discovery_location_label ?? 'Where?'}
          </p>
          <LocationSelector
            onChange={handleLocationChange}
            showPrecise={false}
            showCoords={false}
            enableGpsAutofill
          />
        </div>

        {/* What to look for — optional keyword */}
        <div className="relative">
          <Search size={15} className="absolute left-3 top-1/2 -translate-y-1/2 text-zinc-400 pointer-events-none" />
          <input
            value={query}
            onChange={e => { setQuery(e.target.value); setSelectedCategory(null); setCategoryOptions([]); setError(''); }}
            placeholder={ui.home_discovery_need_placeholder ?? 'What? (optional — product, service, job…)'}
            className="w-full min-h-11 rounded-xl border border-zinc-200 dark:border-zinc-700 bg-zinc-50 dark:bg-zinc-800 pl-10 pr-9 text-sm outline-none focus:ring-2 focus:ring-[#1769E0] transition-all"
          />
          {query && (
            <button type="button" onClick={() => { setQuery(''); setSelectedCategory(null); setCategoryOptions([]); }} className="absolute right-3 top-1/2 -translate-y-1/2 text-zinc-400 hover:text-zinc-600">
              <X size={14} />
            </button>
          )}
          {/* Category autocomplete */}
          {categoryOptions.length > 0 && !selectedCategory && (
            <div className="absolute z-40 mt-1 max-h-56 w-full overflow-y-auto rounded-xl border border-zinc-200 dark:border-zinc-700 bg-white dark:bg-zinc-900 shadow-xl">
              {categoryOptions.map(item => {
                const systemCode = item.classification_system_code ?? item.system_code ?? '';
                const system = CLASSIFICATION_SYSTEMS.find(e => e.code === systemCode);
                return (
                  <button key={`${systemCode}-${item.id}`} type="button"
                    onClick={() => { setSelectedCategory(item); setCategoryOptions([]); setError(''); }}
                    className="flex w-full items-center justify-between gap-3 border-b border-zinc-100 dark:border-zinc-800 px-3 py-2.5 text-left last:border-0 hover:bg-blue-50 dark:hover:bg-zinc-800">
                    <span className="min-w-0 truncate text-sm font-semibold">{categoryName(item)}</span>
                    <span className="shrink-0 rounded-full bg-zinc-100 dark:bg-zinc-800 px-2 py-0.5 text-[10px] font-bold text-zinc-500 dark:text-zinc-300">
                      {system ? `${system.icon} ${getClassificationSystemName(systemCode, locale)}` : ui.home_discovery_category ?? 'Category'}
                    </span>
                  </button>
                );
              })}
            </div>
          )}
        </div>

        {/* Selected category tag */}
        {selectedCategory && (
          <div className="flex items-center justify-between gap-2 rounded-xl border border-blue-200 dark:border-blue-900 bg-blue-50 dark:bg-blue-950/30 px-3 py-2">
            <p className="truncate text-sm font-bold text-blue-900 dark:text-blue-100">{categoryName(selectedCategory)}</p>
            <button type="button" onClick={() => setSelectedCategory(null)} className="shrink-0 text-blue-500 hover:text-red-500">
              <X size={14} />
            </button>
          </div>
        )}

        {/* Listing type pills */}
        <div className="flex flex-wrap gap-1.5">
          {LISTING_TYPES.map(({ value, labelKey, fallback }) => (
            <button
              key={value}
              type="button"
              onClick={() => setListingType(value as typeof listingType)}
              className={`text-[11px] font-black px-3 py-1 rounded-full border transition-all ${
                listingType === value
                  ? 'bg-[#1769E0] text-white border-[#1769E0]'
                  : 'bg-zinc-50 dark:bg-zinc-800 text-zinc-600 dark:text-zinc-300 border-zinc-200 dark:border-zinc-700 hover:border-[#1769E0]/50'
              }`}
            >
              {ui[labelKey] ?? fallback}
            </button>
          ))}
        </div>

        {error && <p role="alert" className="text-xs font-semibold text-red-600 dark:text-red-400">{error}</p>}

        {/* Single submit button */}
        <button
          type="submit"
          className="w-full flex items-center justify-center gap-2 min-h-11 rounded-xl bg-[#1769E0] hover:bg-[#1055BD] active:bg-[#0d44a0] text-white text-sm font-black shadow-md transition-all focus:outline-none focus:ring-2 focus:ring-blue-400 focus:ring-offset-2"
        >
          {ui.home_discovery_submit ?? 'Show listings'} <ArrowRight size={15} />
        </button>

      </form>
    </section>
  );
}
