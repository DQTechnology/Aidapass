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

const source = readFileSync(new URL('./SystemSetting.jsx', import.meta.url), {
  encoding: 'utf8',
});

test('refreshes classic status after token username/password mode changes', () => {
  assert.match(source, /StatusContext/);
  assert.match(
    source,
    /options\.some\(\s*\(opt\) =>\s*opt\.key === 'token_setting\.username_password_mode_enabled'/,
  );
  assert.match(source, /API\.get\('\/api\/status'\)/);
  assert.match(source, /statusDispatch\(\{\s*type: 'set',\s*payload: data/s);
  assert.match(source, /setStatusData\(data\)/);
});
