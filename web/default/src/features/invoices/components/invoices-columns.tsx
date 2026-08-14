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
import { useMemo } from 'react'
import { type ColumnDef } from '@tanstack/react-table'
import { Eye, FileText } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { DataTableColumnHeader } from '@/components/data-table'
import { StatusBadge } from '@/components/status-badge'
import { Button } from '@/components/ui/button'
import {
  formatInvoiceMoney,
  formatInvoiceQuota,
  formatInvoiceTimestamp,
  getInvoiceStatusConfig,
  getPaymentMethodLabel,
} from '../lib/format'
import type { InvoiceTopUpRow } from '../types'

export function useInvoicesColumns(opts: {
  onRequestInvoice: (row: InvoiceTopUpRow) => void
  onViewInvoice: (invoiceId: number) => void
}): ColumnDef<InvoiceTopUpRow>[] {
  const { t } = useTranslation()

  return useMemo(
    (): ColumnDef<InvoiceTopUpRow>[] => [
      {
        accessorKey: 'trade_no',
        meta: { label: t('Order Number'), mobileTitle: true },
        enableSorting: false,
        header: ({ column }) => (
          <DataTableColumnHeader column={column} title={t('Order Number')} />
        ),
        cell: ({ row }) => (
          <div className='max-w-[220px] truncate font-mono text-sm'>
            {row.original.trade_no || '-'}
          </div>
        ),
        minSize: 220,
      },
      {
        accessorKey: 'money',
        meta: { label: t('Paid Amount') },
        enableSorting: false,
        header: ({ column }) => (
          <DataTableColumnHeader column={column} title={t('Paid Amount')} />
        ),
        cell: ({ row }) => (
          <span className='font-medium'>
            {formatInvoiceMoney(row.original.money)}
          </span>
        ),
        size: 120,
      },
      {
        accessorKey: 'amount',
        meta: { label: t('Top-up Quota') },
        enableSorting: false,
        header: ({ column }) => (
          <DataTableColumnHeader column={column} title={t('Top-up Quota')} />
        ),
        cell: ({ row }) => (
          <span>{formatInvoiceQuota(row.original.amount)}</span>
        ),
        size: 140,
      },
      {
        accessorKey: 'payment_method',
        meta: { label: t('Payment Method'), mobileHidden: true },
        header: ({ column }) => (
          <DataTableColumnHeader column={column} title={t('Payment Method')} />
        ),
        cell: ({ row }) => (
          <span>{getPaymentMethodLabel(row.original.payment_method)}</span>
        ),
        enableSorting: false,
        size: 140,
      },
      {
        accessorKey: 'complete_time',
        meta: { label: t('Completed Time'), mobileHidden: true },
        enableSorting: false,
        header: ({ column }) => (
          <DataTableColumnHeader column={column} title={t('Completed Time')} />
        ),
        cell: ({ row }) => (
          <span className='text-muted-foreground text-sm'>
            {formatInvoiceTimestamp(row.original.complete_time)}
          </span>
        ),
        size: 180,
      },
      {
        id: 'invoice_status',
        accessorFn: (row) =>
          row.invoice_applied ? row.invoice_status || 'submitted' : 'available',
        meta: { label: t('Invoice Status'), mobileBadge: true },
        header: ({ column }) => (
          <DataTableColumnHeader column={column} title={t('Invoice Status')} />
        ),
        cell: ({ row }) => {
          const statusConfig = getInvoiceStatusConfig(
            row.original.invoice_applied
              ? row.original.invoice_status || 'submitted'
              : 'available'
          )

          return (
            <StatusBadge
              label={t(statusConfig.label)}
              variant={statusConfig.variant}
              copyable={false}
            />
          )
        },
        enableSorting: false,
        size: 140,
      },
      {
        id: 'actions',
        meta: { label: t('Actions') },
        enableSorting: false,
        enableHiding: false,
        cell: ({ row }) => {
          const { invoice_applied, invoice_id } = row.original

          if (!invoice_applied) {
            return (
              <Button
                variant='outline'
                size='sm'
                onClick={() => opts.onRequestInvoice(row.original)}
              >
                <FileText className='h-3.5 w-3.5' />
                {t('Request Invoice')}
              </Button>
            )
          }

          return (
            <Button
              variant='outline'
              size='sm'
              onClick={
                invoice_id ? () => opts.onViewInvoice(invoice_id) : undefined
              }
              disabled={!invoice_id}
            >
              <Eye className='h-3.5 w-3.5' />
              {t('View Details')}
            </Button>
          )
        },
        minSize: 140,
      },
    ],
    [opts, t]
  )
}
