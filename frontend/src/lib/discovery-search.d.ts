export interface DiscoveryLocation {
  location_hierarchy_id?: number;
  region?: string;
  zone?: string;
  subcity?: string;
  woreda?: string;
  latitude?: number;
  longitude?: number;
}

export function buildDiscoverySearchURL(options: {
  query: string;
  location: DiscoveryLocation;
  categoryId?: number | null;
  listingType?: 'all' | 'sale' | 'rent' | 'announce';
}): string;

export function getDiscoveryLocationFilters(searchParams: Pick<URLSearchParams, 'get'>): {
  location_hierarchy_id?: number;
  region?: string;
  zone?: string;
  subcity?: string;
  woreda?: string;
};

export function hasDiscoveryLocation(searchParams: Pick<URLSearchParams, 'get'>): boolean;

export function getDiscoverySearchFilters(searchParams: Pick<URLSearchParams, 'get'>): {
  location_hierarchy_id?: number;
  region?: string;
  zone?: string;
  subcity?: string;
  woreda?: string;
  search?: string;
  category_id?: number;
  category_hierarchy_id?: number;
  listing_type?: 'sale' | 'rent' | 'announce';
};
