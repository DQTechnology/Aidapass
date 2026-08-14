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
import {
  formatCurrencyUSD,
  formatQuota,
  formatTimestampToDate,
} from '@/lib/format'
import {
  INVOICE_STATUS,
  INVOICE_TITLE_TYPES,
  INVOICE_TYPES,
  PAYMENT_METHOD_LABELS,
} from '../constants'
import type { InvoiceStatus, InvoiceTitleType, InvoiceType } from '../types'

export function formatInvoiceMoney(money: number | null | undefined): string {
  return formatCurrencyUSD(money)
}

export function formatInvoiceQuota(
  amount: number | null | undefined
): string {
  if (amount == null) return '-'
  return formatQuota(amount)
}

export function formatInvoiceTimestamp(
  timestamp: number | null | undefined
): string {
  if (!timestamp) return '-'
  return formatTimestampToDate(timestamp)
}

export function getPaymentMethodLabel(
  method: string | null | undefined
): string {
  const raw = emptyInvoiceValue(method)
  if (raw === '-') return raw

  const normalized = raw.toLowerCase()
  if (normalized.startsWith('waffo:')) {
    return PAYMENT_METHOD_LABELS.waffo
  }

  return PAYMENT_METHOD_LABELS[normalized] ?? raw
}

export function getInvoiceTitleTypeLabel(
  type: InvoiceTitleType | string | null | undefined
): string {
  const raw = emptyInvoiceValue(type)
  if (raw === '-') return raw
  return INVOICE_TITLE_TYPES[raw as InvoiceTitleType] ?? raw
}

export function getInvoiceTypeLabel(
  type: InvoiceType | string | null | undefined
): string {
  const raw = emptyInvoiceValue(type)
  if (raw === '-') return raw
  return INVOICE_TYPES[raw as InvoiceType] ?? raw
}

export function getInvoiceStatusConfig(
  status: InvoiceStatus | string | null | undefined
) {
  const raw = emptyInvoiceValue(status)
  if (raw === '-') {
    return INVOICE_STATUS.available
  }

  return (
    INVOICE_STATUS[raw as keyof typeof INVOICE_STATUS] ?? {
      label: raw,
      variant: 'info' as const,
    }
  )
}

export function emptyInvoiceValue<T>(
  value: T | null | undefined
): T | string {
  if (value == null) return '-'
  if (typeof value === 'string') {
    const trimmed = value.trim()
    return trimmed === '' ? '-' : trimmed
  }
  return value
}
