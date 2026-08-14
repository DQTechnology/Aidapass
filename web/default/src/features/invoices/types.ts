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

export const invoiceTitleTypeSchema = z.enum(['personal', 'company'])
export const invoiceTypeSchema = z.enum(['normal', 'special'])
export const invoiceStatusSchema = z.enum(['submitted'])

export type InvoiceTitleType = z.infer<typeof invoiceTitleTypeSchema>
export type InvoiceType = z.infer<typeof invoiceTypeSchema>
export type InvoiceStatus = z.infer<typeof invoiceStatusSchema>

export interface ApiResponse<T = unknown> {
  success: boolean
  message?: string
  data?: T
}

export interface PaginatedResponse<T> {
  items: T[]
  total: number
  page: number
  page_size: number
}

export interface InvoiceTopUpRow {
  topup_id: number
  user_id: number
  amount: number
  money: number
  trade_no: string
  payment_method: string
  create_time: number
  complete_time: number
  status: string
  invoice_applied: boolean
  invoice_id?: number | null
  invoice_status?: string
}

export interface Invoice {
  id: number
  user_id: number
  topup_id: number
  trade_no: string
  amount: number
  money: number
  payment_method: string
  title_type: InvoiceTitleType
  invoice_type: InvoiceType
  buyer_name: string
  tax_id: string
  registered_address: string
  registered_phone: string
  bank_name: string
  bank_account: string
  email: string
  remark: string
  status: InvoiceStatus | string
  created_at: number
  updated_at: number
}

export interface InvoiceCreateRequest {
  topup_id: number
  title_type: InvoiceTitleType
  invoice_type: InvoiceType
  buyer_name: string
  tax_id?: string
  registered_address?: string
  registered_phone?: string
  bank_name?: string
  bank_account?: string
  email: string
  remark: string
}

export interface ListInvoicesParams {
  p?: number
  page_size?: number
}

export type ListInvoicesResponse = ApiResponse<PaginatedResponse<InvoiceTopUpRow>>

export type InvoiceDialogRow = InvoiceTopUpRow
