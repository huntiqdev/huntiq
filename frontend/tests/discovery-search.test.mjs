import test from 'node:test';
import assert from 'node:assert/strict';
import { buildDiscoverySearchURL, getDiscoveryLocationFilters, getDiscoverySearchFilters, hasDiscoveryLocation } from '../src/lib/discovery-search.mjs';

test('requires a location and allows browsing all available listings there', () => {
  assert.equal(hasDiscoveryLocation(new URLSearchParams('type=sale&category_hierarchy_id=12')), false);
  assert.equal(hasDiscoveryLocation(new URLSearchParams('location_hierarchy_id=0')), false);
  assert.throws(() => buildDiscoverySearchURL({ query: '', location: {} }), /location/);
  assert.throws(() => buildDiscoverySearchURL({ query: 'laptop', location: {} }), /location/);
  assert.throws(() => buildDiscoverySearchURL({ query: '', categoryId: 12, location: {} }), /location/);
  assert.throws(() => buildDiscoverySearchURL({ query: 'laptop', location: { latitude: 0, longitude: 0 } }), /location/);
  assert.throws(() => buildDiscoverySearchURL({ query: '', location: { location_hierarchy_id: 0 } }), /location/);
  assert.throws(() => buildDiscoverySearchURL({ query: '', location: { location_hierarchy_id: 1.5 } }), /location/);

  const url = buildDiscoverySearchURL({ query: '', location: { region: 'Oromia' } });
  const params = new URL(url, 'https://huntiq.test').searchParams;
  assert.equal(params.get('region'), 'Oromia');
  assert.equal(params.has('search'), false);
  assert.deepEqual(getDiscoveryLocationFilters(params), { region: 'Oromia' });
  assert.equal(hasDiscoveryLocation(params), true);
});

test('combines selected taxonomy category, listing type, and exact location hierarchy', () => {
  const url = buildDiscoverySearchURL({
    query: 'refrigerator',
    categoryId: 73,
    listingType: 'sale',
    location: { location_hierarchy_id: 104, region: 'Oromia', zone: 'Bale' },
  });
  const params = new URL(url, 'https://huntiq.test').searchParams;
  assert.equal(params.get('category_hierarchy_id'), '73');
  assert.equal(params.get('type'), 'sale');
  assert.equal(params.get('location_hierarchy_id'), '104');
  assert.equal(params.get('region'), 'Oromia');
  assert.equal(params.get('zone'), 'Bale');
  assert.equal(params.has('search'), false);
  assert.deepEqual(getDiscoveryLocationFilters(params), { location_hierarchy_id: 104 });
  assert.deepEqual(getDiscoverySearchFilters(params), {
    location_hierarchy_id: 104,
    category_id: 73,
    category_hierarchy_id: 73,
    listing_type: 'sale',
  });
});

test('keeps multilingual free-text queries scoped to a selected region', () => {
  const url = buildDiscoverySearchURL({
    query: 'መኖሪያ ቤት',
    listingType: 'rent',
    location: { region: 'Addis Ababa', latitude: 0, longitude: 0 },
  });
  const params = new URL(url, 'https://huntiq.test').searchParams;
  assert.equal(params.get('search'), 'መኖሪያ ቤት');
  assert.equal(params.get('type'), 'rent');
  assert.equal(params.get('region'), 'Addis Ababa');
  assert.equal(params.has('lat'), false);
  assert.equal(params.has('lng'), false);
  assert.deepEqual(getDiscoveryLocationFilters(params), { region: 'Addis Ababa' });
});
