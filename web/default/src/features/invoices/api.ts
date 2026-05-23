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
import i18next from 'i18next'
import { toast } from 'sonner'
import { api } from '@/lib/api'
import { useAuthStore } from '@/stores/auth-store'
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

  try {
    const res = await api.get(
      `/api/user/invoices?p=${p}&page_size=${page_size}`,
      {
        skipBusinessError: true,
        skipErrorHandler: true,
      } as Record<string, unknown>
    )
    return res.data
  } catch (error) {
    const status = (error as { response?: { status?: number } })?.response?.status

    if (status === 401) {
      toast.error(i18next.t('Session expired!'))
      try {
        useAuthStore.getState().auth.reset()
      } catch {
        /* empty */
      }

      if (error && typeof error === 'object') {
        ;(error as Record<string, unknown>).invoiceToastHandled = true
      }
    }

    throw error
  }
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
