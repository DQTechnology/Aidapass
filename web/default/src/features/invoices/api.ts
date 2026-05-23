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
import { api } from '@/lib/api'
import type {
  ApiResponse,
  Invoice,
  InvoiceCreateRequest,
  ListInvoicesParams,
  ListInvoicesResponse,
} from './types'

export async function listInvoices(
  params: ListInvoicesParams = {}
): Promise<ListInvoicesResponse> {
  const { p = 1, page_size = 20 } = params
  const res = await api.get(
    `/api/user/invoices?p=${p}&page_size=${page_size}`,
    {
      skipBusinessError: true,
      skipErrorHandler: true,
    } as Record<string, unknown>
  )
  return res.data
}

export async function createInvoice(
  payload: InvoiceCreateRequest
): Promise<ApiResponse<Invoice>> {
  const res = await api.post('/api/user/invoices', payload)
  return res.data
}

export async function getInvoice(id: number): Promise<ApiResponse<Invoice>> {
  const res = await api.get(`/api/user/invoices/${id}`)
  return res.data
}
