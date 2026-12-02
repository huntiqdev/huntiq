/**
 * Dynamic category taxonomy utilities
 * All categories are fetched from database - NO hardcoded data
 */

interface CategoryLike {
  name?: string;
  name_en?: string;
  name_am?: string;
  name_om?: string;
  name_ti?: string;
  slug?: string;
  i18n?: Record<string, string>;
}

/**
 * PUBLIC_CATEGORY_SLUGS defines the ordered, curated list of root-level category
 * slugs that appear as chips on the public browse bar (/products page).
 *
 * Rules applied:
 *  - Consumer-relevant only: no B2B-only, regulatory, or niche industrial roots
 *  - No duplicates: "vehicles" covers "cars", "transport-mobility", "trucks"
 *  - Logical order: highest-demand first (matches display_order in DB)
 *  - Aviation collapsed: all aviation sub-roots live under "aerospace-defence"
 *  - If a slug is not in this list it is simply not shown as a top-level chip
 *    (it is still fully searchable and accessible by drilling into the tree)
 *
 * To add or remove a chip, edit this list — no other file needs to change.
 */
export const PUBLIC_CATEGORY_SLUGS: string[] = [
  // Primary Products & Goods (SYS_PROD — 14 consolidated families)
  'electronics',
  'vehicles',
  'home',
  'fashion',
  'beauty-personal-care',
  'food-beverage',
  'agriculture',
  'construction-infrastructure',
  'industrial-manufacturing',
  'chemicals-raw-materials',
  'office-workplace-supplies',
  'sports-fitness',
  'arts-culture-heritage',
  'other-miscellaneous',
  // Real Estate & Property (SYS_PRM)
  'property-real-estate',
  // Core Market Verticals & Services (SYS_SRV, SYS_MED, SYS_EMP, SYS_GIG, SYS_OPP)
  'building-trades-construction-contracting',
  'automotive-maintenance-mechanical-trades',
  'communications-media',
  'business-professional-services',
  'finance-insurance',
  'healthcare-medicine',
  'workforce-employment',
  'freelance-gig-services',
  'tenders-business-opportunities',
  'education-training',
  'events-exhibitions',
  'logistics-supply-chain',
  'personal-household-services',
  'cleaning-facility-management',
  'legal-regulatory',
  'tourism-travel',
  'security-protective',
  'waste-management-recycling',
  'community-social-development',
];

/**
 * Resolves the category title in the requested language with proper fallback
 * @param category - Category object from database
 * @param locale - Language code (en, am, om/or, ti)
 * @returns Localized category name or slug as fallback
 */
export function resolveCategoryTitle(
  category: CategoryLike | null | undefined,
  locale: string = 'en'
): string {
  if (!category) return '';

  // Check i18n field first if available
  if (category.i18n && category.i18n[locale]) {
    return category.i18n[locale];
  }

  // Fallback to specific language fields based on locale
  switch (locale) {
    case 'am':
      return category.name_am || category.name || category.name_en || category.slug || '';
    case 'om':
      return category.name_om || category.name || category.name_en || category.slug || '';
    case 'ti':
      return category.name_ti || category.name || category.name_en || category.slug || '';
    case 'en':
    default:
      return category.name_en || category.name || category.slug || '';
  }
}

/**
 * Gets the category name with proper formatting
 * @param category - Category object from database
 * @param locale - Language code
 * @returns Formatted category name
 */
export function getCategoryName(
  category: CategoryLike | null | undefined,
  locale: string = 'en'
): string {
  const title = resolveCategoryTitle(category, locale);
  // Clean up slug formatting if that's what we got
  return title.replace(/_/g, ' ').replace(/-/g, ' ');
}

/**
 * Traverses a category tree to find the full path of ancestor nodes leading to the target
 * @param nodes - Tree of category nodes with optional children
 * @param target - Target ID or slug to locate
 * @returns Array of category nodes in lineage order [root, ..., target]
 */
export function findCategoryPath<T extends { id?: number; slug?: string; children?: T[] }>(
  nodes: T[],
  target?: number | string | null
): T[] {
  if (!target && target !== 0) return [];
  const targetStr = String(target).trim().toLowerCase();
  const targetNum = typeof target === 'number' ? target : (!isNaN(Number(target)) ? Number(target) : undefined);

  for (const node of nodes) {
    const matchId = targetNum !== undefined && node.id === targetNum;
    const matchSlug = node.slug && node.slug.toLowerCase() === targetStr;
    const matchIdStr = node.id !== undefined && String(node.id) === targetStr;

    if (matchId || matchSlug || matchIdStr) {
      return [node];
    }
    if (node.children && node.children.length > 0) {
      const childPath = findCategoryPath(node.children, target);
      if (childPath.length > 0) {
        return [node, ...childPath];
      }
    }
  }
  return [];
}

/**
 * Locates a single category node anywhere in a tree
 */
export function findCategoryNode<T extends { id?: number; slug?: string; children?: T[] }>(
  nodes: T[],
  target?: number | string | null
): T | undefined {
  const path = findCategoryPath(nodes, target);
  return path.length > 0 ? path[path.length - 1] : undefined;
}

/**
 * Returns the category icon only if it is an actual emoji or unicode symbol.
 * Lucide component name strings stored in the DB (e.g. "Smartphone", "Building2",
 * "Sparkles") are ignored — they cannot be rendered as text without importing the
 * component. If you want icons on chips, store actual emoji characters (e.g. "📱")
 * in the category_hierarchy.icon column via the admin screen.
 */
export function getCategoryEmoji(slug: string = '', icon?: string): string {
  if (!icon || icon.trim() === '') return '';
  const v = icon.trim();
  // A Lucide component name is pure ASCII letters/digits (e.g. "Smartphone", "Building2").
  // An emoji or unicode symbol will have at least one non-ASCII character.
  if (/^[A-Za-z0-9]+$/.test(v)) return ''; // it's a component name, not renderable as text
  return v;
}

