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
// @ts-ignore `bun:test` is available in Bun test runs, but not in the app tsc build.
import { describe, expect, test } from 'bun:test'
import { translateInvoiceApiError } from './errors'

const t = (key: string, options?: Record<string, string | number>) =>
  key.replace(/\{\{(\w+)\}\}/g, (_, token) => String(options?.[token] ?? ''))

describe('translateInvoiceApiError', () => {
  test('empty message uses fallback', () => {
    expect(translateInvoiceApiError('', 'Fallback message', t)).toBe(
      'Fallback message'
    )
  })

  test('Buyer Name cannot exceed 255 characters becomes translated length error', () => {
    expect(
      translateInvoiceApiError(
        'Buyer Name cannot exceed 255 characters',
        'Fallback message',
        t
      )
    ).toBe('Buyer Name cannot exceed 255 characters')
  })

  test('Chinese field length messages normalize to canonical English UI keys', () => {
    expect(
      translateInvoiceApiError(
        '发票抬头不能超过255个字符',
        'Fallback message',
        t
      )
    ).toBe('Buyer Name cannot exceed 255 characters')
  })

  test('mojibake field length messages normalize to canonical English UI keys', () => {
    expect(
      translateInvoiceApiError(
        '鍙戠エ鎶ご涓嶈兘瓒呰繃255涓瓧绗?',
        'Fallback message',
        t
      )
    ).toBe('Buyer Name cannot exceed 255 characters')
  })

  test('email field labels normalize to the shared Email key', () => {
    expect(
      translateInvoiceApiError(
        '接收邮箱不能超过255个字符',
        'Fallback message',
        t
      )
    ).toBe('Email cannot exceed 255 characters')

    expect(
      translateInvoiceApiError(
        '鎺ユ敹閭涓嶈兘瓒呰繃255涓瓧绗?',
        'Fallback message',
        t
      )
    ).toBe('Email cannot exceed 255 characters')
  })

  test('unknown messages pass through translator', () => {
    expect(
      translateInvoiceApiError('Unexpected backend error', 'Fallback message', t)
    ).toBe('Unexpected backend error')
  })
})
