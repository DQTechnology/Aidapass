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
import { useEffect, useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { getRouteApi } from '@tanstack/react-router'
import {
  type SortingState,
  type VisibilityState,
  getCoreRowModel,
  getPaginationRowModel,
  getSortedRowModel,
  useReactTable,
} from '@tanstack/react-table'
import { ReceiptText } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import { DataTablePage } from '@/components/data-table'
import { useTableUrlState } from '@/hooks/use-table-url-state'
import { INVOICES_QUERY_KEY } from '../constants'
import { listInvoices } from '../api'
import { translateInvoiceApiError } from '../lib/errors'
import type { InvoiceTopUpRow } from '../types'
import { useInvoicesColumns } from './invoices-columns'

const route = getRouteApi('/_authenticated/invoices/')

interface InvoicesTableProps {
  refreshKey: number
  onRequestInvoice: (row: InvoiceTopUpRow) => void
  onViewInvoice: (invoiceId: number) => void
}

export function InvoicesTable(props: InvoicesTableProps) {
  const { t } = useTranslation()
  const columns = useInvoicesColumns({
    onRequestInvoice: props.onRequestInvoice,
    onViewInvoice: props.onViewInvoice,
  })
  const [sorting, setSorting] = useState<SortingState>([])
  const [columnVisibility, setColumnVisibility] = useState<VisibilityState>({})

  const { pagination, onPaginationChange, ensurePageInRange } = useTableUrlState(
    {
      search: route.useSearch(),
      navigate: route.useNavigate(),
      pagination: {
        defaultPage: 1,
        defaultPageSize: 20,
      },
    }
  )

  const page = pagination.pageIndex + 1
  const pageSize = pagination.pageSize

  const { data, isLoading, isFetching } = useQuery({
    queryKey: [INVOICES_QUERY_KEY, page, pageSize, props.refreshKey],
    queryFn: async () => {
      const result = await listInvoices({
        p: page,
        page_size: pageSize,
      })

      if (!result.success) {
        toast.error(
          translateInvoiceApiError(
            result.message,
            'Failed to load invoices',
            t
          )
        )

        return { items: [], total: 0 }
      }

      return {
        items: result.data?.items || [],
        total: result.data?.total || 0,
      }
    },
    placeholderData: (previousData) => previousData,
  })

  const rows = data?.items || []
  const pageCount = Math.ceil((data?.total || 0) / pageSize)

  const table = useReactTable({
    data: rows,
    columns,
    state: {
      sorting,
      columnVisibility,
      pagination,
    },
    onSortingChange: setSorting,
    onColumnVisibilityChange: setColumnVisibility,
    onPaginationChange,
    getCoreRowModel: getCoreRowModel(),
    getPaginationRowModel: getPaginationRowModel(),
    getSortedRowModel: getSortedRowModel(),
    manualPagination: true,
    pageCount,
  })

  useEffect(() => {
    ensurePageInRange(pageCount)
  }, [pageCount, ensurePageInRange])

  return (
    <DataTablePage
      table={table}
      columns={columns}
      isLoading={isLoading}
      isFetching={isFetching}
      emptyTitle={t('No Invoiceable Orders Found')}
      emptyDescription={t(
        'Completed top-up orders that can be invoiced will appear here.'
      )}
      emptyIcon={<ReceiptText className='size-6' />}
      toolbarProps={null}
      skeletonKeyPrefix='invoices-skeleton'
      mobileProps={{
        getRowKey: (row) => row.original.topup_id,
      }}
    />
  )
}
