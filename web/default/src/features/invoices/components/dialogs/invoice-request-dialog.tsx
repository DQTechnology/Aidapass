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
import { useEffect } from 'react'
import { type Resolver, useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import { Button } from '@/components/ui/button'
import {
  Form,
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import { Textarea } from '@/components/ui/textarea'
import { createInvoice, isInvoiceToastHandled } from '../../api'
import { translateInvoiceApiError } from '../../lib/errors'
import {
  getInvoiceFormSchema,
  INVOICE_FORM_DEFAULT_VALUES,
  transformInvoiceFormToPayload,
  type InvoiceFormValues,
} from '../../lib/form'
import {
  formatInvoiceMoney,
  formatInvoiceQuota,
  getPaymentMethodLabel,
} from '../../lib/format'
import type { InvoiceTopUpRow } from '../../types'

interface InvoiceRequestDialogProps {
  row: InvoiceTopUpRow | null
  open: boolean
  onOpenChange: (open: boolean) => void
  onSubmitted: () => void
}

const COMPANY_FIELD_NAMES = [
  'tax_id',
  'registered_address',
  'registered_phone',
  'bank_name',
  'bank_account',
] as const satisfies readonly (keyof InvoiceFormValues)[]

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

function isValidTopUpRow(row: InvoiceTopUpRow | null): row is InvoiceTopUpRow {
  return !!row && Number.isFinite(row.topup_id) && row.topup_id > 0
}

function SummaryItem(props: { label: string; value: string }) {
  return (
    <div className='space-y-1'>
      <dt className='text-muted-foreground text-xs font-medium'>
        {props.label}
      </dt>
      <dd className='text-sm font-medium break-all'>{props.value}</dd>
    </div>
  )
}

export function InvoiceRequestDialog({
  row,
  open,
  onOpenChange,
  onSubmitted,
}: InvoiceRequestDialogProps) {
  const { t } = useTranslation()
  const form = useForm<InvoiceFormValues>({
    resolver: zodResolver(
      getInvoiceFormSchema(t)
    ) as unknown as Resolver<InvoiceFormValues>,
    defaultValues: INVOICE_FORM_DEFAULT_VALUES,
  })

  const titleType = form.watch('title_type')
  const invoiceType = form.watch('invoice_type')
  const isCompanyTitle = titleType === 'company'
  const isSpecialInvoice = invoiceType === 'special'

  const resetCompanyFields = () => {
    for (const fieldName of COMPANY_FIELD_NAMES) {
      const currentValue = form.getValues(fieldName)
      if (currentValue !== '') {
        form.setValue(fieldName, '', {
          shouldDirty: true,
          shouldTouch: true,
          shouldValidate: false,
        })
      }
    }
  }

  useEffect(() => {
    if (!open) {
      form.reset(INVOICE_FORM_DEFAULT_VALUES)
      return
    }

    form.reset(INVOICE_FORM_DEFAULT_VALUES)
  }, [form, open, row?.topup_id])

  const handleTitleTypeChange = (value: InvoiceFormValues['title_type']) => {
    form.setValue('title_type', value, {
      shouldDirty: true,
      shouldTouch: true,
      shouldValidate: true,
    })

    if (value !== 'personal') {
      return
    }

    if (form.getValues('invoice_type') !== 'normal') {
      form.setValue('invoice_type', 'normal', {
        shouldDirty: true,
        shouldTouch: true,
        shouldValidate: true,
      })
    }

    resetCompanyFields()
    void form.trigger(COMPANY_FIELD_NAMES)
  }

  const handleSubmit = async (values: InvoiceFormValues) => {
    if (!isValidTopUpRow(row)) {
      toast.error(t('Invalid top-up order'))
      return
    }

    const fallbackMessage = 'Failed to submit invoice request'

    try {
      const result = await createInvoice(
        transformInvoiceFormToPayload(values, row.topup_id)
      )

      if (!result.success) {
        toast.error(
          translateInvoiceApiError(result.message, fallbackMessage, t)
        )
        return
      }

      toast.success(t('Invoice request submitted'))
      onSubmitted()
      onOpenChange(false)
    } catch (error) {
      if (isInvoiceToastHandled(error)) {
        return
      }

      toast.error(
        translateInvoiceApiError(
          getInvoiceErrorMessage(error, fallbackMessage),
          fallbackMessage,
          t
        )
      )
    }
  }

  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetContent className='flex h-dvh w-full flex-col gap-0 overflow-hidden p-0 sm:max-w-2xl'>
        <SheetHeader className='border-b px-4 py-3 text-start sm:px-6 sm:py-4'>
          <SheetTitle>{t('Request Invoice')}</SheetTitle>
          <SheetDescription>
            {t('Submit invoice information for this completed top-up order.')}
          </SheetDescription>
        </SheetHeader>

        <Form {...form}>
          <form
            id='invoice-request-form'
            onSubmit={form.handleSubmit(handleSubmit)}
            className='flex flex-1 flex-col overflow-hidden'
          >
            <div className='flex-1 space-y-6 overflow-y-auto px-4 py-4 sm:px-6'>
              <section
                aria-label={t('Order Summary')}
                className='bg-muted/40 rounded-lg border p-4'
              >
                <h3 className='text-sm font-semibold'>{t('Order Summary')}</h3>
                <dl className='mt-3 grid gap-4 sm:grid-cols-2'>
                  <SummaryItem
                    label={t('Order Number')}
                    value={isValidTopUpRow(row) ? row.trade_no || '-' : '-'}
                  />
                  <SummaryItem
                    label={t('Paid Amount')}
                    value={
                      isValidTopUpRow(row) ? formatInvoiceMoney(row.money) : '-'
                    }
                  />
                  <SummaryItem
                    label={t('Top-up Quota')}
                    value={
                      isValidTopUpRow(row)
                        ? formatInvoiceQuota(row.amount)
                        : '-'
                    }
                  />
                  <SummaryItem
                    label={t('Payment Method')}
                    value={
                      isValidTopUpRow(row)
                        ? t(getPaymentMethodLabel(row.payment_method))
                        : '-'
                    }
                  />
                </dl>
              </section>

              <div className='grid gap-4 sm:grid-cols-2'>
                <FormField
                  control={form.control}
                  name='title_type'
                  render={({ field }) => (
                    <FormItem className='space-y-3'>
                      <FormLabel>{t('Title Type')}</FormLabel>
                      <FormControl>
                        <RadioGroup
                          value={field.value}
                          onValueChange={(value) =>
                            handleTitleTypeChange(
                              value as InvoiceFormValues['title_type']
                            )
                          }
                          className='grid gap-3 sm:grid-cols-2'
                        >
                          <div className='flex items-center gap-2 rounded-md border px-3 py-2'>
                            <RadioGroupItem
                              value='personal'
                              id='invoice-title-personal'
                            />
                            <Label
                              htmlFor='invoice-title-personal'
                              className='cursor-pointer'
                            >
                              {t('Personal')}
                            </Label>
                          </div>
                          <div className='flex items-center gap-2 rounded-md border px-3 py-2'>
                            <RadioGroupItem
                              value='company'
                              id='invoice-title-company'
                            />
                            <Label
                              htmlFor='invoice-title-company'
                              className='cursor-pointer'
                            >
                              {t('Company')}
                            </Label>
                          </div>
                        </RadioGroup>
                      </FormControl>
                      <FormMessage />
                    </FormItem>
                  )}
                />

                <FormField
                  control={form.control}
                  name='invoice_type'
                  render={({ field }) => (
                    <FormItem className='space-y-3'>
                      <FormLabel>{t('Invoice Type')}</FormLabel>
                      <FormControl>
                        <RadioGroup
                          value={field.value}
                          onValueChange={(value) =>
                            field.onChange(
                              value as InvoiceFormValues['invoice_type']
                            )
                          }
                          className='grid gap-3'
                        >
                          <div className='flex items-center gap-2 rounded-md border px-3 py-2'>
                            <RadioGroupItem
                              value='normal'
                              id='invoice-type-normal'
                            />
                            <Label
                              htmlFor='invoice-type-normal'
                              className='cursor-pointer'
                            >
                              {t('Normal Invoice')}
                            </Label>
                          </div>
                          <div className='flex items-center gap-2 rounded-md border px-3 py-2'>
                            <RadioGroupItem
                              value='special'
                              id='invoice-type-special'
                              disabled={!isCompanyTitle}
                            />
                            <Label
                              htmlFor='invoice-type-special'
                              className={
                                isCompanyTitle
                                  ? 'cursor-pointer'
                                  : 'text-muted-foreground cursor-not-allowed'
                              }
                            >
                              {t('Special VAT Invoice')}
                            </Label>
                          </div>
                        </RadioGroup>
                      </FormControl>
                      {!isCompanyTitle && (
                        <FormDescription>
                          {t(
                            'Special VAT invoices are only available for company titles.'
                          )}
                        </FormDescription>
                      )}
                      <FormMessage />
                    </FormItem>
                  )}
                />
              </div>

              <div className='grid gap-4 sm:grid-cols-2'>
                <FormField
                  control={form.control}
                  name='buyer_name'
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>{t('Invoice Title')}</FormLabel>
                      <FormControl>
                        <Input
                          {...field}
                          placeholder={
                            isCompanyTitle
                              ? t('Enter company name')
                              : t('Enter your name')
                          }
                        />
                      </FormControl>
                      <FormMessage />
                    </FormItem>
                  )}
                />

                <FormField
                  control={form.control}
                  name='email'
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>{t('Receiving Email')}</FormLabel>
                      <FormControl>
                        <Input
                          {...field}
                          type='email'
                          autoComplete='email'
                          placeholder={t('Enter receiving email')}
                        />
                      </FormControl>
                      <FormMessage />
                    </FormItem>
                  )}
                />
              </div>

              {isCompanyTitle && (
                <div className='space-y-4'>
                  <div className='grid gap-4 sm:grid-cols-2'>
                    <FormField
                      control={form.control}
                      name='tax_id'
                      render={({ field }) => (
                        <FormItem>
                          <FormLabel>{t('Tax ID')}</FormLabel>
                          <FormControl>
                            <Input
                              {...field}
                              placeholder={t('Enter tax identification number')}
                            />
                          </FormControl>
                          <FormMessage />
                        </FormItem>
                      )}
                    />
                  </div>

                  {isSpecialInvoice && (
                    <div className='grid gap-4 sm:grid-cols-2'>
                      <FormField
                        control={form.control}
                        name='registered_address'
                        render={({ field }) => (
                          <FormItem>
                            <FormLabel>{t('Registered Address')}</FormLabel>
                            <FormControl>
                              <Input
                                {...field}
                                placeholder={t('Enter registered address')}
                              />
                            </FormControl>
                            <FormMessage />
                          </FormItem>
                        )}
                      />

                      <FormField
                        control={form.control}
                        name='registered_phone'
                        render={({ field }) => (
                          <FormItem>
                            <FormLabel>{t('Registered Phone')}</FormLabel>
                            <FormControl>
                              <Input
                                {...field}
                                autoComplete='tel'
                                placeholder={t('Enter registered phone')}
                              />
                            </FormControl>
                            <FormMessage />
                          </FormItem>
                        )}
                      />

                      <FormField
                        control={form.control}
                        name='bank_name'
                        render={({ field }) => (
                          <FormItem>
                            <FormLabel>{t('Bank Name')}</FormLabel>
                            <FormControl>
                              <Input
                                {...field}
                                placeholder={t('Enter bank name')}
                              />
                            </FormControl>
                            <FormMessage />
                          </FormItem>
                        )}
                      />

                      <FormField
                        control={form.control}
                        name='bank_account'
                        render={({ field }) => (
                          <FormItem>
                            <FormLabel>{t('Bank Account')}</FormLabel>
                            <FormControl>
                              <Input
                                {...field}
                                placeholder={t('Enter bank account')}
                              />
                            </FormControl>
                            <FormMessage />
                          </FormItem>
                        )}
                      />
                    </div>
                  )}
                </div>
              )}

              <FormField
                control={form.control}
                name='remark'
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>{t('Remark')}</FormLabel>
                    <FormControl>
                      <Textarea
                        {...field}
                        rows={4}
                        placeholder={t('Add any invoice note if needed')}
                      />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
            </div>

            <SheetFooter className='border-t px-4 py-3 sm:flex-row sm:justify-end sm:px-6'>
              <Button
                type='button'
                variant='outline'
                onClick={() => onOpenChange(false)}
              >
                {t('Cancel')}
              </Button>
              <Button
                type='submit'
                form='invoice-request-form'
                disabled={form.formState.isSubmitting}
              >
                {form.formState.isSubmitting
                  ? t('Submitting...')
                  : t('Submit Request')}
              </Button>
            </SheetFooter>
          </form>
        </Form>
      </SheetContent>
    </Sheet>
  )
}
