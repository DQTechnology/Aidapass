/*
Copyright (C) 2023-2026 QuantumNous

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
import { describe, expect, test } from 'bun:test'
import {
  buildCredentialSecretFromCreateResult,
  encodeBasicAuthHeader,
  filterApiKeyCopyableKeys,
  isCredentialApiKey,
} from './credentials'

describe('credential helpers', () => {
  test('detects credential-backed API keys from username and credential type', () => {
    expect(
      isCredentialApiKey({
        username: 'nu1_example',
        credential_type: 'token-wrap-v1',
      })
    ).toBe(true)

    expect(
      isCredentialApiKey({
        username: 'nu1_example',
        credential_type: '',
      })
    ).toBe(true)

    expect(
      isCredentialApiKey({
        username: '',
        credential_type: 'token-wrap-v1',
      })
    ).toBe(true)
  })

  test('filters credential-backed keys out of token copy flows', () => {
    const plainKey = {
      id: 1,
      name: 'plain',
      username: '',
      credential_type: '',
    }
    const credentialKey = {
      id: 2,
      name: 'credential',
      username: 'nu1_credential',
      credential_type: 'token-wrap-v1',
    }

    expect(filterApiKeyCopyableKeys([plainKey, credentialKey])).toEqual([
      plainKey,
    ])
  })

  test('builds a credential secret entry from create responses', () => {
    expect(
      buildCredentialSecretFromCreateResult('primary-token', {
        token_id: 42,
        mode: 'credential',
        username: 'nu1_primary',
        password: 'pw.secret',
        credential_type: 'token-wrap-v1',
      })
    ).toEqual({
      tokenId: 42,
      name: 'primary-token',
      username: 'nu1_primary',
      password: 'pw.secret',
      credentialType: 'token-wrap-v1',
    })

    expect(
      buildCredentialSecretFromCreateResult('plain-token', {
        token_id: 99,
        mode: 'token',
      })
    ).toBeNull()
  })

  test('encodes a Basic auth header from credential username and password', () => {
    expect(encodeBasicAuthHeader('nu1_primary', 'pw.secret')).toBe(
      'Basic bnUxX3ByaW1hcnk6cHcuc2VjcmV0'
    )
  })
})
