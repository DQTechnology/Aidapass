/*
Copyright (C) 2025 QuantumNous

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.

For commercial licensing, please contact support@quantumnous.com
*/

import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { normalizeLanguage, supportedLanguages } from './language.js';

test('classic only exposes Chinese and English as supported interface languages', () => {
  assert.deepEqual(supportedLanguages, ['zh-CN', 'en']);
});

test('classic normalizes hidden locale selections to visible languages', () => {
  assert.equal(normalizeLanguage('zh-TW'), 'zh-CN');
  assert.equal(normalizeLanguage('fr'), 'en');
  assert.equal(normalizeLanguage('ru'), 'en');
  assert.equal(normalizeLanguage('ja'), 'en');
  assert.equal(normalizeLanguage('vi'), 'en');
});

test('classic header language selector only renders Chinese and English', () => {
  const source = readFileSync(
    new URL(
      '../components/layout/headerbar/LanguageSelector.jsx',
      import.meta.url,
    ),
    'utf8',
  );

  assert.match(source, /onLanguageChange\('zh-CN'\)/);
  assert.match(source, /onLanguageChange\('en'\)/);
  assert.doesNotMatch(source, /onLanguageChange\('zh-TW'\)/);
  assert.doesNotMatch(source, /onLanguageChange\('fr'\)/);
  assert.doesNotMatch(source, /onLanguageChange\('ru'\)/);
  assert.doesNotMatch(source, /onLanguageChange\('ja'\)/);
  assert.doesNotMatch(source, /onLanguageChange\('vi'\)/);
});

test('classic profile language preference only renders Chinese and English', () => {
  const source = readFileSync(
    new URL(
      '../components/settings/personal/cards/PreferencesSettings.jsx',
      import.meta.url,
    ),
    'utf8',
  );

  assert.match(source, /value: 'zh-CN'/);
  assert.match(source, /value: 'en'/);
  assert.doesNotMatch(source, /value: 'zh-TW'/);
  assert.doesNotMatch(source, /value: 'fr'/);
  assert.doesNotMatch(source, /value: 'ru'/);
  assert.doesNotMatch(source, /value: 'ja'/);
  assert.doesNotMatch(source, /value: 'vi'/);
});
