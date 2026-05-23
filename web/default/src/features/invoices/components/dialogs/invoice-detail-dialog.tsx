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
import { useEffect, useRef } from 'react'
import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Skeleton } from '@/components/ui/skeleton'
import { StatusBadge } from '@/components/status-badge'
import { getInvoice, isInvoiceToastHandled } from '../../api'
import { translateInvoiceApiError } from '../../lib/errors'
import {
  emptyInvoiceValue,
  getInvoiceStatusConfig,
  getInvoiceTitleTypeLabel,
  getInvoiceTypeLabel,
} from '../../lib/format'
import type { Invoice } from '../../types'

interface InvoiceDetailDialogProps {
  invoiceId: number | null
  open: boolean
  onOpenChange: (open: boolean) => void
}

interface InvoiceDetailContentProps {
  invoiceId: number
}

function getInvoiceErrorMessage(
  error: unknown,
  fallbackMessage: string
): string {
  if (error && typeof error === 'object') {
    const responseMessage = (
      error as {
        response?: { data?: { message?: unknown } }
      }
    )?.response?.data?.message

    if (typeof responseMessage === 'string' && responseMessage.trim() !== '') {
      return responseMessage
    }
  }

  if (error instanceof Error && error.message.trim() !== '') {
    return error.message
  }

  return fallbackMessage
}

function DetailItem(props: { label: string; value: React.ReactNode }) {
  return (
    <div className='space-y-1 rounded-lg border p-3'>
      <div className='text-muted-foreground text-xs font-medium'>
        {props.label}
      </div>
      <div className='text-sm break-all'>{props.value}</div>
    </div>
  )
}

function DetailSkeleton() {
  return (
    <div className='grid gap-3 sm:grid-cols-2'>
      {Array.from({ length: 12 }).map((_, index) => (
        <div key={index} className='space-y-2 rounded-lg border p-3'>
          <Skeleton className='h-3 w-28' />
          <Skeleton className='h-4 w-full' />
        </div>
      ))}
    </div>
  )
}

export function InvoiceDetailDialog({
  invoiceId,
  open,
  onOpenChange,
}: InvoiceDetailDialogProps) {
  const { t } = useTranslation()

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className='flex max-h-[90vh] flex-col gap-0 overflow-hidden p-0 sm:max-w-2xl'>
        <DialogHeader className='border-b px-4 py-3 text-start sm:px-6 sm:py-4'>
          <DialogTitle>{t('Invoice Details')}</DialogTitle>
          <DialogDescription>
            {t('Review the submitted invoice application information.')}
          </DialogDescription>
        </DialogHeader>

        <div className='flex-1 overflow-y-auto px-4 py-4 sm:px-6'>
          {open && invoiceId != null ? (
            <InvoiceDetailContent invoiceId={invoiceId} />
          ) : (
            <div className='text-muted-foreground text-sm'>
              {t('Failed to load invoice details')}
            </div>
          )}
        </div>

        <DialogFooter className='border-t px-4 py-3 sm:px-6'>
          <Button
            type='button'
            variant='outline'
            onClick={() => onOpenChange(false)}
          >
            {t('Close')}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}

function InvoiceDetailContent({ invoiceId }: InvoiceDetailContentProps) {
  const { t } = useTranslation()
  const hasToastedRef = useRef(false)
  const fallbackMessage = 'Failed to load invoice details'

  const { data, error, isError, isLoading } = useQuery<Invoice | null, Error>({
    queryKey: ['invoice-detail', invoiceId, fallbackMessage],
    retry: false,
    staleTime: 0,
    gcTime: 0,
    queryFn: async () => {
      let result

      try {
        result = await getInvoice(invoiceId)
      } catch (error) {
        const detailError = new Error(
          getInvoiceErrorMessage(error, fallbackMessage),
          {
            cause: error,
          }
        ) as Error & { invoiceToastHandled?: boolean }

        if (isInvoiceToastHandled(error)) {
          detailError.invoiceToastHandled = true
        }

        throw detailError
      }

      if (!result.success) {
        throw new Error(result.message || fallbackMessage)
      }

      return result.data ?? null
    },
  })

  useEffect(() => {
    if (!isError || hasToastedRef.current || isInvoiceToastHandled(error)) {
      return
    }

    toast.error(
      translateInvoiceApiError(
        error instanceof Error ? error.message : fallbackMessage,
        fallbackMessage,
        t
      )
    )
    hasToastedRef.current = true
  }, [error, fallbackMessage, isError, t])

  if (isLoading) {
    return <DetailSkeleton />
  }

  if (!data) {
    return (
      <div className='text-muted-foreground text-sm'>
        {t('Failed to load invoice details')}
      </div>
    )
  }

  const statusConfig = getInvoiceStatusConfig(data.status)

  return (
    <div className='grid gap-3 sm:grid-cols-2'>
      <DetailItem
        label={t('Application Status')}
        value={
          <StatusBadge
            label={t(statusConfig.label)}
            variant={statusConfig.variant}
            copyable={false}
          />
        }
      />
      <DetailItem
        label={t('Order Number')}
        value={String(emptyInvoiceValue(data.trade_no))}
      />
      <DetailItem
        label={t('Invoice Type')}
        value={t(getInvoiceTypeLabel(data.invoice_type))}
      />
      <DetailItem
        label={t('Title Type')}
        value={t(getInvoiceTitleTypeLabel(data.title_type))}
      />
      <DetailItem
        label={t('Invoice Title')}
        value={String(emptyInvoiceValue(data.buyer_name))}
      />
      <DetailItem
        label={t('Tax ID')}
        value={String(emptyInvoiceValue(data.tax_id))}
      />
      <DetailItem
        label={t('Registered Address')}
        value={String(emptyInvoiceValue(data.registered_address))}
      />
      <DetailItem
        label={t('Registered Phone')}
        value={String(emptyInvoiceValue(data.registered_phone))}
      />
      <DetailItem
        label={t('Bank Name')}
        value={String(emptyInvoiceValue(data.bank_name))}
      />
      <DetailItem
        label={t('Bank Account')}
        value={String(emptyInvoiceValue(data.bank_account))}
      />
      <DetailItem
        label={t('Receiving Email')}
        value={String(emptyInvoiceValue(data.email))}
      />
      <DetailItem
        label={t('Remark')}
        value={String(emptyInvoiceValue(data.remark))}
      />
    </div>
  )
}
