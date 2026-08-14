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
import { useAuthStore } from '@/stores/auth-store'
import { api } from '@/lib/api'
import type {
  ApiResponse,
  Invoice,
  InvoiceCreateRequest,
  ListInvoicesParams,
  ListInvoicesResponse,
} from './types'

const INVOICE_REQUEST_CONFIG = {
  skipBusinessError: true,
  skipErrorHandler: true,
} as Record<string, unknown>

function getInvoiceErrorStatus(error: unknown): number | undefined {
  return (error as { response?: { status?: number } })?.response?.status
}

function markInvoiceToastHandled(error: unknown) {
  if (error && typeof error === 'object') {
    ;(error as Record<string, unknown>).invoiceToastHandled = true
  }
}

export function isInvoiceToastHandled(error: unknown): boolean {
  return Boolean(
    error &&
    typeof error === 'object' &&
    (error as { invoiceToastHandled?: unknown }).invoiceToastHandled
  )
}

function handleInvoiceAuthError(error: unknown) {
  if (getInvoiceErrorStatus(error) !== 401) {
    return
  }

  toast.error(i18next.t('Session expired!'))
  try {
    useAuthStore.getState().auth.reset()
  } catch {
    /* empty */
  }

  markInvoiceToastHandled(error)
}

async function runInvoiceRequest<T>(
  request: () => Promise<{ data: T }>
): Promise<T> {
  try {
    const res = await request()
    return res.data
  } catch (error) {
    handleInvoiceAuthError(error)
    throw error
  }
}

export async function listInvoices(
  params: ListInvoicesParams = {}
): Promise<ListInvoicesResponse> {
  const { p = 1, page_size = 20 } = params

  return runInvoiceRequest(() =>
    api.get(
      `/api/user/invoices?p=${p}&page_size=${page_size}`,
      INVOICE_REQUEST_CONFIG
    )
  )
}

export async function createInvoice(
  payload: InvoiceCreateRequest
): Promise<ApiResponse<Invoice>> {
  return runInvoiceRequest(() =>
    api.post('/api/user/invoices', payload, INVOICE_REQUEST_CONFIG)
  )
}

export async function getInvoice(id: number): Promise<ApiResponse<Invoice>> {
  return runInvoiceRequest(() =>
    api.get(`/api/user/invoices/${id}`, INVOICE_REQUEST_CONFIG)
  )
}
