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
import type { StatusVariant } from '@/components/status-badge'
import type { InvoiceTitleType, InvoiceType, InvoiceStatus } from './types'

export const INVOICES_QUERY_KEY = 'invoices'

export const INVOICE_TITLE_TYPES: Record<InvoiceTitleType, string> = {
  personal: 'Personal',
  company: 'Company',
}

export const INVOICE_TYPES: Record<InvoiceType, string> = {
  normal: 'Normal Invoice',
  special: 'Special VAT Invoice',
}

export const INVOICE_STATUS: Record<
  'available' | InvoiceStatus,
  { label: string; variant: StatusVariant }
> = {
  available: {
    label: 'Available',
    variant: 'info',
  },
  submitted: {
    label: 'Submitted',
    variant: 'success',
  },
}

export const PAYMENT_METHOD_LABELS: Record<string, string> = {
  stripe: 'Stripe',
  creem: 'Creem',
  waffo: 'Waffo',
  waffo_pancake: 'Waffo Pancake',
  alipay: 'Alipay',
  wxpay: 'WeChat Pay',
}
