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
  getPricingRequireAuth,
  normalizeHeaderNavModules,
} from './headerNavModules.js';

test('defaults include custom content navigation modules', () => {
  const modules = normalizeHeaderNavModules();

  assert.equal(modules.agents, true);
  assert.equal(modules.configGuide, true);
  assert.deepEqual(modules.pricing, {
    enabled: true,
    requireAuth: false,
  });
});

test('legacy header nav JSON keeps new custom content modules enabled', () => {
  const modules = normalizeHeaderNavModules(
    JSON.stringify({
      home: true,
      console: true,
      pricing: true,
      docs: false,
      about: true,
    }),
  );

  assert.equal(modules.agents, true);
  assert.equal(modules.configGuide, true);
  assert.equal(modules.docs, false);
  assert.deepEqual(modules.pricing, {
    enabled: true,
    requireAuth: false,
  });
});

test('pricing auth helper reads object pricing config', () => {
  const requireAuth = getPricingRequireAuth(
    JSON.stringify({
      pricing: {
        enabled: true,
        requireAuth: true,
      },
    }),
  );

  assert.equal(requireAuth, true);
});
