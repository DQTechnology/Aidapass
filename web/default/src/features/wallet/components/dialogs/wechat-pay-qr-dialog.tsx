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
import { QRCodeSVG } from 'qrcode.react'
import { useTranslation } from 'react-i18next'
import { formatTimestamp } from '@/lib/format'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { CopyButton } from '@/components/copy-button'
import { startPaymentStatusPolling } from '../../lib'
import type { QrCodePaymentData } from '../../types'

type WeChatPayQrDialogProps = {
  open: boolean
  payData: QrCodePaymentData | null
  onOpenChange: (open: boolean) => void
  fetchStatus: () => Promise<string | null | undefined>
  onSuccess?: (payData: QrCodePaymentData) => void
  onFailed?: (payData: QrCodePaymentData) => void
  onExpired?: (payData: QrCodePaymentData) => void
}

export function WeChatPayQrDialog({
  open,
  payData,
  onOpenChange,
  fetchStatus,
  onSuccess,
  onFailed,
  onExpired,
}: WeChatPayQrDialogProps) {
  const { t } = useTranslation()
  const latestRef = useRef({
    fetchStatus,
    onOpenChange,
    onSuccess,
    onFailed,
    onExpired,
    payData,
  })

  latestRef.current = {
    fetchStatus,
    onOpenChange,
    onSuccess,
    onFailed,
    onExpired,
    payData,
  }

  useEffect(() => {
    if (!open || !payData?.trade_no) {
      return undefined
    }

    return startPaymentStatusPolling({
      fetchStatus: () => latestRef.current.fetchStatus(),
      onSuccess: () => {
        const currentPayData = latestRef.current.payData
        if (currentPayData) {
          latestRef.current.onSuccess?.(currentPayData)
        }
        latestRef.current.onOpenChange(false)
      },
      onFailed: () => {
        const currentPayData = latestRef.current.payData
        if (currentPayData) {
          latestRef.current.onFailed?.(currentPayData)
        }
        latestRef.current.onOpenChange(false)
      },
      onExpired: () => {
        const currentPayData = latestRef.current.payData
        if (currentPayData) {
          latestRef.current.onExpired?.(currentPayData)
        }
        latestRef.current.onOpenChange(false)
      },
      intervalMs: (payData.poll_interval_seconds || 3) * 1000,
    })
  }, [open, payData?.poll_interval_seconds, payData?.trade_no])

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className='max-sm:w-[calc(100vw-1.5rem)] sm:max-w-md'>
        <DialogHeader>
          <DialogTitle>{t('WeChat Pay')}</DialogTitle>
          <DialogDescription>
            {t('Scan the QR code with WeChat to complete payment.')}
          </DialogDescription>
        </DialogHeader>

        <div className='space-y-4'>
          <div className='bg-muted/40 flex justify-center rounded-lg border p-4'>
            {payData?.code_url ? (
              <div className='rounded-lg bg-white p-4 shadow-sm'>
                <QRCodeSVG value={payData.code_url} size={220} />
              </div>
            ) : (
              <p className='text-destructive text-sm'>
                {t('Failed to load QR code')}
              </p>
            )}
          </div>

          <div className='rounded-lg border text-sm'>
            <div className='flex items-center justify-between gap-3 border-b px-3 py-2'>
              <span className='text-muted-foreground'>{t('Order No.')}</span>
              <span className='flex min-w-0 items-center gap-1 font-mono'>
                <span className='truncate'>{payData?.trade_no || '-'}</span>
                {payData?.trade_no && <CopyButton value={payData.trade_no} />}
              </span>
            </div>
            <div className='flex items-center justify-between gap-3 px-3 py-2'>
              <span className='text-muted-foreground'>
                {t('Expiration Time')}
              </span>
              <span>
                {payData?.expire_at ? formatTimestamp(payData.expire_at) : '-'}
              </span>
            </div>
          </div>

          <Button
            type='button'
            variant='outline'
            className='w-full'
            onClick={() => onOpenChange(false)}
          >
            {t('Close')}
          </Button>
        </div>
      </DialogContent>
    </Dialog>
  )
}
