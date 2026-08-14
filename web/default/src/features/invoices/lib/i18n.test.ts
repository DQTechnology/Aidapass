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
import fr from '../../../i18n/locales/fr.json'
import ja from '../../../i18n/locales/ja.json'
import ru from '../../../i18n/locales/ru.json'
import vi from '../../../i18n/locales/vi.json'
import zh from '../../../i18n/locales/zh.json'

describe('invoice i18n', () => {
  test('renders the sidebar label in Chinese instead of placeholder glyphs', () => {
    expect(zh.translation['Invoice Management']).toBe('发票管理')
  })

  test('does not contain placeholder question marks in invoice labels', () => {
    const invoiceKeys = [
      'Add any invoice note if needed',
      'Application Status',
      'Bank Account',
      'Bank Name',
      'Buyer Name',
      'Completed Time',
      'Invoice Details',
      'Invoice Management',
      'Invoice request submitted',
      'Invoice Status',
      'Invoice Title',
      'Invoice Type',
      'No Invoiceable Orders Found',
      'Request Invoice',
      'Special VAT Invoice',
      'Submit Request',
      'View and request invoices for completed top-up orders',
      'View Details',
    ] as const

    const locales = { zh, fr, ja, ru, vi } as const

    for (const [locale, resource] of Object.entries(locales)) {
      for (const key of invoiceKeys) {
        expect(resource.translation[key], `${locale}: ${key}`).not.toContain(
          '?'
        )
      }
    }
  })
})
