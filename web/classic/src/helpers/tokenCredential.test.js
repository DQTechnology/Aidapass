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
  filterApiKeyCopyableTokens,
  isCredentialToken,
} from './tokenCredential.js';

test('detects credential tokens by username or credential type', () => {
  assert.equal(isCredentialToken({ username: 'nu1_primary' }), true);
  assert.equal(isCredentialToken({ credential_type: 'token-wrap-v1' }), true);
  assert.equal(
    isCredentialToken({
      username: '  ',
      credential_type: '',
      key: 'plain-token',
    }),
    false,
  );
});

test('keeps only non-credential token rows for API-key batch copy', () => {
  assert.deepEqual(
    filterApiKeyCopyableTokens([
      { id: 1, key: 'plain' },
      { id: 2, username: 'nu1_wrapped', credential_type: 'token-wrap-v1' },
      { id: 3, credential_type: '' },
    ]).map((token) => token.id),
    [1, 3],
  );
});
