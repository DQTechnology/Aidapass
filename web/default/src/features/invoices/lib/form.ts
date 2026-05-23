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
import { z } from 'zod'
import {
  invoiceTitleTypeSchema,
  invoiceTypeSchema,
  type InvoiceCreateRequest,
} from '../types'

type InvoiceTranslator = (
  key: string,
  options?: Record<string, string | number>
) => string

const COMPANY_ONLY_FIELDS = [
  'tax_id',
  'registered_address',
  'registered_phone',
  'bank_name',
  'bank_account',
] as const

const trimString = (value: string) => value.trim()

const trimmedRequiredString = (message: string) =>
  z.string().trim().min(1, message)

const trimmedOptionalString = () => z.string().trim()

function createInvoiceFormSchema(t: InvoiceTranslator) {
  return z
    .object({
      title_type: z.preprocess(
        (value) => (typeof value === 'string' ? value.trim() : value),
        invoiceTitleTypeSchema
      ),
      invoice_type: z.preprocess(
        (value) => (typeof value === 'string' ? value.trim() : value),
        invoiceTypeSchema
      ),
      buyer_name: trimmedRequiredString(t('Buyer Name is required')),
      tax_id: trimmedOptionalString(),
      registered_address: trimmedOptionalString(),
      registered_phone: trimmedOptionalString(),
      bank_name: trimmedOptionalString(),
      bank_account: trimmedOptionalString(),
      email: z
        .string()
        .trim()
        .min(1, t('Email is required'))
        .email(t('Email is invalid')),
      remark: trimmedOptionalString(),
    })
    .superRefine((values, ctx) => {
      if (
        values.title_type === 'personal' &&
        values.invoice_type === 'special'
      ) {
        ctx.addIssue({
          code: z.ZodIssueCode.custom,
          path: ['invoice_type'],
          message: t('Personal title cannot request a special invoice'),
        })
      }

      if (values.title_type !== 'company') {
        return
      }

      if (!values.tax_id) {
        ctx.addIssue({
          code: z.ZodIssueCode.custom,
          path: ['tax_id'],
          message: t('Tax ID is required'),
        })
      }

      if (values.invoice_type !== 'special') {
        return
      }

      if (!values.registered_address) {
        ctx.addIssue({
          code: z.ZodIssueCode.custom,
          path: ['registered_address'],
          message: t('Registered Address is required'),
        })
      }

      if (!values.registered_phone) {
        ctx.addIssue({
          code: z.ZodIssueCode.custom,
          path: ['registered_phone'],
          message: t('Registered Phone is required'),
        })
      }

      if (!values.bank_name) {
        ctx.addIssue({
          code: z.ZodIssueCode.custom,
          path: ['bank_name'],
          message: t('Bank Name is required'),
        })
      }

      if (!values.bank_account) {
        ctx.addIssue({
          code: z.ZodIssueCode.custom,
          path: ['bank_account'],
          message: t('Bank Account is required'),
        })
      }
    })
}

export const INVOICE_FORM_DEFAULT_VALUES: InvoiceFormValues = {
  title_type: 'personal',
  invoice_type: 'normal',
  buyer_name: '',
  tax_id: '',
  registered_address: '',
  registered_phone: '',
  bank_name: '',
  bank_account: '',
  email: '',
  remark: '',
}

export function getInvoiceFormSchema(t: InvoiceTranslator) {
  return createInvoiceFormSchema(t)
}

export type InvoiceFormValues = z.infer<ReturnType<typeof createInvoiceFormSchema>>

export function transformInvoiceFormToPayload(
  values: InvoiceFormValues,
  topupId: number
): InvoiceCreateRequest {
  const basePayload: InvoiceCreateRequest = {
    topup_id: topupId,
    title_type: values.title_type,
    invoice_type: values.invoice_type,
    buyer_name: trimString(values.buyer_name),
    email: trimString(values.email),
    remark: trimString(values.remark),
  }

  if (values.title_type === 'personal') {
    return basePayload
  }

  const companyFields = COMPANY_ONLY_FIELDS.reduce<
    Pick<
      InvoiceCreateRequest,
      | 'tax_id'
      | 'registered_address'
      | 'registered_phone'
      | 'bank_name'
      | 'bank_account'
    >
  >(
    (payload, field) => {
      payload[field] = trimString(values[field])
      return payload
    },
    {
      tax_id: '',
      registered_address: '',
      registered_phone: '',
      bank_name: '',
      bank_account: '',
    }
  )

  return {
    ...basePayload,
    ...companyFields,
  }
}
