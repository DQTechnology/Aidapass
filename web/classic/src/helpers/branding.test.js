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
import test from 'node:test';
import {
  applyDocumentBranding,
  getBootstrapDocumentTitle,
} from './branding.js';

test('uses the cached system name for bootstrap title', () => {
  const storage = {
    getItem(key) {
      return key === 'system_name' ? '  AIPass  ' : null;
    },
  };

  assert.equal(
    getBootstrapDocumentTitle({
      storage,
      hostname: 'example.com',
    }),
    'AIPass',
  );
});

test('falls back to the default brand title when no cached system name exists', () => {
  const storage = {
    getItem() {
      return '   ';
    },
  };

  assert.equal(
    getBootstrapDocumentTitle({
      storage,
      hostname: 'aipass.digquant.com',
    }),
    'AIPass',
  );
});

test('applies title and favicon updates to the document', () => {
  const iconLink = { href: '/logo.png' };
  const documentRef = {
    title: '',
    querySelector(selector) {
      return selector === "link[rel~='icon']" ? iconLink : null;
    },
  };

  applyDocumentBranding({
    documentRef,
    title: 'AIPass',
    logo: 'https://example.com/aipass.png',
  });

  assert.equal(documentRef.title, 'AIPass');
  assert.equal(iconLink.href, 'https://example.com/aipass.png');
});
