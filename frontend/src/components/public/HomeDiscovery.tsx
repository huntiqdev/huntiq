'use client';

import { useEffect, useState } from 'react';
import { useRouter } from 'next/navigation';
import { ArrowRight, MapPin, Search, X, ChevronDown } from 'lucide-react';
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
  { value: 'all',      labelKey: 'home_discovery_all_kinds',   fallback: 'All types'                  },
  { value: 'sale',     labelKey: 'mode_sale',                  fallback: 'For Sale'                   },
  { value: 'rent',     labelKey: 'mode_rent',                  fallback: 'For Rent'                   },
  { value: 'announce', labelKey: 'home_discovery_opportunities', fallback: 'Services & Opportunities' },
] as const;

export function HomeDiscovery() {
  const { t, locale } = useLocale();
  const ui = (t as any).ui ?? {};
  const router = useRouter();

  const [query, setQuery]           = useState('');
  const [location, setLocation]     = useState<LocationValue>({});
  const [listingType, setListingType] = useState<'all' | 'sale' | 'rent' | 'announce'>('all');
  const [categoryOptions, setCategoryOptions] = useState<CategoryOption[]>([]);
  const [selectedCategory, setSelectedCategory] = useState<CategoryOption | null>(null);
  const [error, setError] = useState('');
  const [step, setStep] = useState<1 | 2>(1); // 1 = location, 2 = what + type

  const hasLocation = !!(location.region || location.location_hierarchy_id);

  // Auto-advance to step 2 when location is set
  useEffect(() => {
    if (hasLocation && step === 1) setStep(2);
  }, [hasLocation, step]);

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
    const localized = item[`name_${key}` as keyof CategoryOption];
    return typeof localized === 'string' && localized ? localized : item.name ?? item.name_en ?? item.slug;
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

  return (
    <section
      className="w-full rounded-2xl border border-blue-200/70 dark:border-blue-900/60 bg-white dark:bg-zinc-900 shadow-md overflow-hidden"
      aria-labelledby="hd-title"
    >
      {/* Header */}
      <div className="flex items-center gap-2.5 px-4 py-3 border-b border-zinc-100 dark:border-zinc-800 bg-[#1769E0]/5">
        <MapPin size={15} className="text-[#1769E0] shrink-0" />
        <span className="text-[11px] font-black uppercase tracking-widest text-[#1769E0] dark:text-[#38A5FF]">
          {ui.home_discovery_eyebrow ?? 'Local Discovery'}
        </span>
        {hasLocation && (
          <button
            type="button"
            onClick={() => { setLocation({}); setStep(1); }}
            className="ml-auto text-[11px] text-zinc-400 hover:text-red-500 flex items-center gap-1 transition-colors"
          >
            <X size={11} /> {ui.clear_location ?? 'Clear'}
          </button>
        )}
      </div>

      <form onSubmit={submit} className="p-4 sm:p-5 space-y-4">

        {/* Step indicator */}
        <div className="flex items-center gap-2 text-[11px] font-bold">
          <span className={`flex items-center gap-1 px-2.5 py-1 rounded-full transition-all ${
            step === 1
              ? 'bg-[#1769E0] text-white shadow-sm'
              : 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-400'
          }`}>
            {step === 1 ? '1' : '✓'} {ui.home_discovery_location_label ?? 'Location'}
          </span>
          <div className="h-px flex-1 bg-zinc-200 dark:bg-zinc-700" />
          <span className={`flex items-center gap-1 px-2.5 py-1 rounded-full transition-all ${
            step === 2
              ? 'bg-[#1769E0] text-white shadow-sm'
              : 'bg-zinc-100 text-zinc-400 dark:bg-zinc-800 dark:text-zinc-500'
          }`}>
            2 {ui.home_discovery_need_label ?? 'What & Type'}
          </span>
        </div>

        {/* Step 1: Location */}
        <div className={step === 2 ? 'hidden' : ''}>
          <LocationSelector
            onChange={v => { setLocation(v); setError(''); }}
            showPrecise={false}
            showCoords={false}
            enableGpsAutofill
          />
          {error && <p role="alert" className="mt-2 text-xs font-semibold text-red-600 dark:text-red-400">{error}</p>}
          <button
            type="button"
            onClick={() => setStep(2)}
            className="mt-3 w-full flex items-center justify-center gap-2 min-h-11 rounded-xl border-2 border-dashed border-[#1769E0]/40 text-[#1769E0] text-sm font-bold hover:border-[#1769E0] hover:bg-[#1769E0]/5 transition-all"
          >
            {ui.home_discovery_skip_location ?? 'Skip — browse all regions'} <ArrowRight size={15} />
          </button>
        </div>

        {/* Step 2: What + Type + Submit */}
        {step === 2 && (
          <div className="space-y-3">
            {/* Location summary chip */}
            {hasLocation && (
              <div className="flex items-center gap-1.5 px-3 py-1.5 bg-emerald-50 dark:bg-emerald-950/30 border border-emerald-200 dark:border-emerald-800/50 rounded-xl text-xs font-semibold text-emerald-800 dark:text-emerald-300">
                <MapPin size={12} className="shrink-0" />
                <span className="truncate">
                  {[location.subcity, location.zone, location.region].filter(Boolean).join(', ') || (ui.location_selected ?? 'Location set')}
                </span>
                <button
                  type="button"
                  onClick={() => { setLocation({}); setStep(1); }}
                  className="ml-auto shrink-0 text-emerald-600 hover:text-red-500"
                >
                  <X size={12} />
                </button>
              </div>
            )}

            {/* What field */}
            <div className="relative">
              <Search size={15} className="absolute left-3 top-1/2 -translate-y-1/2 text-zinc-400 pointer-events-none" />
              <input
                id="hd-query"
                value={query}
                onChange={e => { setQuery(e.target.value); setSelectedCategory(null); setCategoryOptions([]); setError(''); }}
                placeholder={ui.home_discovery_need_placeholder ?? 'Product, service, job, property… (optional)'}
                className="w-full min-h-11 rounded-xl border border-zinc-200 dark:border-zinc-700 bg-zinc-50 dark:bg-zinc-800 pl-10 pr-9 text-sm outline-none focus:ring-2 focus:ring-[#1769E0] transition-all"
              />
              {query && (
                <button type="button" onClick={() => { setQuery(''); setSelectedCategory(null); setCategoryOptions([]); }} className="absolute right-3 top-1/2 -translate-y-1/2 text-zinc-400 hover:text-zinc-700">
                  <X size={14} />
                </button>
              )}
              {categoryOptions.length > 0 && !selectedCategory && (
                <div className="absolute z-40 mt-1 max-h-56 w-full overflow-y-auto rounded-xl border border-zinc-200 dark:border-zinc-700 bg-white dark:bg-zinc-900 shadow-xl">
                  {categoryOptions.map(item => {
                    const systemCode = item.classification_system_code ?? item.system_code ?? '';
                    const system = CLASSIFICATION_SYSTEMS.find(e => e.code === systemCode);
                    return (
                      <button key={`${systemCode}-${item.id}`} type="button"
                        onClick={() => { setSelectedCategory(item); setCategoryOptions([]); setError(''); }}
                        className="flex w-full items-center justify-between gap-3 border-b border-zinc-100 px-3 py-2.5 text-left last:border-0 hover:bg-blue-50 dark:border-zinc-800 dark:hover:bg-zinc-800">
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
              <div className="flex items-center justify-between gap-2 rounded-xl border border-blue-200 bg-blue-50 px-3 py-2 dark:border-blue-900 dark:bg-blue-950/30">
                <div className="min-w-0">
                  <p className="truncate text-sm font-bold text-blue-900 dark:text-blue-100">{categoryName(selectedCategory)}</p>
                  <p className="text-[10px] text-blue-700 dark:text-blue-300">
                    {getClassificationSystemName(selectedCategory.classification_system_code ?? selectedCategory.system_code ?? '', locale)}
                  </p>
                </div>
                <button type="button" onClick={() => setSelectedCategory(null)} className="shrink-0 text-blue-600 hover:text-red-500">
                  <X size={14} />
                </button>
              </div>
            )}

            {/* Listing type — compact pill row */}
            <div className="flex flex-wrap gap-1.5">
              {LISTING_TYPES.map(({ value, labelKey, fallback }) => (
                <button
                  key={value}
                  type="button"
                  onClick={() => setListingType(value as typeof listingType)}
                  className={`text-[11px] font-black px-3 py-1.5 rounded-full border transition-all ${
                    listingType === value
                      ? 'bg-[#1769E0] text-white border-[#1769E0] shadow-sm'
                      : 'bg-zinc-50 dark:bg-zinc-800 text-zinc-600 dark:text-zinc-300 border-zinc-200 dark:border-zinc-700 hover:border-[#1769E0]/50'
                  }`}
                >
                  {ui[labelKey] ?? fallback}
                </button>
              ))}
            </div>

            {error && <p role="alert" className="text-xs font-semibold text-red-600 dark:text-red-400">{error}</p>}

            {/* Submit */}
            <button
              type="submit"
              className="w-full flex items-center justify-center gap-2 min-h-11 rounded-xl bg-[#1769E0] hover:bg-[#1055BD] text-white text-sm font-black shadow-md transition-all focus:outline-none focus:ring-2 focus:ring-blue-400 focus:ring-offset-2"
            >
              {ui.home_discovery_submit ?? 'Show listings'} <ArrowRight size={15} />
            </button>

            <p className="text-[11px] text-zinc-400 dark:text-zinc-500 text-center leading-relaxed">
              {ui.home_discovery_privacy_note ?? 'Location filters results only. HUNTIQ does not verify private agreements.'}
            </p>
          </div>
        )}
      </form>
    </section>
  );
}
