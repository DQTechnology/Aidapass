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
import fs from 'node:fs';
import path from 'node:path';
import test from 'node:test';
import { fileURLToPath } from 'node:url';

const currentDir = path.dirname(fileURLToPath(import.meta.url));

test('passes credential mode to token column definitions', () => {
  const tableSource = fs.readFileSync(
    path.join(currentDir, 'TokensTable.jsx'),
    'utf8',
  );
  const columnSource = fs.readFileSync(
    path.join(currentDir, 'TokensColumnDefs.jsx'),
    'utf8',
  );

  assert.match(
    tableSource,
    /const \{[\s\S]*groupRatios,\s+credentialModeEnabled,\s+showCredentialUsernameColumn,[\s\S]*\} = tokensData;/,
  );
  assert.match(
    tableSource,
    /getTokensColumns\(\{[\s\S]*groupRatios,\s+credentialModeEnabled,\s+showCredentialUsernameColumn,[\s\S]*\}\);/,
  );
  assert.match(
    columnSource,
    /showCredentialPasswordColumn = false,\s+credentialModeEnabled = false,/,
  );
});
