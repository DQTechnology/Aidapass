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
import {
  getInvoiceFormSchema,
  INVOICE_FORM_DEFAULT_VALUES,
  transformInvoiceFormToPayload,
} from './form'

const t = (key: string, options?: Record<string, string | number>) =>
  key.replace(/\{\{(\w+)\}\}/g, (_, token) => String(options?.[token] ?? ''))

function expectFirstIssuePath(
  values: Partial<typeof INVOICE_FORM_DEFAULT_VALUES>,
  path: string[]
) {
  const result = getInvoiceFormSchema(t).safeParse({
    ...INVOICE_FORM_DEFAULT_VALUES,
    title_type: 'company',
    invoice_type: 'special',
    buyer_name: 'Analytical Engines Ltd.',
    tax_id: 'TAX-001',
    email: 'billing@example.com',
    ...values,
  })

  expect(result.success).toBe(false)
  if (result.success) {
    throw new Error('Expected schema validation to fail')
  }
  expect(result.error.issues[0]?.path).toEqual(path)
}

describe('invoice form helpers', () => {
  test('rejects personal special invoices and issue path is [invoice_type]', () => {
    const result = getInvoiceFormSchema(t).safeParse({
      ...INVOICE_FORM_DEFAULT_VALUES,
      buyer_name: 'Ada Lovelace',
      email: 'ada@example.com',
      invoice_type: 'special',
    })

    expect(result.success).toBe(false)
    if (result.success) {
      throw new Error('Expected schema validation to fail')
    }
    expect(result.error.issues[0]?.path).toEqual(['invoice_type'])
  })

  test('requires tax id for company normal invoices and issue path is [tax_id]', () => {
    const result = getInvoiceFormSchema(t).safeParse({
      ...INVOICE_FORM_DEFAULT_VALUES,
      title_type: 'company',
      buyer_name: 'Analytical Engines Ltd.',
      email: 'billing@example.com',
    })

    expect(result.success).toBe(false)
    if (result.success) {
      throw new Error('Expected schema validation to fail')
    }
    expect(result.error.issues[0]?.path).toEqual(['tax_id'])
  })

  test('requires registered_address first for company special invoices', () => {
    expectFirstIssuePath({}, ['registered_address'])
  })

  test('requires registered_phone after registered_address is supplied for company special invoices', () => {
    expectFirstIssuePath({ registered_address: '1 Computing Lane' }, [
      'registered_phone',
    ])
  })

  test('requires bank_name after address and phone are supplied for company special invoices', () => {
    expectFirstIssuePath(
      {
        registered_address: '1 Computing Lane',
        registered_phone: '123456',
      },
      ['bank_name']
    )
  })

  test('requires bank_account after address, phone, and bank_name are supplied for company special invoices', () => {
    expectFirstIssuePath(
      {
        registered_address: '1 Computing Lane',
        registered_phone: '123456',
        bank_name: 'Royal Bank',
      },
      ['bank_account']
    )
  })

  test('trims values and strips company-only fields for personal payload', () => {
    const payload = transformInvoiceFormToPayload(
      {
        title_type: 'personal',
        invoice_type: 'normal',
        buyer_name: '  Ada Lovelace  ',
        tax_id: '  TAX-001  ',
        registered_address: '  1 Computing Lane  ',
        registered_phone: '  123456  ',
        bank_name: '  Royal Bank  ',
        bank_account: '  000111222  ',
        email: '  ada@example.com  ',
        remark: '  Send by email  ',
      },
      42
    )

    expect(payload).toEqual({
      topup_id: 42,
      title_type: 'personal',
      invoice_type: 'normal',
      buyer_name: 'Ada Lovelace',
      email: 'ada@example.com',
      remark: 'Send by email',
    })
  })

  test('trims values and omits empty optional company-only fields for company normal payloads', () => {
    const payload = transformInvoiceFormToPayload(
      {
        title_type: 'company',
        invoice_type: 'normal',
        buyer_name: '  Analytical Engines Ltd.  ',
        tax_id: '  TAX-001  ',
        registered_address: '   ',
        registered_phone: '   ',
        bank_name: '   ',
        bank_account: '   ',
        email: '  billing@example.com  ',
        remark: '  Monthly invoice  ',
      },
      99
    )

    expect(payload).toEqual({
      topup_id: 99,
      title_type: 'company',
      invoice_type: 'normal',
      buyer_name: 'Analytical Engines Ltd.',
      tax_id: 'TAX-001',
      email: 'billing@example.com',
      remark: 'Monthly invoice',
    })
  })

  test('trims values and keeps non-empty optional company fields for company normal payloads', () => {
    const payload = transformInvoiceFormToPayload(
      {
        title_type: 'company',
        invoice_type: 'normal',
        buyer_name: '  Analytical Engines Ltd.  ',
        tax_id: '  TAX-001  ',
        registered_address: '  1 Computing Lane  ',
        registered_phone: '  123456  ',
        bank_name: '  Royal Bank  ',
        bank_account: '  000111222  ',
        email: '  billing@example.com  ',
        remark: '  Monthly invoice  ',
      },
      100
    )

    expect(payload).toEqual({
      topup_id: 100,
      title_type: 'company',
      invoice_type: 'normal',
      buyer_name: 'Analytical Engines Ltd.',
      tax_id: 'TAX-001',
      registered_address: '1 Computing Lane',
      registered_phone: '123456',
      bank_name: 'Royal Bank',
      bank_account: '000111222',
      email: 'billing@example.com',
      remark: 'Monthly invoice',
    })
  })

  test('trims values and includes all company fields for company special payloads', () => {
    const payload = transformInvoiceFormToPayload(
      {
        title_type: 'company',
        invoice_type: 'special',
        buyer_name: '  Analytical Engines Ltd.  ',
        tax_id: '  TAX-001  ',
        registered_address: '  1 Computing Lane  ',
        registered_phone: '  123456  ',
        bank_name: '  Royal Bank  ',
        bank_account: '  000111222  ',
        email: '  billing@example.com  ',
        remark: '  Special VAT invoice  ',
      },
      101
    )

    expect(payload).toEqual({
      topup_id: 101,
      title_type: 'company',
      invoice_type: 'special',
      buyer_name: 'Analytical Engines Ltd.',
      tax_id: 'TAX-001',
      registered_address: '1 Computing Lane',
      registered_phone: '123456',
      bank_name: 'Royal Bank',
      bank_account: '000111222',
      email: 'billing@example.com',
      remark: 'Special VAT invoice',
    })
  })
})
