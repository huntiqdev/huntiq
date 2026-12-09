'use client';

import { useEffect, useState } from 'react';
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

export function HomeDiscovery() {
  const { t, locale } = useLocale();
  const ui = (t as any).ui ?? {};
  const router = useRouter();
  const [query, setQuery] = useState('');
  const [location, setLocation] = useState<LocationValue>({});
  const [listingType, setListingType] = useState<'all' | 'sale' | 'rent' | 'announce'>('all');
  const [categoryOptions, setCategoryOptions] = useState<CategoryOption[]>([]);
  const [selectedCategory, setSelectedCategory] = useState<CategoryOption | null>(null);
  const [error, setError] = useState('');

  useEffect(() => {
    const term = query.trim();
    if (term.length < 2 || selectedCategory) {
      return;
    }
    let active = true;
    const timer = setTimeout(() => {
      api.searchCategories(term, locale, 8)
        .then((items: CategoryOption[]) => {
          if (active) setCategoryOptions(Array.isArray(items) ? items : []);
        })
        .catch(() => {
          if (active) setCategoryOptions([]);
        });
    }, 220);
    return () => {
      active = false;
      clearTimeout(timer);
    };
  }, [query, locale, selectedCategory]);

  const categoryName = (item: CategoryOption) => {
    const key = locale === 'or' ? 'om' : locale;
    const localized = item[`name_${key}` as keyof CategoryOption];
    return typeof localized === 'string' && localized ? localized : item.name ?? item.name_en ?? item.slug;
  };

  const submit = (event: React.FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    setError('');
    try {
      router.push(buildDiscoverySearchURL({
        query,
        location,
        categoryId: selectedCategory?.id,
        listingType,
      }));
    } catch {
      setError(ui.home_discovery_location_required ?? 'Choose a location and enter what you need.');
    }
  };

  return (
    <section className="w-full rounded-3xl border border-blue-200/70 dark:border-blue-900/60 bg-white dark:bg-zinc-900 shadow-lg p-4 sm:p-6 lg:p-7" aria-labelledby="home-discovery-title">
      <div className="max-w-3xl">
        <div className="flex items-center gap-2 text-[#1769E0] dark:text-[#38A5FF]">
          <MapPin size={17} />
          <span className="text-[11px] font-black uppercase tracking-[0.16em]">{ui.home_discovery_eyebrow ?? 'Local discovery'}</span>
        </div>
        <h2 id="home-discovery-title" className="mt-2 text-xl sm:text-2xl font-black text-zinc-900 dark:text-white">
          {ui.home_discovery_title ?? 'What do you need, and where?'}
        </h2>
        <p className="mt-1 text-sm text-zinc-500 dark:text-zinc-400">
          {ui.home_discovery_description ?? 'Choose a place first. We will show available listings and opportunities there.'}
        </p>
      </div>

      <form onSubmit={submit} className="mt-5 grid grid-cols-1 lg:grid-cols-[minmax(0,1fr)_minmax(280px,0.9fr)] gap-4">
        <div className="space-y-3 order-2 lg:order-2">
          <label className="block text-xs font-black text-zinc-600 dark:text-zinc-300" htmlFor="home-discovery-query">
            {ui.home_discovery_need_label ?? 'What are you looking for?'}
          </label>
          <div className="relative">
            <Search size={16} className="absolute left-3 top-3.5 text-zinc-400" />
            <input
              id="home-discovery-query"
              value={query}
              onChange={(event) => {
                setQuery(event.target.value);
                setSelectedCategory(null);
                setCategoryOptions([]);
                setError('');
              }}
              placeholder={ui.home_discovery_need_placeholder ?? 'Try a product, service, job, property, or opportunity'}
              className="w-full min-h-12 rounded-xl border border-zinc-200 dark:border-zinc-700 bg-zinc-50 dark:bg-zinc-800 pl-10 pr-10 text-base sm:text-sm outline-none focus:ring-2 focus:ring-[#1769E0]"
            />
            {query && (
              <button type="button" aria-label={ui.clear_search ?? 'Clear search'} onClick={() => { setQuery(''); setSelectedCategory(null); setCategoryOptions([]); }} className="absolute right-3 top-3.5 text-zinc-400 hover:text-zinc-700">
                <X size={15} />
              </button>
            )}
            {categoryOptions.length > 0 && !selectedCategory && (
              <div className="absolute z-40 mt-1 max-h-64 w-full overflow-y-auto rounded-xl border border-zinc-200 dark:border-zinc-700 bg-white dark:bg-zinc-900 shadow-xl">
                {categoryOptions.map((item) => {
                  const systemCode = item.classification_system_code ?? item.system_code ?? '';
                  const system = CLASSIFICATION_SYSTEMS.find((entry) => entry.code === systemCode);
                  return (
                    <button key={`${systemCode}-${item.id}`} type="button" onClick={() => { setSelectedCategory(item); setCategoryOptions([]); setError(''); }} className="flex w-full items-center justify-between gap-3 border-b border-zinc-100 px-3 py-2.5 text-left last:border-0 hover:bg-blue-50 dark:border-zinc-800 dark:hover:bg-zinc-800">
                      <span className="min-w-0 truncate text-sm font-semibold text-zinc-800 dark:text-zinc-100">{categoryName(item)}</span>
                      <span className="shrink-0 rounded-full bg-zinc-100 px-2 py-1 text-[10px] font-bold text-zinc-500 dark:bg-zinc-800 dark:text-zinc-300">
                        {system ? `${system.icon} ${getClassificationSystemName(systemCode, locale)}` : ui.home_discovery_category ?? 'Category'}
                      </span>
                    </button>
                  );
                })}
              </div>
            )}
          </div>
          {selectedCategory && (
            <div className="flex items-center justify-between gap-2 rounded-xl border border-blue-200 bg-blue-50 px-3 py-2 dark:border-blue-900 dark:bg-blue-950/30">
              <div className="min-w-0">
                <p className="truncate text-sm font-bold text-blue-900 dark:text-blue-100">{categoryName(selectedCategory)}</p>
                <p className="text-[10px] text-blue-700 dark:text-blue-300">
                  {getClassificationSystemName(selectedCategory.classification_system_code ?? selectedCategory.system_code ?? '', locale)}
                </p>
              </div>
              <button type="button" onClick={() => setSelectedCategory(null)} aria-label={ui.home_discovery_remove_category ?? 'Remove category'} className="shrink-0 rounded-lg p-1 text-blue-700 hover:bg-blue-100 dark:text-blue-200 dark:hover:bg-blue-900">
                <X size={14} />
              </button>
            </div>
          )}
          <label className="block text-xs font-black text-zinc-600 dark:text-zinc-300" htmlFor="home-discovery-kind">
            {ui.home_discovery_kind_label ?? 'Type of listing'}
          </label>
          <select id="home-discovery-kind" value={listingType} onChange={(event) => setListingType(event.target.value as typeof listingType)} className="w-full min-h-11 rounded-xl border border-zinc-200 bg-white px-3 text-sm dark:border-zinc-700 dark:bg-zinc-800">
            <option value="all">{ui.home_discovery_all_kinds ?? 'All announcements'}</option>
            <option value="sale">{ui.mode_sale ?? 'For sale'}</option>
            <option value="rent">{ui.mode_rent ?? 'For rent'}</option>
            <option value="announce">{ui.home_discovery_opportunities ?? 'Services and opportunities'}</option>
          </select>
        </div>

        <div className="space-y-3 order-1 lg:order-1">
          <label className="block text-xs font-black text-zinc-600 dark:text-zinc-300">
            {ui.home_discovery_location_label ?? 'Where should we look?'}
          </label>
          <LocationSelector onChange={setLocation} showPrecise={false} showCoords={false} enableGpsAutofill />
          {error && <p role="alert" className="text-xs font-semibold text-red-600 dark:text-red-400">{error}</p>}
        </div>
        <div className="order-3 lg:col-span-2">
          <button type="submit" className="inline-flex min-h-12 w-full items-center justify-center gap-2 rounded-xl bg-[#1769E0] px-5 text-sm font-black text-white shadow-md transition hover:bg-[#1055BD] focus:outline-none focus:ring-2 focus:ring-blue-400 focus:ring-offset-2">
            {ui.home_discovery_submit ?? 'Show available listings here'} <ArrowRight size={16} />
          </button>
          <p className="mt-2 text-[11px] leading-relaxed text-zinc-500 dark:text-zinc-400">
            {ui.home_discovery_privacy_note ?? 'Your location filters results only; HUNTIQ does not verify private agreements.'}
          </p>
        </div>
      </form>
    </section>
  );
}
