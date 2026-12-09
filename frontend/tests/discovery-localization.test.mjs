import test from 'node:test';
import assert from 'node:assert/strict';
import { readFile } from 'node:fs/promises';
import { fileURLToPath } from 'node:url';

const localeDir = fileURLToPath(new URL('../src/lib/language/', import.meta.url));
const required = [
  'home_discovery_title',
  'home_discovery_description',
  'home_discovery_need_label',
  'home_discovery_location_label',
  'home_discovery_submit',
  'home_discovery_privacy_note',
];

test('home discovery has localized copy in all supported languages', async () => {
  const english = JSON.parse(await readFile(`${localeDir}/en.json`, 'utf8')).ui;
  for (const code of ['en', 'am', 'or', 'ti']) {
    const ui = JSON.parse(await readFile(`${localeDir}/${code}.json`, 'utf8')).ui;
    for (const key of required) {
      assert.equal(typeof ui[key], 'string', `${code}.${key} must be a string`);
      assert.ok(ui[key].trim(), `${code}.${key} must not be empty`);
    }
    if (code !== 'en') {
      for (const key of required) assert.notEqual(ui[key], english[key], `${code}.${key} must be translated`);
    }
  }
});
