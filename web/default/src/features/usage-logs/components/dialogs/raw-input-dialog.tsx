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
import { useCallback, useEffect, useMemo, useState } from 'react'
import { Check, Copy, Loader2, RefreshCcw } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import { formatTimestampToDate } from '@/lib/format'
import { useCopyToClipboard } from '@/hooks/use-copy-to-clipboard'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Label } from '@/components/ui/label'
import { ScrollArea } from '@/components/ui/scroll-area'
import { getLogRawInput } from '../../api'
import type { RawInputPayload } from '../../types'

interface RawInputDialogProps {
  requestId: string | null
  open: boolean
  onOpenChange: (open: boolean) => void
}

function MetadataItem({
  label,
  value,
}: {
  label: string
  value: string | number
}) {
  return (
    <div className='rounded-lg border p-3'>
      <div className='text-muted-foreground text-xs'>{label}</div>
      <div className='mt-1 text-sm font-semibold break-all'>{value}</div>
    </div>
  )
}

export function RawInputDialog({
  requestId,
  open,
  onOpenChange,
}: RawInputDialogProps) {
  const { t } = useTranslation()
  const [rawInput, setRawInput] = useState<RawInputPayload | null>(null)
  const [isLoading, setIsLoading] = useState(false)
  const [errorMessage, setErrorMessage] = useState<string | null>(null)
  const { copiedText, copyToClipboard } = useCopyToClipboard({ notify: false })

  const fetchRawInput = useCallback(async () => {
    if (!requestId) return

    setIsLoading(true)
    setErrorMessage(null)

    try {
      const result = await getLogRawInput(requestId)
      if (result.success) {
        setRawInput(result.data || null)
        return
      }

      const message = result.message || t('Failed to load raw input')
      setRawInput(null)
      setErrorMessage(message)
      toast.error(message)
    } catch (error) {
      const message =
        error instanceof Error && error.message
          ? error.message
          : t('Failed to load raw input')
      setRawInput(null)
      setErrorMessage(message)
      toast.error(message)
    } finally {
      setIsLoading(false)
    }
  }, [requestId, t])

  useEffect(() => {
    if (!open) {
      setRawInput(null)
      setErrorMessage(null)
      setIsLoading(false)
      return
    }

    if (!requestId) {
      setRawInput(null)
      setErrorMessage(t('Request ID is missing'))
      return
    }

    void fetchRawInput()
  }, [fetchRawInput, open, requestId, t])

  const payloadText = useMemo(() => {
    if (!rawInput || rawInput.payload == null) {
      return ''
    }

    if (typeof rawInput.payload === 'string') {
      return rawInput.payload
    }

    try {
      return JSON.stringify(rawInput.payload, null, 2)
    } catch {
      return String(rawInput.payload)
    }
  }, [rawInput])

  const handleCopyPayload = async () => {
    if (!payloadText) return
    await copyToClipboard(payloadText)
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className='max-h-[calc(100dvh-2rem)] overflow-hidden max-sm:w-screen max-sm:max-w-none max-sm:rounded-none max-sm:p-4 sm:max-w-4xl'>
        <DialogHeader>
          <DialogTitle>{t('Raw Input')}</DialogTitle>
          <DialogDescription>
            {t(
              'View the original captured request payload and capture metadata for this log entry'
            )}
          </DialogDescription>
        </DialogHeader>

        <ScrollArea className='max-h-[calc(100dvh-8rem)] pr-4 sm:max-h-[72vh]'>
          {isLoading ? (
            <div className='flex items-center justify-center py-12'>
              <Loader2 className='text-muted-foreground size-6 animate-spin' />
            </div>
          ) : errorMessage ? (
            <div className='space-y-3 py-6 text-center'>
              <p className='text-muted-foreground text-sm'>{errorMessage}</p>
              {requestId && (
                <Button variant='outline' size='sm' onClick={fetchRawInput}>
                  <RefreshCcw className='mr-2 size-4' />
                  {t('Retry')}
                </Button>
              )}
            </div>
          ) : rawInput ? (
            <div className='space-y-4 py-2'>
              <div className='grid gap-3 sm:grid-cols-2 lg:grid-cols-3'>
                <MetadataItem
                  label={t('Request ID')}
                  value={rawInput.request_id || '-'}
                />
                <MetadataItem
                  label={t('Capture Status')}
                  value={rawInput.capture_status || '-'}
                />
                <MetadataItem
                  label={t('Request Path')}
                  value={rawInput.request_path || '-'}
                />
                <MetadataItem
                  label={t('Request Model')}
                  value={rawInput.requested_model_name || '-'}
                />
                <MetadataItem
                  label={t('Final Model')}
                  value={rawInput.final_model_name || '-'}
                />
                <MetadataItem
                  label={t('Payload Size')}
                  value={rawInput.payload_size ?? '-'}
                />
                <MetadataItem
                  label={t('Created At')}
                  value={
                    rawInput.created_at
                      ? formatTimestampToDate(rawInput.created_at)
                      : '-'
                  }
                />
                <MetadataItem
                  label={t('Failure Reason')}
                  value={rawInput.failure_reason || '-'}
                />
              </div>

              <div className='space-y-2'>
                <div className='flex items-center justify-between gap-3'>
                  <Label className='text-sm font-semibold'>
                    {t('Payload')}
                  </Label>
                  <Button
                    variant='outline'
                    size='sm'
                    onClick={handleCopyPayload}
                    disabled={!payloadText}
                  >
                    {copiedText === payloadText ? (
                      <Check className='mr-2 size-4 text-green-600' />
                    ) : (
                      <Copy className='mr-2 size-4' />
                    )}
                    {t('Copy')}
                  </Button>
                </div>

                {payloadText ? (
                  <pre className='bg-muted/40 max-h-[52vh] overflow-auto rounded-lg border p-4 font-mono text-xs leading-relaxed break-words whitespace-pre-wrap'>
                    {payloadText}
                  </pre>
                ) : (
                  <div className='text-muted-foreground rounded-lg border border-dashed p-6 text-center text-sm'>
                    {t('Current record has no raw input to display')}
                  </div>
                )}
              </div>
            </div>
          ) : (
            <div className='text-muted-foreground py-12 text-center text-sm'>
              {t('No raw input data available')}
            </div>
          )}
        </ScrollArea>
      </DialogContent>
    </Dialog>
  )
}
