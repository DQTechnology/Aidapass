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
type PaymentStatus = 'pending' | 'success' | 'failed' | 'expired' | string

type PaymentStatusPollingOptions = {
  fetchStatus: () => Promise<PaymentStatus | null | undefined>
  onSuccess?: () => void
  onFailed?: () => void
  onExpired?: () => void
  intervalMs?: number
}

export function startPaymentStatusPolling({
  fetchStatus,
  onSuccess,
  onFailed,
  onExpired,
  intervalMs = 3000,
}: PaymentStatusPollingOptions) {
  let stopped = false
  let polling = false

  const stop = () => {
    if (stopped) {
      return
    }
    stopped = true
    clearInterval(timer)
  }

  const poll = async () => {
    if (stopped || polling) {
      return
    }

    polling = true
    try {
      const status = await fetchStatus()
      if (stopped) {
        return
      }

      if (status === 'success') {
        stop()
        onSuccess?.()
      } else if (status === 'failed') {
        stop()
        onFailed?.()
      } else if (status === 'expired') {
        stop()
        onExpired?.()
      }
    } catch {
      // Transient polling errors retry on the next interval.
    } finally {
      polling = false
    }
  }

  const timer = setInterval(poll, intervalMs)
  poll()

  return stop
}
