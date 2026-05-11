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
  fetchCustomPageContentRender,
  getCustomPageContentRender,
} from './customPageContent.js';

test('blank custom page content renders as empty state', () => {
  assert.deepEqual(getCustomPageContentRender('  '), {
    type: 'empty',
    content: '',
  });
});

test('https custom page content renders as iframe URL', () => {
  assert.deepEqual(getCustomPageContentRender('https://example.com/agents'), {
    type: 'iframe',
    content: 'https://example.com/agents',
  });
});

test('iframe html custom page content remains html content', () => {
  const iframe =
    '<iframe src="http://10.86.168.123:3000" style="width:100%;height:100vh;border:none;"></iframe>';

  assert.deepEqual(getCustomPageContentRender(iframe), {
    type: 'html',
    content: iframe,
  });
});

test('markdown custom page content renders as html', () => {
  assert.equal(
    getCustomPageContentRender('# Agent Square').content.trim(),
    '<h1 id="agent-square">Agent Square</h1>',
  );
});

test('rejected custom page content fetch renders failure content', async () => {
  const storage = new Map();
  const result = await fetchCustomPageContentRender({
    api: {
      get: async () => {
        throw new Error('network down');
      },
    },
    endpoint: '/api/agent_square_content',
    cacheKey: 'agent_square_content',
    storage: {
      setItem: (key, value) => storage.set(key, value),
    },
    failureContent: '加载智能体广场内容失败...',
  });

  assert.deepEqual(result, {
    type: 'html',
    content: '加载智能体广场内容失败...',
  });
  assert.equal(storage.has('agent_square_content'), false);
});
