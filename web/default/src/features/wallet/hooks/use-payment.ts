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
import { useState, useCallback } from 'react'
import i18next from 'i18next'
import { toast } from 'sonner'
import {
  calculateAmount,
  calculateStripeAmount,
  calculateWaffoPancakeAmount,
  requestPayment,
  requestStripePayment,
  isApiSuccess,
} from '../api'
import {
  isStripePayment,
  isWaffoPancakePayment,
  submitPaymentForm,
} from '../lib'
import type { QrCodePaymentData } from '../types'

type PaymentProcessResult = {
  success: boolean
  qrCodePayment?: QrCodePaymentData
}

function isQrCodePaymentData(data: unknown): data is QrCodePaymentData {
  if (!data || typeof data !== 'object') {
    return false
  }

  const value = data as Partial<QrCodePaymentData>
  return value.display_mode === 'qr_code' && typeof value.trade_no === 'string'
}

function getPayLink(data: unknown): string | undefined {
  if (!data || typeof data !== 'object') {
    return undefined
  }

  const value = data as { pay_link?: unknown }
  return typeof value.pay_link === 'string' ? value.pay_link : undefined
}

function isPaymentFormData(data: unknown): data is Record<string, unknown> {
  return !!data && typeof data === 'object' && !isQrCodePaymentData(data)
}

// ============================================================================
// Payment Hook
// ============================================================================

export function usePayment() {
  const [amount, setAmount] = useState<number>(0)
  const [calculating, setCalculating] = useState(false)
  const [processing, setProcessing] = useState(false)

  // Calculate payment amount
  const calculatePaymentAmount = useCallback(
    async (topupAmount: number, paymentType: string) => {
      try {
        setCalculating(true)

        const isStripe = isStripePayment(paymentType)
        const isPancake = isWaffoPancakePayment(paymentType)
        const response = isStripe
          ? await calculateStripeAmount({ amount: topupAmount })
          : isPancake
            ? await calculateWaffoPancakeAmount({ amount: topupAmount })
            : await calculateAmount({ amount: topupAmount })

        if (isApiSuccess(response) && response.data) {
          const calculatedAmount = parseFloat(response.data)
          setAmount(calculatedAmount)
          return calculatedAmount
        }

        // Don't show error for calculation, just set to 0
        setAmount(0)
        return 0
      } catch (_error) {
        setAmount(0)
        return 0
      } finally {
        setCalculating(false)
      }
    },
    []
  )

  // Process payment
  const processPayment = useCallback(
    async (
      topupAmount: number,
      paymentType: string
    ): Promise<PaymentProcessResult> => {
      try {
        setProcessing(true)

        const isStripe = isStripePayment(paymentType)
        const amount = Math.floor(topupAmount)

        const response = isStripe
          ? await requestStripePayment({
              amount,
              payment_method: 'stripe',
            })
          : await requestPayment({
              amount,
              payment_method: paymentType,
            })

        if (!isApiSuccess(response)) {
          toast.error(response.message || i18next.t('Payment request failed'))
          return { success: false }
        }

        // Handle Stripe payment
        const payLink = getPayLink(response.data)
        if (isStripe && payLink) {
          window.open(payLink, '_blank')
          toast.success(i18next.t('Redirecting to payment page...'))
          return { success: true }
        }

        if (!isStripe && isQrCodePaymentData(response.data)) {
          return { success: false, qrCodePayment: response.data }
        }

        // Handle non-Stripe payment
        if (!isStripe && isPaymentFormData(response.data)) {
          const url = (response as unknown as { url?: string }).url
          if (url) {
            submitPaymentForm(url, response.data)
            toast.success(i18next.t('Redirecting to payment page...'))
            return { success: true }
          }
        }

        return { success: false }
      } catch (_error) {
        toast.error(i18next.t('Payment request failed'))
        return { success: false }
      } finally {
        setProcessing(false)
      }
    },
    []
  )

  return {
    amount,
    calculating,
    processing,
    calculatePaymentAmount,
    processPayment,
    setAmount,
  }
}
