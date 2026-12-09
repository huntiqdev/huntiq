'use client';
import { useState, useEffect, useCallback, useRef } from 'react';
import { useAuth } from '@/context/AuthContext';
import { useLocale } from '@/hooks/useLocale';
import { useRouter } from 'next/navigation';
import Link from 'next/link';
import { api, type ClassifyProductResponse, type UploadEligibility } from '@/lib/api';
import { Input } from '@/components/ui/Input';
import { Select } from '@/components/ui/Select';
import { Button } from '@/components/ui/Button';
import { LocationSelector, type LocationValue } from '@/components/location/LocationSelector';
import { ListingFeeSlider } from '@/components/seller/ListingFeeSlider';
import { ImageUploader } from '@/components/seller/ImageUploader';
import { type SellerTier, MAX_IMAGES_PER_TIER } from '@/lib/constants/fees';
import { SELECT_CLS as cls, LABEL_CLS as lbl } from '@/lib/constants/styles';
import CategoryTreeSelector, { type CategoryNode } from '@/components/category/CategoryTreeSelector';
import { CategoryCatalogModal, type CatalogItem } from '@/components/category/CategoryCatalogModal';
import { translateListingText } from '@/lib/api/ai';
import { CLASSIFICATION_SYSTEMS, getClassificationSystemName, type ClassificationSystemCode } from '@/lib/classificationSystems';
import {
  Check, Layers, Globe, Sparkles, Tag, ChevronRight, Search,
  AlertTriangle, BookOpen, CheckCircle2, Info, Cpu, Lock, CreditCard,
} from 'lucide-react';

interface AttributeDefinition {
  attribute_id: number;
  name_en: string;
  name_am?: string;
  name_om?: string;
  name_ti?: string;
  slug: string;
  data_type: string;
  validation_rules?: Record<string, any>;
  unit?: string;
  is_required: boolean;
  display_order: number;
}

interface Props {
  product?: any;
  onSuccess: () => void;
  initialCondition?: string;
  listingType?: 'sale' | 'rent' | 'announce' | 'announcement';
}

const CONDITIONS = ['new', 'like_new', 'good', 'fair', 'poor'] as const;
const RENTAL_UNITS = [
  { value: 'hour', label: 'Per Hour' },
  { value: 'day', label: 'Per Day' },
  { value: 'week', label: 'Per Week' },
  { value: 'month', label: 'Per Month' },
  { value: 'year', label: 'Per Year' },
] as const;
const ANNOUNCEMENT_KINDS = [
  { value: 'job_vacancy', label: 'Job Vacancy (Hiring / Role Needed)' },
  { value: 'recruitment', label: 'Company Recruitment / Bulk Hiring' },
  { value: 'professional_availability', label: 'I Am Available for Work / Freelance' },
  { value: 'service_announcement', label: 'Service Provider / Company Service' },
  { value: 'business_opportunity', label: 'Business Opportunity / Partnership / Tender' },
  { value: 'event', label: 'Event / Workshop / Conference' },
  { value: 'community_notice', label: 'Community / Public Notice' },
] as const;

const isSafeHttpUrl = (val: string): boolean => {
  const trimmed = val.trim();
  if (!trimmed) return true;
  if (/^(javascript|data|vbscript|file):/i.test(trimmed)) return false;
  try {
    const u = new URL(trimmed);
    return u.protocol === 'http:' || u.protocol === 'https:';
  } catch {
    return false;
  }
};

export function ProductForm({ product, onSuccess, initialCondition, listingType = 'sale' }: Props) {
  const { user } = useAuth();
  const { t, locale } = useLocale();
  const router = useRouter();

  const normalizeInitialType = (): 'sale' | 'rent' | 'announce' => {
    if (product?.listing_type === 'rent') return 'rent';
    if (product?.listing_type === 'announce') return 'announce';
    if (listingType === 'rent') return 'rent';
    if (listingType === 'announce' || listingType === 'announcement') return 'announce';
    return 'sale';
  };

  const [selectedType, setSelectedType] = useState<'sale' | 'rent' | 'announce'>(normalizeInitialType);
  const [classificationSystemCode, setClassificationSystemCode] = useState<ClassificationSystemCode>(
    product?.classification_system_code || (product?.listing_type === 'announce' || listingType === 'announce' || listingType === 'announcement' ? 'SYS_SRV' : 'SYS_PROD')
  );
  const isRental = selectedType === 'rent';
  const isAnnouncement = selectedType === 'announce';
  const [isFreeOrInquiry, setIsFreeOrInquiry] = useState(
    Boolean(product && product.listing_type === 'announce' && (!product.price || product.price <= 0))
  );

  const [sellerTier, setSellerTier] = useState<SellerTier>('normal');
  const [uploadEligibility, setUploadEligibility] = useState<UploadEligibility | null>(null);

  useEffect(() => {
    if (product || !user?.token) return;
    api.getSellerUploadEligibility(user.token)
      .then(el => setUploadEligibility(el))
      .catch(() => {});
  }, [product, user?.token]);
  const [location, setLocation] = useState<LocationValue>(product ? {
    region: product.location?.region,
    zone: product.location?.zone,
    subcity: product.location?.subcity,
    woreda: product.location?.woreda,
    kebele: product.kebele,
    specific_area: product.specific_area,
    latitude: product.latitude,
    longitude: product.longitude,
    location_hierarchy_id: product.location_hierarchy_id,
  } : {});
  const handleLocationChange = useCallback((v: LocationValue) => setLocation(v), []);
  const [listingDays, setListingDays] = useState(product?.listing_duration_days ?? 30);

  const [form, setForm] = useState({
    title: product?.title ?? '',
    price: product?.price ?? '',
    description: product?.description ?? '',
    category_id: product?.category_id ?? product?.category?.id ?? '',
    category_hierarchy_id: (product?.category_hierarchy_id ?? null) as number | null,
    concept_id: (product?.concept_id ?? null) as number | null,
    placement_id: (product?.placement_id ?? null) as number | null,
    canonical_entity_id: (product?.canonical_entity_id ?? null) as number | null,
    custom_model_name: product?.custom_model_name ?? '',
    subcategory: product?.subcategory ?? '',
    item: product?.item ?? '',
    condition: product?.condition ?? initialCondition ?? 'good',
  });

  // Product-First & Announcement Classification State
  const [classifying, setClassifying] = useState(false);
  const [classification, setClassification] = useState<ClassifyProductResponse | null>(null);
  const [announcementSubtype, setAnnouncementSubtype] = useState<string>(
    product?.listing_type === 'announce' && product?.subcategory ? product.subcategory : ''
  );
  const [manualSubtypeLocked, setManualSubtypeLocked] = useState(
    Boolean(product?.listing_type === 'announce' && product?.subcategory)
  );
  const [manualCategoryName, setManualCategoryName] = useState<string>('');
  const [manualBreadcrumbs, setManualBreadcrumbs] = useState<Array<{ id: number; name: string; slug: string; level: number }>>([]);
  const [manualCategoryLocked, setManualCategoryLocked] = useState(Boolean(product?.category_hierarchy_id));
  const [manualCategoryOverride, setManualCategoryOverride] = useState(Boolean(product?.category_hierarchy_id));
  const [showCatalogModal, setShowCatalogModal] = useState(false);
  const [showAdvancedTree, setShowAdvancedTree] = useState(false);

  useEffect(() => {
    const categoryID = product?.category_hierarchy_id;
    if (!categoryID || product?.classification_system_code) return;
    let cancelled = false;
    api.getCategoryById(Number(categoryID), locale)
      .then(category => {
        if (!cancelled && category?.classification_system_code) {
          setClassificationSystemCode(category.classification_system_code as ClassificationSystemCode);
        }
      })
      .catch(() => undefined);
    return () => { cancelled = true; };
  }, [product?.category_hierarchy_id, product?.classification_system_code, locale]);

  // ── Drill-down wizard state ──────────────────────────────────────────────
  // After user taps a subtype chip, we check if it is a leaf. If not, we fetch
  // its children and show them as the next chip layer. The stack tracks the
  // path the user has drilled through so they can step back.
  const [drillStack, setDrillStack] = useState<Array<{
    id: number;
    name: string;
    breadcrumbs: Array<{ id: number; name: string; slug: string; level: number }>;
    chips: Array<{ id: number; name: string; name_en: string; slug: string; is_leaf: boolean; product_count?: number }>;
  }>>([]);
  const [drillLoading, setDrillLoading] = useState(false);
  // Current chips to display: top of drillStack if drilling, else classification subtypes
  const activeDrillChips = drillStack.length > 0 ? drillStack[drillStack.length - 1].chips : null;

  const [publisherRole, setPublisherRole] = useState<'owner' | 'authorized_seller' | 'broker_agent' | 'representative' | 'government_officer'>(
    (product?.publisher_role as any) ?? 'owner'
  );
  const [brokerageDisclosureAgreed, setBrokerageDisclosureAgreed] = useState(
    product?.brokerage_disclosure_agreed ?? true
  );

  // Dynamic attributes per category / subtype
  const [applicableAttributes, setApplicableAttributes] = useState<AttributeDefinition[]>([]);
  const [attributeValues, setAttributeValues] = useState<Record<string, any>>(
    product?.attributes_map ?? {}
  );
  const userTouchedAttrsRef = useRef<Set<string>>(new Set());

  const [rentalForm, setRentalForm] = useState({
    rental_price: product?.rental_price ?? '',
    rental_duration_value: product?.rental_duration_value ?? '1',
    rental_duration_unit: (product?.rental_duration_unit as any) ?? 'month',
    deposit: product?.deposit_amount ?? '',
    available_from: product?.available_from ? String(product.available_from).split('T')[0] : '',
  });

  // Merchant & Announcement external links
  const [customURL, setCustomURL] = useState(product?.custom_url ?? '');
  const [socialLinkedin, setSocialLinkedin] = useState(product?.social_links?.linkedin ?? '');
  const [socialPortfolio, setSocialPortfolio] = useState(product?.social_links?.portfolio ?? '');
  const [socialApplicationUrl, setSocialApplicationUrl] = useState(product?.social_links?.application_url ?? '');
  const [socialTelegram, setSocialTelegram] = useState(product?.social_links?.telegram ?? '');
  const [socialYoutube, setSocialYoutube] = useState(product?.social_links?.youtube ?? '');
  const [socialTiktok, setSocialTiktok] = useState(product?.social_links?.tiktok ?? '');

  const [imageURLs, setImageURLs] = useState<string[]>(
    product?.images?.map((i: any) => i.image_url) ?? []
  );
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);
  const [tierLoaded, setTierLoaded] = useState(false);
  const [translating, setTranslating] = useState(false);
  const [translations, setTranslations] = useState<Record<string, string> | null>(null);

  const maxDescLetters = isAnnouncement ? 500 : 20;
  const descLength = Array.from(form.description).length;
  const descValid = descLength >= 1 && descLength <= maxDescLetters;

  const setAttrValue = (slug: string, val: any) => {
    userTouchedAttrsRef.current.add(slug);
    setAttributeValues(prev => ({ ...prev, [slug]: val }));
  };

  useEffect(() => {
    if (!user) return;
    api.getSellerStats(user.token).then((s: any) => {
      if (s?.tier && ['normal', 'gold', 'premium'].includes(s.tier)) {
        setSellerTier(s.tier as SellerTier);
      }
      setTierLoaded(true);
    }).catch(() => { setTierLoaded(true); });
  }, [user]);

  // Product-Name-First & Intelligent Announcement Classification Trigger (preserves form.title verbatim!)
  useEffect(() => {
    const rawTitle = form.title.trim();
    if (rawTitle.length < 2) {
      setClassification(null);
      return;
    }

    let cancelled = false;
    const timer = setTimeout(async () => {
      setClassifying(true);
      try {
        const subtypeOverride = selectedType === 'announce' && manualSubtypeLocked ? announcementSubtype : undefined;
        const res = await api.classifyListing(rawTitle, selectedType, locale, subtypeOverride, classificationSystemCode);
        if (cancelled || !res) return;
        setClassification(res);

        // Sync recommended announcement subtype unless manually locked
        if (selectedType === 'announce' && res.announcement_subtype && !manualSubtypeLocked) {
          setAnnouncementSubtype(res.announcement_subtype);
        }

        // Merge prefilled Brand / Model / OS / Profession attributes without overwriting user edits
        if (res.prefilled_attributes) {
          setAttributeValues(prev => {
            const next = { ...prev };
            for (const [k, v] of Object.entries(res.prefilled_attributes!)) {
              if (!userTouchedAttrsRef.current.has(k) && (next[k] === undefined || next[k] === '')) {
                next[k] = v;
              }
            }
            return next;
          });
        }

        const detectedModelLabel = [res.detected_brand, res.detected_model].filter(Boolean).join(' ').trim();

        // Only bind a clear, high-confidence result. Everything else needs seller confirmation.
        if (
          !manualCategoryOverride &&
          res.primary_category &&
          res.primary_category.classification_system_code === classificationSystemCode &&
          res.primary_category.is_leaf === true &&
          !res.primary_category.needs_review &&
          res.confidence_tier === 'HIGH' &&
          !res.is_ambiguous
        ) {
          const targetCatId = res.suggested_subtype?.id ?? res.primary_category.id;
          const primaryCategoryName =
            locale === 'am'
              ? res.primary_category.name_am || res.primary_category.name_en
              : locale === 'om' || locale === 'or'
              ? res.primary_category.name_om || res.primary_category.name_en
              : locale === 'ti'
              ? res.primary_category.name_ti || res.primary_category.name_en
              : res.primary_category.name_en;
          const targetSubcat =
            selectedType === 'announce'
              ? (manualSubtypeLocked ? announcementSubtype : res.announcement_subtype) || primaryCategoryName
              : res.suggested_subtype?.name ?? primaryCategoryName;
          setManualBreadcrumbs(res.primary_category.breadcrumbs ?? []);
          setManualCategoryName(res.suggested_subtype?.name || primaryCategoryName);
          setForm(f => ({
            ...f,
            category_hierarchy_id: targetCatId,
            category_id: String(targetCatId),
            placement_id: null,
            concept_id: null,
            canonical_entity_id: res.canonical_entity?.id ?? null,
            custom_model_name: f.custom_model_name || detectedModelLabel,
            subcategory: selectedType === 'announce' ? targetSubcat : (f.subcategory || targetSubcat),
            item: res.canonical_entity?.canonical_name_en ?? f.item,
          }));
        } else if (!manualCategoryOverride) {
          // Clear stale auto-classification when a changed title has no confirmed match.
          setManualCategoryName('');
          setManualBreadcrumbs([]);
          setForm(f => ({
            ...f,
            category_hierarchy_id: null,
            category_id: '',
            concept_id: null,
            placement_id: null,
            canonical_entity_id: res.canonical_entity?.id ?? null,
            custom_model_name: f.custom_model_name || detectedModelLabel,
            subcategory:
              selectedType === 'announce'
                ? ((manualSubtypeLocked ? announcementSubtype : res.announcement_subtype) || '')
                : '',
          }));
        }

        if (res.applicable_attributes && res.applicable_attributes.length > 0 && (selectedType === 'announce' || !manualCategoryOverride)) {
          setApplicableAttributes(res.applicable_attributes);
        }
      } catch {
        // Non-blocking fallback
      } finally {
        if (!cancelled) setClassifying(false);
      }
    }, 300);

    return () => {
      cancelled = true;
      clearTimeout(timer);
    };
  }, [form.title, selectedType, locale, manualCategoryOverride, announcementSubtype, manualSubtypeLocked, classificationSystemCode]);

  // Load dynamic DB attributes when category_hierarchy_id changes (for non-announce or fallback)
  useEffect(() => {
    let active = true;
    const catId = form.category_hierarchy_id;
    if (!catId) {
      setApplicableAttributes([]);
      return;
    }
    if (selectedType === 'announce' && classification?.applicable_attributes && classification.applicable_attributes.length > 0) {
      setApplicableAttributes(classification.applicable_attributes);
      return;
    }

    api.getCategoryAttributes(catId)
      .then(catAttrs => {
        if (active && Array.isArray(catAttrs) && catAttrs.length > 0) {
          setApplicableAttributes(catAttrs);
          return null;
        }
        return api.getEffectiveAttributes(catId);
      })
      .then(classAttrs => {
        if (active && classAttrs && Array.isArray(classAttrs)) {
          setApplicableAttributes(classAttrs.map(d => ({
            attribute_id: d.attribute_id,
            name_en: d.name_en,
            name_am: d.name_am,
            name_om: d.name_om,
            name_ti: d.name_ti,
            slug: d.slug,
            data_type: d.data_type,
            validation_rules: d.validation_rules,
            unit: d.unit,
            is_required: d.is_required,
            display_order: d.display_order,
          })));
        }
      })
      .catch(() => {});

    return () => { active = false; };
  }, [form.category_hierarchy_id, selectedType, classification?.applicable_attributes]);

  const applyCategorySelection = async (catId: number, displayName: string, breadcrumbs?: Array<{ id: number; name: string; slug: string; level: number }>) => {
    // Always update breadcrumbs and form immediately so the breadcrumb bar is responsive
    const resolvedCrumbs = breadcrumbs ?? manualBreadcrumbs;
    setManualCategoryOverride(true);
    setManualCategoryName(displayName);
    if (breadcrumbs) setManualBreadcrumbs(breadcrumbs);
    setForm(f => ({
      ...f,
      category_hierarchy_id: catId,
      category_id: String(catId),
      placement_id: null,
      concept_id: null,
      canonical_entity_id: null,
      subcategory: isAnnouncement ? f.subcategory : displayName,
    }));

    // Fetch children to decide: leaf → lock; non-leaf → push to drill stack
    setDrillLoading(true);
    try {
      const children = await api.getCategoryChildren(catId, locale);
      const chips = Array.isArray(children)
        ? children.map((c: any) => ({
            id: c.id,
            name: c.name || c.name_en || c.slug,
            name_en: c.name_en || c.name || c.slug,
            slug: c.slug,
            is_leaf: c.is_leaf ?? (!c.children || c.children.length === 0),
            product_count: c.product_count ?? c.count ?? 0,
          }))
        : [];

      if (chips.length === 0) {
        // This category is a leaf — lock it and clear the drill stack
        setManualCategoryLocked(true);
        setDrillStack([]);
        if (!breadcrumbs) {
          api.getCategoryBreadcrumbs(catId, locale)
            .then(crumbs => { if (Array.isArray(crumbs)) setManualBreadcrumbs(crumbs); })
            .catch(() => {});
        }
      } else {
        // Non-leaf — push children as next drill level, stay unlocked
        setManualCategoryLocked(false);
        setDrillStack(prev => [
          ...prev,
          { id: catId, name: displayName, breadcrumbs: resolvedCrumbs, chips },
        ]);
      }
    } catch {
      // On error, lock conservatively
      setManualCategoryLocked(true);
      setDrillStack([]);
    } finally {
      setDrillLoading(false);
    }
  };

  // Step back one level in the drill stack
  const drillBack = () => {
    if (drillStack.length === 0) return;
    const prev = drillStack[drillStack.length - 1];
    setDrillStack(s => s.slice(0, -1));
    setManualCategoryLocked(false);
    // Restore parent category in form
    setForm(f => ({
      ...f,
      category_hierarchy_id: prev.id,
      category_id: String(prev.id),
      placement_id: null,
      concept_id: null,
      canonical_entity_id: null,
      subcategory: isAnnouncement ? f.subcategory : prev.name,
    }));
    setManualCategoryName(prev.name);
    setManualBreadcrumbs(prev.breadcrumbs);
  };

  const handleAutoTranslate = async () => {
    const textToTranslate = form.description.trim() || form.title.trim();
    if (!textToTranslate) {
      setError(locale === 'am' ? 'እባክዎ መጀመሪያ ርዕስ ወይም መግለጫ ይጻፉ' : 'Please enter a title or description first to translate.');
      return;
    }
    setTranslating(true);
    try {
      const res = await translateListingText(textToTranslate, locale);
      if (res && res.translations) {
        setTranslations(res.translations);
      }
    } catch {
      setError('Auto-translation failed. Please try again.');
    } finally {
      setTranslating(false);
    }
  };

  const maxImages = MAX_IMAGES_PER_TIER[sellerTier] ?? 3;

  const condLabel = (c: string) => {
    const key = `condition_${c}` as keyof typeof t.ui;
    return (t.ui[key] as string) ?? c.replace('_', ' ');
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!user) return;
    setError('');

    if (!form.title.trim()) {
      setError('Product or listing subject name is required.');
      return;
    }
    if (isRental) {
      const rp = parseFloat(String(rentalForm.rental_price));
      if (!rentalForm.rental_price || isNaN(rp) || rp <= 0) {
        setError('A valid positive rental price is required');
        return;
      }
      if (!rentalForm.rental_duration_value || parseInt(String(rentalForm.rental_duration_value), 10) <= 0) {
        setError('Rental duration value is required');
        return;
      }
    } else if (isAnnouncement) {
      if (!isFreeOrInquiry && form.price !== '') {
        const p = parseFloat(String(form.price));
        if (isNaN(p) || p < 0) {
          setError('Compensation / fee must be 0 or greater, or select Contact / Free');
          return;
        }
      }
    } else {
      const p = parseFloat(String(form.price));
      if (!form.price || isNaN(p) || p <= 0) {
        setError('A valid positive price is required for Sale listings');
        return;
      }
    }

    if (descLength < 1) {
      setError(locale === 'am' ? 'መግለጫ የግዴታ ነው' : 'Description is required.');
      return;
    }
    if (descLength > maxDescLetters) {
      setError(
        locale === 'am'
          ? `መግለጫው ቢበዛ ${maxDescLetters} ፊደላት ብቻ መሆን አለበት (አሁን ${descLength})`
          : `Description must be ${maxDescLetters} characters (letters) or fewer (currently ${descLength}).`
      );
      return;
    }

    if (!isAnnouncement && imageURLs.length < 2) {
      setError('Minimum 2 photos or cover images are required');
      return;
    }
    if (imageURLs.length > maxImages) {
      setError(`Your tier allows max ${maxImages} images`);
      return;
    }
    if (!form.category_hierarchy_id && !form.category_id) {
      setError('Please confirm a category from classification or catalog search');
      return;
    }
    if (!location.region && !location.location_hierarchy_id) {
      setError(locale === 'am' ? 'እባክዎ አካባቢዎን (ክልል/ከተማ) ይምረጡ' : 'Location is mandatory. Please select your Region/City.');
      return;
    }

    // Validate safe URL format for any provided external links (especially open Announcement links)
    for (const [label, urlVal] of [
      ['Website URL', customURL],
      ['LinkedIn URL', socialLinkedin],
      ['Portfolio URL', socialPortfolio],
      ['Application URL', socialApplicationUrl],
    ] as const) {
      if (urlVal.trim() && !isSafeHttpUrl(urlVal)) {
        setError(`${label} must start with https:// or http:// and contain a valid web address.`);
        return;
      }
    }

    setLoading(true);
    try {
      const hierarchyId = form.category_hierarchy_id ? Number(form.category_hierarchy_id) : undefined;
      const legacyIdNum = form.category_id ? Number(form.category_id) : undefined;
      const validLegacyId = legacyIdNum && legacyIdNum > 0 ? legacyIdNum : undefined;

      const socialLinks: Record<string, string> = {};
      if (socialTelegram.trim()) socialLinks.telegram = socialTelegram.trim();
      if (socialYoutube.trim()) socialLinks.youtube = socialYoutube.trim();
      if (socialTiktok.trim()) socialLinks.tiktok = socialTiktok.trim();
      if (isAnnouncement) {
        if (socialLinkedin.trim()) socialLinks.linkedin = socialLinkedin.trim();
        if (socialPortfolio.trim()) socialLinks.portfolio = socialPortfolio.trim();
        if (socialApplicationUrl.trim()) socialLinks.application_url = socialApplicationUrl.trim();
      }

      const canIncludeExternalLinks = isAnnouncement || sellerTier === 'gold' || sellerTier === 'premium';
      const resolvedSubcat = isAnnouncement
        ? (announcementSubtype || classification?.announcement_subtype || form.subcategory || 'service_announcement')
        : (form.subcategory || manualCategoryName || classification?.primary_category?.name_en || '');

      const basePayload: Record<string, any> = {
        title: form.title.trim(),
        description: form.description,
        category_id: validLegacyId,
        category_hierarchy_id: hierarchyId ?? validLegacyId,
        classification_system_code: classificationSystemCode,
        concept_id: form.concept_id ?? undefined,
        placement_id: form.placement_id ?? undefined,
        canonical_entity_id: form.canonical_entity_id ?? classification?.canonical_entity?.id,
        custom_model_name: form.custom_model_name.trim() || undefined,
        attributes: Object.keys(attributeValues).length > 0 ? attributeValues : undefined,
        subcategory: resolvedSubcat,
        item: form.item || classification?.canonical_entity?.canonical_name_en || '',
        condition: isAnnouncement ? 'good' : form.condition,
        custom_url: canIncludeExternalLinks && customURL.trim() ? customURL.trim() : undefined,
        social_links: canIncludeExternalLinks && Object.keys(socialLinks).length > 0 ? socialLinks : undefined,
        image_urls: imageURLs,
        region: location.region,
        zone: location.zone,
        subcity: location.subcity,
        woreda: location.woreda,
        kebele: location.kebele,
        specific_area: location.specific_area,
        latitude: location.latitude,
        longitude: location.longitude,
        location_hierarchy_id: location.location_hierarchy_id,
        listing_duration_days: listingDays,
        listing_type: selectedType,
        publisher_role: publisherRole,
        brokerage_disclosure_agreed: brokerageDisclosureAgreed,
      };

      const todayStr = new Date().toISOString().split('T')[0];
      const rentalPriceNum = parseFloat(String(rentalForm.rental_price)) || 0;
      const announcePriceNum = isFreeOrInquiry || !form.price ? 0 : (parseFloat(String(form.price)) || 0);

      const payload = isRental
        ? {
            ...basePayload,
            price: rentalPriceNum,
            rental_price: rentalPriceNum,
            rental_duration_value: rentalForm.rental_duration_value ? parseInt(String(rentalForm.rental_duration_value), 10) : 1,
            rental_duration_unit: rentalForm.rental_duration_unit || 'month',
            deposit_amount: rentalForm.deposit ? parseFloat(String(rentalForm.deposit)) : undefined,
            available_from: rentalForm.available_from || todayStr,
          }
        : {
            ...basePayload,
            price: isAnnouncement ? announcePriceNum : parseFloat(String(form.price)),
          };

      let productId: number;
      if (product) {
        await api.updateSellerProduct(product.id, payload, user.token);
        productId = product.id;
      } else {
        const created = await api.createSellerProduct(payload, user.token);
        productId = created.id;
      }

      if (hierarchyId && Object.keys(attributeValues).length > 0 && applicableAttributes.length > 0) {
        const attrPayload = applicableAttributes
          .filter(attr => attributeValues[attr.slug] !== undefined && attributeValues[attr.slug] !== '')
          .map(attr => {
            const val = attributeValues[attr.slug];
            const base: any = { attribute_id: attr.attribute_id };
            if (attr.data_type === 'number' || attr.data_type === 'range') base.value_number = parseFloat(val);
            else if (attr.data_type === 'boolean') base.value_boolean = val === true || val === 'true';
            else base.value_text = String(val);
            return base;
          });
        if (attrPayload.length > 0) {
          try {
            await api.saveProductAttributes(productId, { category_id: hierarchyId, attributes: attrPayload }, user.token);
          } catch { /* non-blocking */ }
        }
      }

      onSuccess();
    } catch (err: any) {
      if (err?.code === 'REUPLOAD_PAYMENT_REQUIRED' && user?.token) {
        api.getSellerUploadEligibility(user.token).then(el => setUploadEligibility(el)).catch(() => {});
      }
      setError(err?.message ?? (t.ui as any)?.error ?? 'Failed to submit listing');
    } finally {
      setLoading(false);
    }
  };

  const renderAttributeInput = (attr: AttributeDefinition) => {
    const val = attributeValues[attr.slug] ?? '';
    const localizedAttrName =
      locale === 'am' && attr.name_am
        ? attr.name_am
        : locale === 'om' && attr.name_om
        ? attr.name_om
        : locale === 'ti' && attr.name_ti
        ? attr.name_ti
        : attr.name_en;
    const labelText = (
      <span className="flex items-center gap-1.5 flex-wrap">
        <span>{localizedAttrName}</span>
        {localizedAttrName !== attr.name_en && (
          <span className="text-[10px] font-normal text-zinc-400">({attr.name_en})</span>
        )}
        {attr.unit && <span className="text-[10px] text-zinc-400 font-normal">({attr.unit})</span>}
        {attr.is_required && <span className="text-red-500">*</span>}
      </span>
    );

    const baseClass =
      'w-full px-3 py-2 text-sm bg-white dark:bg-zinc-900 border border-zinc-200 dark:border-zinc-700 rounded-xl focus:outline-none focus:ring-2 focus:ring-[#1769E0] dark:focus:ring-[#38A5FF] transition-all';

    switch (attr.data_type) {
      case 'select':
      case 'enum': {
        const options = attr.validation_rules?.options ?? attr.validation_rules?.allowed_values ?? [];
        return (
          <div key={attr.attribute_id} className="flex flex-col gap-1 min-w-0">
            <label className={lbl}>{labelText}</label>
            <select className={baseClass} value={val} onChange={e => setAttrValue(attr.slug, e.target.value)}>
              <option value="">Select {localizedAttrName}...</option>
              {Array.isArray(options) &&
                options.map((opt: string) => (
                  <option key={opt} value={opt}>
                    {opt}
                  </option>
                ))}
            </select>
          </div>
        );
      }
      case 'boolean':
        return (
          <div key={attr.attribute_id} className="flex items-center gap-3 py-2 sm:col-span-2">
            <label className="flex items-center gap-2 cursor-pointer">
              <input
                type="checkbox"
                checked={val === true || val === 'true'}
                onChange={e => setAttrValue(attr.slug, e.target.checked)}
                className="w-4 h-4 rounded border-zinc-300 text-[#1769E0] focus:ring-[#1769E0]"
              />
              <span className="text-sm text-zinc-700 dark:text-zinc-300">{labelText}</span>
            </label>
          </div>
        );
      case 'number':
      case 'range': {
        const min = attr.validation_rules?.min;
        const max = attr.validation_rules?.max;
        return (
          <div key={attr.attribute_id} className="flex flex-col gap-1 min-w-0">
            <label className={lbl}>{labelText}</label>
            <input
              type="number"
              className={baseClass}
              value={val}
              onChange={e => setAttrValue(attr.slug, e.target.value)}
              min={min}
              max={max}
              placeholder={attr.unit ? `e.g. ${attr.unit}` : attr.name_en}
            />
          </div>
        );
      }
      default:
        return (
          <div key={attr.attribute_id} className="flex flex-col gap-1 min-w-0">
            <label className={lbl}>{labelText}</label>
            <input
              type="text"
              className={baseClass}
              value={val}
              onChange={e => setAttrValue(attr.slug, e.target.value)}
              placeholder={`Enter ${attr.name_en.toLowerCase()}...`}
            />
          </div>
        );
    }
  };

  const activeCategoryLabel =
    manualCategoryName ||
    classification?.suggested_subtype?.name ||
    classification?.primary_category?.name_en ||
    (form.category_hierarchy_id ? `Category #${form.category_hierarchy_id}` : '');

  const breadcrumbsToRender =
    manualBreadcrumbs.length > 0 ? manualBreadcrumbs : classification?.primary_category?.breadcrumbs ?? [];

  const categorySuggestions = (() => {
    const suggestions: Array<{ id: number; label: string; breadcrumbs?: Array<{ id: number; name: string; slug: string; level: number }> }> = [];
    const seen = new Set<number>();
    if (classification?.primary_category) {
      const primary = classification.primary_category;
      const localizedName =
        locale === 'am'
          ? primary.name_am || primary.name_en
          : locale === 'om' || locale === 'or'
          ? primary.name_om || primary.name_en
          : locale === 'ti'
          ? primary.name_ti || primary.name_en
          : primary.name_en;
      suggestions.push({ id: primary.id, label: localizedName, breadcrumbs: primary.breadcrumbs });
      seen.add(primary.id);
    }
    for (const candidate of classification?.candidates ?? []) {
      if (seen.has(candidate.id)) continue;
      suggestions.push({
        id: candidate.id,
        label: candidate.hierarchy || candidate.name || candidate.name_en,
        breadcrumbs: candidate.breadcrumbs,
      });
      seen.add(candidate.id);
    }
    return suggestions.slice(0, 6);
  })();
  const needsCategoryConfirmation = Boolean(
    !manualCategoryOverride &&
      categorySuggestions.length > 0 &&
      (classification?.confidence_tier !== 'HIGH' || classification?.is_ambiguous || !classification?.primary_category)
  );

  const titleExamples =
    selectedType === 'rent'
      ? 'e.g., 2 Bedroom Apartment Bole, Toyota Vitz, Hilti Power Drill, Generator'
      : selectedType === 'announce'
      ? 'e.g., Senior React & Go Engineer, Licensed Plumber, Supply Tender Notice'
      : 'e.g., Samsung Galaxy S25, Gaming PC RTX 4060, ስልክ, Bilbila, Toyota Corolla, Sofa';

  return (
    <form onSubmit={handleSubmit} className="flex flex-col gap-5">
      {!product && uploadEligibility && uploadEligibility.payment_required && !uploadEligibility.can_upload && (
        <div
          data-testid="product-form-payment-lock"
          className="rounded-2xl border border-red-300 dark:border-red-700/60 bg-red-50 dark:bg-red-950/30 p-4 flex flex-col sm:flex-row sm:items-center justify-between gap-3"
        >
          <div className="flex items-start gap-3">
            <div className="w-9 h-9 rounded-xl bg-red-500/15 text-red-600 dark:text-red-400 flex items-center justify-center shrink-0">
              <Lock size={17} />
            </div>
            <div>
              <p className="text-xs font-black uppercase tracking-wider text-red-800 dark:text-red-300">
                Payment Required Before Uploading Again ({uploadEligibility.tier} account)
              </p>
              <p className="text-xs text-red-700 dark:text-red-200/80 mt-0.5">
                Your account has {uploadEligibility.deleted_listings_count} prior listing deletion(s). Deleting is allowed anytime, but re-uploading without paying ETB {uploadEligibility.upload_fee_etb.toLocaleString()} is blocked across Normal, Gold &amp; Premium accounts.
              </p>
            </div>
          </div>
          <Link
            href="/seller/pay?mode=reupload"
            className="inline-flex items-center justify-center gap-1.5 px-4 py-2.5 rounded-xl bg-red-600 hover:bg-red-500 text-white text-xs font-black whitespace-nowrap shrink-0 shadow-sm"
          >
            <CreditCard size={14} /> Pay ETB {uploadEligibility.upload_fee_etb.toLocaleString()} to Unlock
          </Link>
        </div>
      )}

      {!product && uploadEligibility && uploadEligibility.paid_upload_credits > 0 && (
        <div className="rounded-xl border border-emerald-300 dark:border-emerald-700/50 bg-emerald-50 dark:bg-emerald-950/30 px-3.5 py-2.5 flex items-center gap-2 text-xs font-bold text-emerald-700 dark:text-emerald-300">
          <CheckCircle2 size={15} />
          <span>Paid Upload Pass Active ({uploadEligibility.paid_upload_credits} credit ready to publish)</span>
        </div>
      )}

      {/* ── STEP 1: PUBLISHING ACTIVITY (SELL / RENT / ANNOUNCE) ── */}
      <section className="space-y-2">
        <div className="flex items-center gap-2">
          <span className="w-6 h-6 rounded-full bg-[#1769E0] text-white text-xs font-black flex items-center justify-center shrink-0">1</span>
          <label className="text-xs font-black uppercase tracking-wider text-zinc-700 dark:text-zinc-200">
            Choose Publishing Activity
          </label>
        </div>
        <div className="grid grid-cols-1 sm:grid-cols-3 gap-2 p-1.5 rounded-2xl bg-zinc-100 dark:bg-zinc-800/80 border border-zinc-200 dark:border-zinc-700">
          <button
            type="button"
            onClick={() => setSelectedType('sale')}
            className={`py-2.5 px-3 min-h-[46px] rounded-xl text-xs font-black uppercase tracking-wider transition-all flex items-center justify-center gap-2 cursor-pointer ${
              selectedType === 'sale'
                ? 'bg-[#1769E0] text-white shadow-md shadow-[#1769E0]/20'
                : 'text-zinc-600 dark:text-zinc-300 hover:bg-white/60 dark:hover:bg-zinc-700/50'
            }`}
          >
            <span>🛍️</span>
            <span>{(t.ui as any).mode_sale ?? 'Sell Product'}</span>
          </button>
          <button
            type="button"
            onClick={() => setSelectedType('rent')}
            className={`py-2.5 px-3 min-h-[46px] rounded-xl text-xs font-black uppercase tracking-wider transition-all flex items-center justify-center gap-2 cursor-pointer ${
              selectedType === 'rent'
                ? 'bg-teal-600 text-white shadow-md shadow-teal-600/20'
                : 'text-zinc-600 dark:text-zinc-300 hover:bg-white/60 dark:hover:bg-zinc-700/50'
            }`}
          >
            <span>🏠</span>
            <span>{(t.ui as any).mode_rent ?? 'Rent Asset'}</span>
          </button>
          <button
            type="button"
            onClick={() => setSelectedType('announce')}
            className={`py-2.5 px-3 min-h-[46px] rounded-xl text-xs font-black uppercase tracking-wider transition-all flex items-center justify-center gap-2 cursor-pointer ${
              selectedType === 'announce'
                ? 'bg-indigo-600 text-white shadow-md shadow-indigo-600/20'
                : 'text-zinc-600 dark:text-zinc-300 hover:bg-white/60 dark:hover:bg-zinc-700/50'
            }`}
          >
            <span>📢</span>
            <span>Announce / Opportunity</span>
          </button>
        </div>
      </section>

      {/* ── STEP 2: PRODUCT / SUBJECT NAME FIRST + LIVE CLASSIFIER ── */}
      <section className="space-y-3 p-4 sm:p-5 rounded-3xl bg-gradient-to-br from-blue-50/70 via-white to-slate-50 dark:from-zinc-900 dark:via-zinc-900 dark:to-zinc-950 border border-blue-200/80 dark:border-zinc-800 shadow-sm">
        <div className="space-y-2">
          <div>
            <p className="text-xs font-black uppercase tracking-wider text-zinc-700 dark:text-zinc-200">
              {locale === 'am' ? 'ምን እያስተዋወቁ ነው?' : locale === 'om' || locale === 'or' ? 'Maal beeksisaa jirtu?' : locale === 'ti' ? 'እንታይ ተዋዕውዑ ኣለኹም?' : 'What are you promoting?'}
            </p>
            <p className="text-[11px] text-zinc-500 dark:text-zinc-400">
              {locale === 'am' ? 'የምድብ ስርዓቱን ከመሸጥ፣ ከማከራየት ወይም ከማስታወቅ ተግባር በተለይ ይምረጡ።' : locale === 'om' || locale === 'or' ? 'Ramaddii wantaa fi gosa beeksisa (gurguruu, kireessuu ykn beeksisuu) adda baasaa filadhu.' : locale === 'ti' ? 'ምድብ ካብ ተግባር ምሻጥ፣ ምክራይ ወይ ምውጋዕ ብተፈላለየ ምረጹ።' : 'Select the subject system separately from sell, rent, or announce activity.'}
            </p>
          </div>
          <div className="flex gap-2 overflow-x-auto no-scrollbar pb-1">
            {CLASSIFICATION_SYSTEMS.map(system => {
              const active = classificationSystemCode === system.code;
              return (
                <button
                  key={system.code}
                  type="button"
                  onClick={() => {
                    if (classificationSystemCode === system.code) return;
                    setClassificationSystemCode(system.code);
                    setManualCategoryOverride(false);
                    setManualCategoryLocked(false);
                    setManualCategoryName('');
                    setManualBreadcrumbs([]);
                    setClassification(null);
                    setDrillStack([]);
                    setApplicableAttributes([]);
                    setForm(f => ({
                      ...f,
                      category_id: '',
                      category_hierarchy_id: null,
                      concept_id: null,
                      placement_id: null,
                      canonical_entity_id: null,
                      subcategory: '',
                    }));
                  }}
                  className={`flex items-center gap-1.5 px-3 py-2 rounded-xl whitespace-nowrap text-xs font-bold border transition-colors cursor-pointer ${active
                    ? 'border-[#1769E0] bg-[#1769E0] text-white shadow-sm'
                    : 'border-zinc-200 dark:border-zinc-700 bg-white dark:bg-zinc-900 text-zinc-600 dark:text-zinc-300 hover:border-[#1769E0]'
                    }`}
                >
                  <span>{system.icon}</span>
                  <span>{getClassificationSystemName(system.code, locale)}</span>
                </button>
              );
            })}
          </div>
        </div>
        <div className="flex flex-wrap items-center justify-between gap-2">
          <div className="flex items-center gap-2">
            <span className="w-6 h-6 rounded-full bg-[#1769E0] text-white text-xs font-black flex items-center justify-center shrink-0">2</span>
            <div>
              <h2 className="text-sm font-black text-zinc-900 dark:text-white">
                {isAnnouncement ? 'What would you like to announce?' : 'Enter Product, Asset, or Subject Name'}
              </h2>
              <p className="text-[11px] text-zinc-500 dark:text-zinc-400">
                {isAnnouncement
                  ? 'Write naturally (e.g., "We need a plumber", "Electrician available for work", "We are hiring accountants"). HUNTIQ detects intent & loads only relevant filters.'
                  : 'Write in English, አማርኛ, Afaan Oromo, or ትግርኛ — we classify it automatically without altering your title.'}
              </p>
            </div>
          </div>
          <button
            type="button"
            onClick={() => setShowCatalogModal(true)}
            className="text-xs font-bold text-[#1769E0] dark:text-[#38A5FF] bg-blue-50 dark:bg-blue-950/40 hover:bg-blue-100 dark:hover:bg-blue-900/50 px-3 py-1.5 rounded-xl border border-blue-200 dark:border-blue-800/60 flex items-center gap-1.5 cursor-pointer shrink-0"
          >
            <BookOpen size={13} />
            <span>Browse All 20,500+ Catalog (A–Z)</span>
          </button>
        </div>

        <Input
          required
          label={isAnnouncement ? 'What would you like to announce? (Job, Service, Availability, Opportunity, Event)' : isRental ? 'Rentable Property or Asset Name' : t.ui.product_title}
          placeholder={titleExamples}
          value={form.title}
          onChange={e => {
            setManualCategoryLocked(false);
            setManualCategoryOverride(false);
            setManualSubtypeLocked(false);
            setDrillStack([]);
            setClassification(null);
            setManualCategoryName('');
            setManualBreadcrumbs([]);
            setForm(f => ({
              ...f,
              title: e.target.value,
              category_id: '',
              category_hierarchy_id: null,
              concept_id: null,
              placement_id: null,
              canonical_entity_id: null,
              subcategory: '',
            }));
          }}
        />

        {/* Step 3 Inline Intelligence Panel */}
        {(classifying || classification || form.category_hierarchy_id) && (
          <div className="p-3.5 rounded-2xl bg-white dark:bg-zinc-900 border border-zinc-200 dark:border-zinc-800 space-y-3">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <div className="flex items-center gap-2 text-xs font-bold text-zinc-700 dark:text-zinc-200">
                <Cpu size={14} className="text-[#1769E0]" />
                <span>Intelligent Classification</span>
                {classifying && <span className="text-[11px] font-medium text-[#1769E0] animate-pulse">Analyzing...</span>}
              </div>
              <div className="flex flex-wrap items-center gap-1.5 text-[10px] font-bold">
                {classification?.detected_language && (
                  <span className="px-2 py-0.5 rounded-full bg-zinc-100 dark:bg-zinc-800 text-zinc-700 dark:text-zinc-300 uppercase">
                    Lang: {classification.detected_language}
                  </span>
                )}
                {classification?.confidence_tier && (
                  <span
                    className={`px-2 py-0.5 rounded-full uppercase ${
                      classification.confidence_tier === 'HIGH'
                        ? 'bg-emerald-100 text-emerald-700 dark:bg-emerald-950/50 dark:text-emerald-300'
                        : classification.confidence_tier === 'MEDIUM'
                        ? 'bg-amber-100 text-amber-700 dark:bg-amber-950/50 dark:text-amber-300'
                        : 'bg-zinc-100 text-zinc-600 dark:bg-zinc-800 dark:text-zinc-400'
                    }`}
                  >
                    {classification.confidence_tier} Match
                  </span>
                )}
              </div>
            </div>

            {/* Typo suggestion (never mutates title silently) */}
            {classification?.suggested_correction && (
              <div className="p-2.5 rounded-xl bg-amber-50 dark:bg-amber-950/30 border border-amber-200 dark:border-amber-800/60 flex flex-wrap items-center justify-between gap-2 text-xs text-amber-900 dark:text-amber-200">
                <div className="flex items-center gap-1.5">
                  <Info size={14} className="shrink-0" />
                  <span>
                    Possible typo detected — classified as <strong>{classification.suggested_correction}</strong> while keeping your exact title.
                  </span>
                </div>
                <button
                  type="button"
                  onClick={() => setForm(f => ({ ...f, title: classification.suggested_correction! }))}
                  className="text-[11px] font-bold px-2 py-1 rounded-lg bg-amber-200/70 dark:bg-amber-800/60 hover:bg-amber-300/70 cursor-pointer"
                >
                  Use &ldquo;{classification.suggested_correction}&rdquo;
                </button>
              </div>
            )}

            {/* Resolved Breadcrumb + Entity + Brand/Model */}
            {breadcrumbsToRender.length > 0 && (
              <div className="flex flex-wrap items-center gap-1 text-xs font-semibold text-zinc-700 dark:text-zinc-300">
                {breadcrumbsToRender.map((b, i) => (
                  <span key={b.id} className="flex items-center gap-1">
                    {i > 0 && <ChevronRight size={12} className="text-zinc-400" />}
                    <button
                      type="button"
                      onClick={() => applyCategorySelection(b.id, b.name, breadcrumbsToRender.slice(0, i + 1))}
                      className="hover:text-[#1769E0] hover:underline cursor-pointer"
                    >
                      {b.name}
                    </button>
                  </span>
                ))}
                {activeCategoryLabel &&
                  !breadcrumbsToRender.some(b => b.id === form.category_hierarchy_id) && (
                    <>
                      <ChevronRight size={12} className="text-zinc-400" />
                      <span className="text-[#1769E0] font-bold">{activeCategoryLabel}</span>
                    </>
                  )}
              </div>
            )}

            {(classification?.canonical_entity || classification?.detected_brand || classification?.detected_model) && (
              <div className="flex flex-wrap gap-1.5 text-[11px]">
                {classification.canonical_entity && (
                  <span className="px-2.5 py-1 rounded-xl bg-blue-50 dark:bg-blue-950/40 text-blue-800 dark:text-blue-200 border border-blue-200/70 dark:border-blue-800/50 font-semibold flex items-center gap-1">
                    <Tag size={11} /> Concept: {classification.canonical_entity.canonical_name_en}
                    {classification.canonical_entity.canonical_name_am ? ` (${classification.canonical_entity.canonical_name_am})` : ''}
                  </span>
                )}
                {classification.detected_brand && (
                  <span className="px-2.5 py-1 rounded-xl bg-purple-50 dark:bg-purple-950/40 text-purple-800 dark:text-purple-200 border border-purple-200/70 dark:border-purple-800/50 font-semibold">
                    Brand: {classification.detected_brand}
                  </span>
                )}
                {classification.detected_model && (
                  <span className="px-2.5 py-1 rounded-xl bg-emerald-50 dark:bg-emerald-950/40 text-emerald-800 dark:text-emerald-200 border border-emerald-200/70 dark:border-emerald-800/50 font-semibold">
                    Model: {classification.detected_model}
                  </span>
                )}
              </div>
            )}

            {/* Cross-category discovery hint — shown when canonical entity has discovery_paths */}
            {classification?.canonical_entity && (classification?.discovery_paths?.length ?? 0) > 0 && (
              <div className="flex items-start gap-2 px-3 py-2.5 rounded-xl bg-teal-50 dark:bg-teal-950/30 border border-teal-200 dark:border-teal-800/50 text-[11px] text-teal-800 dark:text-teal-200">
                <Layers size={13} className="shrink-0 mt-0.5 text-teal-500" />
                <span>
                  <span className="font-black">Auto-listed in multiple categories: </span>
                  your listing will appear in{' '}
                  <span className="font-semibold">
                    {classification.discovery_paths!.slice(0, 4).map((p: any, i: number) => (
                      <span key={i}>
                        {i > 0 && ', '}
                        {p.path_label || p.target_category_name || p.relationship_type?.replace(/_/g, ' ')}
                      </span>
                    ))}
                    {(classification.discovery_paths!.length > 4) && ` +${classification.discovery_paths!.length - 4} more`}
                  </span>
                  {' '}automatically — no extra steps needed.
                </span>
              </div>
            )}

            {/* Intelligent Announcement Subtype Recommendation & Switcher */}
            {isAnnouncement && (classification?.announcement_subtype || ANNOUNCEMENT_KINDS.length > 0) && (
              <div className="p-3 rounded-xl bg-indigo-50/70 dark:bg-indigo-950/30 border border-indigo-200 dark:border-indigo-800/50 space-y-2">
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <span className="text-xs font-black text-indigo-800 dark:text-indigo-200">
                    Detected Subtype: {classification?.announcement_subtype_label || (announcementSubtype ? announcementSubtype.replace(/_/g, ' ') : 'Select announcement type')}
                  </span>
                  {manualSubtypeLocked && (
                    <button
                      type="button"
                      onClick={() => setManualSubtypeLocked(false)}
                      className="text-[11px] font-bold text-indigo-600 dark:text-indigo-300 hover:underline cursor-pointer"
                    >
                      Auto-detect again
                    </button>
                  )}
                </div>
                <div className="flex flex-wrap gap-1.5">
                  {(classification?.recommended_subtypes && classification.recommended_subtypes.length > 0
                    ? classification.recommended_subtypes.map(s => ({ value: s.code, label: s.label_en }))
                    : ANNOUNCEMENT_KINDS.map(k => ({ value: k.value, label: k.label }))
                  ).map(opt => {
                    const activeSubCode = announcementSubtype || classification?.announcement_subtype;
                    const isSelected = activeSubCode === opt.value;
                    return (
                      <button
                        key={opt.value}
                        type="button"
                        onClick={() => {
                          setManualSubtypeLocked(true);
                          setAnnouncementSubtype(opt.value);
                          setForm(f => ({ ...f, subcategory: opt.value }));
                        }}
                        className={`px-2.5 py-1 rounded-xl text-xs font-bold border transition-all cursor-pointer ${
                          isSelected
                            ? 'bg-indigo-600 text-white border-indigo-600 shadow-xs'
                            : 'bg-white dark:bg-zinc-800 text-zinc-700 dark:text-zinc-200 border-zinc-200 dark:border-zinc-700 hover:border-indigo-400'
                        }`}
                      >
                        {opt.label}
                      </button>
                    );
                  })}
                </div>
              </div>
            )}

            {/* Low-confidence or ambiguous matches require an explicit seller choice. */}
            {needsCategoryConfirmation && (
              <div className="p-3 rounded-xl bg-orange-50/80 dark:bg-orange-950/20 border border-orange-200 dark:border-orange-800/50 space-y-2">
                <div className="flex items-center gap-1.5 text-xs font-bold text-orange-800 dark:text-orange-200">
                  <AlertTriangle size={14} />
                  <span>{classification?.clarification_prompt || 'Choose the correct category suggestion to confirm it.'}</span>
                </div>
                <div className="flex flex-wrap gap-1.5">
                  {categorySuggestions.map(suggestion => (
                    <button
                      key={suggestion.id}
                      type="button"
                      onClick={() => applyCategorySelection(suggestion.id, suggestion.label, suggestion.breadcrumbs)}
                      className={`px-2.5 py-1.5 rounded-xl text-xs font-semibold border cursor-pointer ${
                        form.category_hierarchy_id === suggestion.id
                          ? 'bg-[#1769E0] text-white border-[#1769E0]'
                          : 'bg-white dark:bg-zinc-800 text-zinc-700 dark:text-zinc-200 border-zinc-200 dark:border-zinc-700 hover:border-[#1769E0]'
                      }`}
                    >
                      {suggestion.label}
                    </button>
                  ))}
                </div>
              </div>
            )}

            {/* ── Smart Drill-Down Wizard ──────────────────────────────────────
                Shows chips for the current drill level. If the user is drilling
                (activeDrillChips set), those chips replace the initial subtypes.
                Each chip tap calls applyCategorySelection which either:
                  - pushes another chip layer if the category has children
                  - locks the category if it is a leaf
                A "← Back" button steps up one level.
            ─────────────────────────────────────────────────────────────────── */}
            {!isAnnouncement && (activeDrillChips || (classification?.subtypes?.length ?? 0) > 0) && (
              <div className="space-y-1.5 pt-1">
                <div className="flex items-center justify-between gap-2">
                  <p className="text-[11px] font-bold uppercase tracking-wider text-zinc-500">
                    {activeDrillChips
                      ? `Select from: ${drillStack[drillStack.length - 1]?.name ?? 'subcategory'}`
                      : 'Select Specific Type'}
                  </p>
                  {drillStack.length > 0 && (
                    <button
                      type="button"
                      onClick={drillBack}
                      className="text-[11px] font-bold text-[#1769E0] hover:underline flex items-center gap-1 cursor-pointer"
                    >
                      ← Back
                    </button>
                  )}
                </div>

                {drillLoading ? (
                  <div className="text-[11px] text-zinc-400 animate-pulse px-1">Loading subcategories…</div>
                ) : (
                  <div className="flex flex-wrap gap-1.5">
                    {(activeDrillChips ?? classification!.subtypes!).map((sub: any) => {
                      const subId = sub.id;
                      const subName = sub.name || sub.name_en || '';
                      const isSelected = form.category_hierarchy_id === subId;
                      const isLeaf = sub.is_leaf ?? false;
                      return (
                        <button
                          key={subId}
                          type="button"
                          onClick={() => applyCategorySelection(subId, subName)}
                          className={`px-2.5 py-1.5 rounded-xl text-xs font-semibold border flex items-center gap-1 transition-all cursor-pointer ${
                            isSelected && manualCategoryLocked
                              ? 'bg-[#1769E0] text-white border-[#1769E0] shadow-xs'
                              : 'bg-zinc-50 dark:bg-zinc-800 text-zinc-700 dark:text-zinc-200 border-zinc-200 dark:border-zinc-700 hover:border-[#1769E0]'
                          }`}
                        >
                          {isSelected && manualCategoryLocked && <Check size={12} />}
                          <span>{subName}</span>
                          {/* Show arrow if non-leaf, checkmark if leaf and selected */}
                          {!isLeaf && <span className="text-zinc-400 text-[10px]">›</span>}
                        </button>
                      );
                    })}
                  </div>
                )}

                {/* Leaf locked confirmation */}
                {manualCategoryLocked && (
                  <div className="flex items-center gap-1.5 text-[11px] text-emerald-700 dark:text-emerald-300 font-semibold pt-0.5">
                    <Check size={12} />
                    <span>Category confirmed: <strong>{activeCategoryLabel}</strong></span>
                    <button
                      type="button"
                      onClick={() => { setManualCategoryLocked(false); setDrillStack([]); }}
                      className="ml-1 text-zinc-400 hover:text-zinc-700 dark:hover:text-zinc-200 font-normal underline cursor-pointer"
                    >
                      Change
                    </button>
                  </div>
                )}
              </div>
            )}

            {/* Manual Tree Override */}
            <div className="flex flex-wrap items-center justify-between gap-2 pt-1 border-t border-zinc-100 dark:border-zinc-800">
              <span className="text-[11px] text-zinc-500">
                Selected Category: <strong className="text-zinc-800 dark:text-zinc-200">{activeCategoryLabel || 'None yet'}</strong>
              </span>
              <div className="flex items-center gap-3">
                <button
                  type="button"
                  onClick={() => setShowCatalogModal(true)}
                  className="text-[11px] font-semibold text-[#1769E0] hover:underline flex items-center gap-1 cursor-pointer"
                >
                  <Search size={11} /> Search 20k Catalog
                </button>
                <button
                  type="button"
                  onClick={() => setShowAdvancedTree(v => !v)}
                  className="text-[11px] font-semibold text-zinc-600 dark:text-zinc-400 hover:underline flex items-center gap-1 cursor-pointer"
                >
                  <Layers size={11} /> {showAdvancedTree ? 'Hide Tree' : 'Hierarchy Tree'}
                </button>
                {manualCategoryOverride && (
                  <button
                    type="button"
                    onClick={() => {
                      setManualCategoryOverride(false);
                      setManualCategoryLocked(false);
                      setDrillStack([]);
                      setClassification(null);
                      setManualCategoryName('');
                      setManualBreadcrumbs([]);
                      setForm(f => ({
                        ...f,
                        category_id: '',
                        category_hierarchy_id: null,
                        concept_id: null,
                        placement_id: null,
                        canonical_entity_id: null,
                        subcategory: '',
                      }));
                    }}
                    className="text-[11px] font-semibold text-zinc-600 dark:text-zinc-400 hover:underline cursor-pointer"
                  >
                    Use title suggestion
                  </button>
                )}
              </div>
            </div>

            {showAdvancedTree && (
              <div className="pt-2">
                <CategoryTreeSelector
                  value={form.category_hierarchy_id ?? undefined}
                  language={locale}
                  onChange={(id, node: CategoryNode) => {
                    if (id) applyCategorySelection(id, node?.name_en || '');
                  }}
                  schemeCode={classificationSystemCode}
                  placeholder="Navigate hierarchy..."
                />
              </div>
            )}
          </div>
        )}
      </section>

      {/* ── STEP 4: DYNAMIC CATEGORY ATTRIBUTES ── */}
      {applicableAttributes.length > 0 && (
        <section className="p-4 sm:p-5 rounded-3xl border border-zinc-200 dark:border-zinc-700/80 bg-zinc-50/70 dark:bg-zinc-900/60 space-y-3">
          <div className="flex items-center justify-between gap-2">
            <div className="flex items-center gap-2">
              <span className="w-6 h-6 rounded-full bg-[#1769E0] text-white text-xs font-black flex items-center justify-center shrink-0">3</span>
              <div>
                <h3 className="text-sm font-black text-zinc-900 dark:text-white">
                  Category Specifications
                </h3>
                <p className="text-[11px] text-zinc-500">
                  Tailored specifications for {activeCategoryLabel || 'your listing'} ({applicableAttributes.length} fields)
                </p>
              </div>
            </div>
          </div>

          {/* Optional Custom Model Name refinement */}
          <Input
            label="Specific Model / Edition (Optional)"
            placeholder="e.g., Galaxy S25 Ultra, Toyota Vitz 2018, RTX 4060 Build"
            value={form.custom_model_name}
            onChange={e => setForm(f => ({ ...f, custom_model_name: e.target.value }))}
          />

          <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
            {[...applicableAttributes]
              .sort((a, b) => a.display_order - b.display_order)
              .map(attr => renderAttributeInput(attr))}
          </div>
        </section>
      )}

      {/* ── STEP 5: ACTIVITY PRICING, CONDITION, DESCRIPTION & LOCATION ── */}
      <section className="space-y-4 p-4 sm:p-5 rounded-3xl border border-zinc-200 dark:border-zinc-800 bg-white dark:bg-zinc-900/40">
        <div className="flex items-center gap-2">
          <span className="w-6 h-6 rounded-full bg-[#1769E0] text-white text-xs font-black flex items-center justify-center shrink-0">
            {applicableAttributes.length > 0 ? '4' : '3'}
          </span>
          <h3 className="text-sm font-black text-zinc-900 dark:text-white">
            {isAnnouncement ? 'Announcement Details & Terms' : isRental ? 'Rental Rate, Period & Terms' : 'Price, Condition & Description'}
          </h3>
        </div>

        {isAnnouncement ? (
          <div className="p-4 rounded-2xl bg-indigo-50/50 dark:bg-indigo-950/20 border border-indigo-200/70 dark:border-indigo-800/50 space-y-3">
            <Select
              label="Announcement / Opportunity Subtype"
              value={announcementSubtype || form.subcategory || 'service_announcement'}
              onChange={e => {
                setManualSubtypeLocked(true);
                setAnnouncementSubtype(e.target.value);
                setForm(f => ({ ...f, subcategory: e.target.value }));
              }}
            >
              {ANNOUNCEMENT_KINDS.map(k => (
                <option key={k.value} value={k.value}>{k.label}</option>
              ))}
            </Select>
            <label className="flex items-center gap-2 text-xs font-bold text-zinc-700 dark:text-zinc-200 cursor-pointer">
              <input
                type="checkbox"
                checked={isFreeOrInquiry}
                onChange={e => setIsFreeOrInquiry(e.target.checked)}
                className="w-4 h-4 rounded text-indigo-600 focus:ring-indigo-600"
              />
              <span>Contact to Discuss / Negotiable Salary / Public Info (No fixed price)</span>
            </label>
            {!isFreeOrInquiry && (
              <Input
                type="number"
                label="Salary / Budget / Rate (ETB) (Optional)"
                placeholder="e.g. 25000"
                value={form.price}
                onChange={e => setForm(f => ({ ...f, price: e.target.value }))}
                min={0}
              />
            )}
          </div>
        ) : isRental ? (
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
            <Input
              required
              type="number"
              label={`Rental Rate (ETB)`}
              placeholder="e.g., 15000"
              value={rentalForm.rental_price}
              onChange={e => setRentalForm(f => ({ ...f, rental_price: e.target.value }))}
              min={1}
            />
            <Select
              label="Billing / Rental Period Unit"
              value={rentalForm.rental_duration_unit}
              onChange={e => setRentalForm(f => ({ ...f, rental_duration_unit: e.target.value as any }))}
            >
              {RENTAL_UNITS.map(u => (
                <option key={u.value} value={u.value}>{u.label}</option>
              ))}
            </Select>
            <Input
              required
              type="number"
              label={`Minimum Rental Duration (${rentalForm.rental_duration_unit}s)`}
              placeholder="e.g., 1"
              value={rentalForm.rental_duration_value}
              onChange={e => setRentalForm(f => ({ ...f, rental_duration_value: e.target.value }))}
              min={1}
            />
            <Input
              type="number"
              label="Security Deposit (ETB) (Optional)"
              placeholder="e.g., 5000"
              value={rentalForm.deposit}
              onChange={e => setRentalForm(f => ({ ...f, deposit: e.target.value }))}
              min={0}
            />
            <div className="sm:col-span-2">
              <Input
                type="date"
                label="Available From"
                value={rentalForm.available_from}
                onChange={e => setRentalForm(f => ({ ...f, available_from: e.target.value }))}
              />
            </div>
          </div>
        ) : (
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
            <Input
              required
              type="number"
              label={`${t.ui.price} (ETB)`}
              placeholder="Price in ETB"
              value={form.price}
              onChange={e => setForm(f => ({ ...f, price: e.target.value }))}
              min={1}
            />
            <Select
              label={t.ui.condition}
              value={form.condition}
              onChange={e => setForm(f => ({ ...f, condition: e.target.value }))}
            >
              {CONDITIONS.map(c => (
                <option key={c} value={c}>{condLabel(c)}</option>
              ))}
            </Select>
          </div>
        )}

        {isRental && (
          <Select
            label={t.ui.condition}
            value={form.condition}
            onChange={e => setForm(f => ({ ...f, condition: e.target.value }))}
          >
            {CONDITIONS.map(c => (
              <option key={c} value={c}>{condLabel(c)}</option>
            ))}
          </Select>
        )}

        {/* Concise Description + 4-Language AI Translation */}
        <div className="flex flex-col gap-1.5">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <label className={lbl}>
              {isAnnouncement ? 'Summary / Key Highlights' : t.ui.description} <span className="text-red-500">*</span>
            </label>
            <div className="flex items-center gap-2">
              <span
                className={`text-[11px] font-bold px-2 py-0.5 rounded-full border ${
                  descValid
                    ? 'bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-emerald-950/40 dark:text-emerald-300 dark:border-emerald-800'
                    : descLength > maxDescLetters
                    ? 'bg-red-50 text-red-600 border-red-200 dark:bg-red-950/40 dark:text-red-400 dark:border-red-800'
                    : 'bg-zinc-100 text-zinc-500 border-zinc-200 dark:bg-zinc-800 dark:text-zinc-400 dark:border-zinc-700'
                }`}
              >
                {descLength}/{maxDescLetters} {locale === 'am' ? 'ፊደላት' : 'letters'} {descValid ? '✓' : ''}
              </span>
              <button
                type="button"
                onClick={handleAutoTranslate}
                disabled={translating}
                className="text-[11px] font-bold text-[#1769E0] dark:text-[#38A5FF] hover:underline flex items-center gap-1 cursor-pointer disabled:opacity-50"
              >
                <Globe size={12} />
                {translating ? 'Translating...' : 'Preview 4 Languages'}
              </button>
            </div>
          </div>
          <textarea
            className={`${cls} min-h-[76px] resize-y`}
            rows={isAnnouncement ? 4 : 2}
            maxLength={maxDescLetters}
            required
            placeholder={isAnnouncement ? 'Describe the opportunity, requirements, schedule, or service clearly (max 500 letters)' : 'Short summary (max 20 letters)'}
            value={form.description}
            onChange={e => setForm(f => ({ ...f, description: e.target.value }))}
          />
          {translations && (
            <div className="mt-1 p-3 bg-blue-50/70 dark:bg-blue-950/30 border border-blue-200/80 dark:border-blue-800/60 rounded-2xl space-y-2">
              <div className="flex items-center justify-between">
                <span className="text-xs font-bold text-blue-900 dark:text-blue-300 flex items-center gap-1.5">
                  <Globe size={13} className="text-[#1769E0]" />
                  <span>4 Ethiopian National Languages Preview</span>
                </span>
                <button type="button" onClick={() => setTranslations(null)} className="text-[11px] text-zinc-400 hover:text-zinc-600 cursor-pointer">
                  ✕
                </button>
              </div>
              <div className="grid grid-cols-1 sm:grid-cols-2 gap-2 text-[11px]">
                <div className="p-2 bg-white dark:bg-zinc-800 rounded-xl border border-zinc-200 dark:border-zinc-700">
                  <span className="font-bold text-zinc-500 block text-[10px]">English</span>
                  <p className="text-zinc-800 dark:text-zinc-200">{translations.en}</p>
                </div>
                <div className="p-2 bg-white dark:bg-zinc-800 rounded-xl border border-zinc-200 dark:border-zinc-700">
                  <span className="font-bold text-zinc-500 block text-[10px]">Amharic (አማርኛ)</span>
                  <p className="text-zinc-800 dark:text-zinc-200">{translations.am}</p>
                </div>
                <div className="p-2 bg-white dark:bg-zinc-800 rounded-xl border border-zinc-200 dark:border-zinc-700">
                  <span className="font-bold text-zinc-500 block text-[10px]">Afaan Oromo</span>
                  <p className="text-zinc-800 dark:text-zinc-200">{translations.or}</p>
                </div>
                <div className="p-2 bg-white dark:bg-zinc-800 rounded-xl border border-zinc-200 dark:border-zinc-700">
                  <span className="font-bold text-zinc-500 block text-[10px]">Tigrinya (ትግርኛ)</span>
                  <p className="text-zinc-800 dark:text-zinc-200">{translations.ti}</p>
                </div>
              </div>
            </div>
          )}
        </div>

        {/* Location */}
        <div className="flex flex-col gap-1">
          <label className={lbl}>{t.ui.location_label}</label>
          <LocationSelector
            onChange={handleLocationChange}
            searchable
            showPrecise
            showCoords={true}
            enableGpsAutofill={true}
            defaultValue={product ? {
              region: product.location?.region,
              zone: product.location?.zone,
              subcity: product.location?.subcity,
              woreda: product.location?.woreda,
              kebele: product.kebele,
              specific_area: product.specific_area,
              latitude: product.latitude,
              longitude: product.longitude,
              location_hierarchy_id: product.location_hierarchy_id,
            } : {}}
          />
        </div>

        {/* Publisher Role & Transparency */}
        <div className="space-y-2 p-3.5 rounded-2xl bg-zinc-50 dark:bg-zinc-800/50 border border-zinc-200 dark:border-zinc-700/60">
          <label className="block text-xs font-black uppercase tracking-wider text-zinc-700 dark:text-zinc-300">
            Publisher Role &amp; Transparency
          </label>
          <div className="grid grid-cols-2 sm:grid-cols-5 gap-2">
            {[
              { id: 'owner', label: 'Direct Owner' },
              { id: 'authorized_seller', label: 'Authorized Merchant' },
              { id: 'broker_agent', label: 'Broker / Agent' },
              { id: 'representative', label: 'Representative' },
              { id: 'government_officer', label: 'Org / Official' },
            ].map(r => (
              <button
                key={r.id}
                type="button"
                onClick={() => {
                  setPublisherRole(r.id as any);
                  if (r.id === 'broker_agent' || r.id === 'representative') {
                    setBrokerageDisclosureAgreed(true);
                  }
                }}
                className={`p-2 rounded-xl text-[11px] font-bold border text-center transition-all cursor-pointer ${
                  publisherRole === r.id
                    ? 'border-[#1769E0] bg-[#1769E0]/10 text-[#1769E0] dark:text-[#38A5FF]'
                    : 'border-zinc-200 dark:border-zinc-700 text-zinc-600 dark:text-zinc-400'
                }`}
              >
                {r.label}
              </button>
            ))}
          </div>
        </div>

        {/* External Reference / Profile Links (Open for all Announcements, or Gold / Premium Merchants) */}
        {(isAnnouncement || (tierLoaded && (sellerTier === 'gold' || sellerTier === 'premium'))) ? (
          <div className={`border rounded-2xl p-4 space-y-3 ${
            isAnnouncement
              ? 'border-indigo-300 dark:border-indigo-700/60 bg-indigo-50/40 dark:bg-indigo-950/20'
              : 'border-amber-300 dark:border-amber-700/60 bg-amber-50/40 dark:bg-amber-950/20'
          }`}>
            <div className="flex flex-wrap items-center justify-between gap-2">
              <span className={`text-xs font-black uppercase tracking-wider flex items-center gap-1.5 ${
                isAnnouncement ? 'text-indigo-800 dark:text-indigo-300' : 'text-amber-800 dark:text-amber-300'
              }`}>
                <Globe size={14} /> {isAnnouncement ? 'External Profile, Portfolio & Application Links (Optional)' : `${sellerTier} Portfolio & Channels`}
              </span>
              {isAnnouncement && (
                <span className="text-[10px] font-bold text-indigo-700 dark:text-indigo-300 bg-white dark:bg-zinc-900 px-2 py-0.5 rounded-full border border-indigo-200 dark:border-indigo-800">
                  Available to all users
                </span>
              )}
            </div>

            {isAnnouncement && (
              <p className="text-[11px] text-zinc-600 dark:text-zinc-400">
                Include your LinkedIn, portfolio, official website, or application URL. Links are checked for safe https:// or http:// format only.
              </p>
            )}

            <div className="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
              <Input
                type="url"
                label={isAnnouncement ? 'Official Company / Event Website' : 'Website / Portfolio URL'}
                placeholder="https://example.com"
                value={customURL}
                onChange={e => setCustomURL(e.target.value)}
              />
              {isAnnouncement && (
                <>
                  <Input
                    type="url"
                    label="LinkedIn Profile / Job Post"
                    placeholder="https://linkedin.com/in/your-profile"
                    value={socialLinkedin}
                    onChange={e => setSocialLinkedin(e.target.value)}
                  />
                  <Input
                    type="url"
                    label="Portfolio / CV / Work Samples"
                    placeholder="https://portfolio.example.com"
                    value={socialPortfolio}
                    onChange={e => setSocialPortfolio(e.target.value)}
                  />
                  <Input
                    type="url"
                    label="Application / Registration URL"
                    placeholder="https://careers.example.com/apply"
                    value={socialApplicationUrl}
                    onChange={e => setSocialApplicationUrl(e.target.value)}
                  />
                </>
              )}
            </div>

            <div className="grid grid-cols-1 sm:grid-cols-3 gap-2">
              <Input type="text" label="Telegram" placeholder="@channel" value={socialTelegram} onChange={e => setSocialTelegram(e.target.value)} />
              <Input type="text" label="YouTube" placeholder="@channel" value={socialYoutube} onChange={e => setSocialYoutube(e.target.value)} />
              <Input type="text" label="TikTok" placeholder="@handle" value={socialTiktok} onChange={e => setSocialTiktok(e.target.value)} />
            </div>
          </div>
        ) : null}

        <ListingFeeSlider
          price={Number(isRental ? rentalForm.rental_price : form.price) || 0}
          tier={sellerTier}
          selectedDays={listingDays}
          onChange={setListingDays}
        />

        <div className="space-y-1.5">
          {isAnnouncement && (
            <p className="text-[11px] font-semibold text-indigo-700 dark:text-indigo-300">
              Poster, brochure, or profile image is optional for Announcements (0 photos required).
            </p>
          )}
          <ImageUploader urls={imageURLs} onChange={setImageURLs} maxImages={maxImages} />
        </div>
      </section>

      {/* ── STEP 6: LIVE PREVIEW & READINESS SUMMARY ── */}
      <section className="p-4 rounded-3xl bg-zinc-50 dark:bg-zinc-900 border border-zinc-200 dark:border-zinc-800 space-y-2.5">
        <div className="flex items-center justify-between gap-2">
          <div className="flex items-center gap-2">
            <CheckCircle2 size={16} className="text-emerald-600 shrink-0" />
            <h4 className="text-xs font-black uppercase tracking-wider text-zinc-700 dark:text-zinc-200">
              Submission Preview
            </h4>
          </div>
          <span className="text-[11px] font-bold uppercase px-2 py-0.5 rounded-full bg-[#1769E0]/10 text-[#1769E0]">
            {selectedType}
          </span>
        </div>
        <div className="grid grid-cols-1 sm:grid-cols-2 gap-2 text-xs text-zinc-600 dark:text-zinc-300">
          <div><span className="text-zinc-400">Title:</span> <strong className="text-zinc-900 dark:text-white">{form.title || '—'}</strong></div>
          <div><span className="text-zinc-400">{isAnnouncement ? 'Subtype:' : 'Category:'}</span> <strong>{isAnnouncement ? (announcementSubtype || classification?.announcement_subtype_label || activeCategoryLabel || '—') : (activeCategoryLabel || '—')}</strong></div>
          <div>
            <span className="text-zinc-400">Rate / Price:</span>{' '}
            <strong>
              {isRental
                ? (rentalForm.rental_price ? `ETB ${Number(rentalForm.rental_price).toLocaleString()} / ${rentalForm.rental_duration_unit}` : '—')
                : isAnnouncement && isFreeOrInquiry
                ? 'Contact / Apply'
                : form.price
                ? `ETB ${Number(form.price).toLocaleString()}`
                : '—'}
            </strong>
          </div>
          <div><span className="text-zinc-400">Images:</span> <strong>{imageURLs.length} / {maxImages}</strong> {isAnnouncement ? '(optional)' : '(min 2)'}</div>
        </div>
      </section>

      {error && (
        <div className="text-red-600 dark:text-red-400 text-xs font-medium bg-red-50 dark:bg-red-900/20 px-3.5 py-2.5 rounded-xl border border-red-200 dark:border-red-800 space-y-2">
          <p>{error}</p>
          {!product && uploadEligibility && !uploadEligibility.can_upload && (
            <Link
              href="/seller/pay?mode=reupload"
              className="inline-flex items-center gap-1.5 font-black text-[#1769E0] hover:underline"
            >
              <CreditCard size={13} /> Go to Upload Fee Payment →
            </Link>
          )}
        </div>
      )}

      <Button
        type="submit"
        size="lg"
        disabled={loading || (!product && Boolean(uploadEligibility && !uploadEligibility.can_upload))}
        className={`w-full min-h-[48px] ${
          isRental
            ? 'bg-teal-600 hover:bg-teal-700'
            : isAnnouncement
            ? 'bg-indigo-600 hover:bg-indigo-700'
            : 'bg-[#1769E0] hover:bg-[#1055BD]'
        }`}
      >
        {loading
          ? t.ui.saving
          : product
          ? t.ui.update_product
          : isRental
          ? 'Publish Rental Listing'
          : isAnnouncement
          ? 'Publish Announcement'
          : t.ui.createProduct}
      </Button>

      <CategoryCatalogModal
        open={showCatalogModal}
        onClose={() => setShowCatalogModal(false)}
        selectedId={form.category_hierarchy_id}
        classificationSystemCode={classificationSystemCode}
        onSelect={(cat: CatalogItem) => {
          applyCategorySelection(cat.id, cat.name_en);
        }}
      />
    </form>
  );
}
