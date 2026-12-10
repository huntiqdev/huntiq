const LOCATION_KEYS = ['location_hierarchy_id', 'region', 'zone', 'subcity', 'woreda'];

/** Build a location-scoped discovery URL for the public listing feed. */
export function buildDiscoverySearchURL({ query, location, categoryId, listingType = 'all' }) {
  const search = String(query ?? '').trim();
  const category = Number(categoryId);
  const hasCategory = Number.isInteger(category) && category > 0;
  const selectedLocation = location ?? {};
  const hierarchyId = Number(selectedLocation.location_hierarchy_id);
  const hasHierarchyId = Number.isInteger(hierarchyId) && hierarchyId > 0;
  const hasTextLocation = LOCATION_KEYS.slice(1).some((key) => String(selectedLocation[key] ?? '').trim() !== '');
  const hasLocation = hasHierarchyId || hasTextLocation;
  // No location = browse all (location gate on /products handles the prompt)
  const params = new URLSearchParams();
  if (search && !hasCategory) params.set('search', search);
  if (hasCategory) params.set('category_hierarchy_id', String(category));
  if (listingType && listingType !== 'all') params.set('type', listingType);

  if (hasHierarchyId) {
    params.set('location_hierarchy_id', String(hierarchyId));
    // These values are carried for a readable filter label and drawer state.
    // Results parsing uses the hierarchy ID alone to avoid accidental AND filters.
    for (const key of LOCATION_KEYS.slice(1)) {
      const value = selectedLocation[key];
      if (value !== undefined && value !== '') params.set(key, String(value));
    }
  } else {
    for (const key of LOCATION_KEYS.slice(1)) {
      const value = selectedLocation[key];
      if (value !== undefined && value !== '') params.set(key, String(value));
    }
  }
  return `/products?${params.toString()}`;
}

/** Resolve location filters without AND-ing descriptive fields with a hierarchy ID. */
/** @param {Pick<URLSearchParams, 'get'>} searchParams
 * @returns {{location_hierarchy_id?: number, region?: string, zone?: string, subcity?: string, woreda?: string}}
 */
export function getDiscoveryLocationFilters(searchParams) {
  const hierarchyId = Number(searchParams.get('location_hierarchy_id'));
  if (Number.isInteger(hierarchyId) && hierarchyId > 0) {
    return { location_hierarchy_id: hierarchyId };
  }
  const filters = {};
  for (const key of LOCATION_KEYS.slice(1)) {
    const value = searchParams.get(key);
    if (value) filters[key] = value;
  }
  return filters;
}

/** Public listing feeds require an explicit hierarchy or geographic text filter. */
export function hasDiscoveryLocation(searchParams) {
  return Object.keys(getDiscoveryLocationFilters(searchParams)).length > 0;
}

/** @param {Pick<URLSearchParams, 'get'>} searchParams
 * @returns {{location_hierarchy_id?: number, region?: string, zone?: string, subcity?: string, woreda?: string, search?: string, category_id?: number, category_hierarchy_id?: number, listing_type?: 'sale' | 'rent' | 'announce'}}
 */
export function getDiscoverySearchFilters(searchParams) {
  const filters = getDiscoveryLocationFilters(searchParams);
  const query = searchParams.get('search') || searchParams.get('q');
  if (query) filters.search = query;

  const categoryID = Number(searchParams.get('category_hierarchy_id') || searchParams.get('category_id'));
  if (Number.isInteger(categoryID) && categoryID > 0) {
    filters.category_id = categoryID;
    filters.category_hierarchy_id = categoryID;
  }

  const type = searchParams.get('type') || searchParams.get('listing_type');
  if (type === 'sale' || type === 'rent' || type === 'announce') filters.listing_type = type;
  return filters;
}
