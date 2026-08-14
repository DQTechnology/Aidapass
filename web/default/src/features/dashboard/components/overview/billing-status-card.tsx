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
import { useQuery } from '@tanstack/react-query'
import { Link } from '@tanstack/react-router'
import {
  ArrowRight,
  Crown,
  WalletCards,
} from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { formatNumber, formatQuota, formatTimestampToDate } from '@/lib/format'
import { cn } from '@/lib/utils'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import {
  getPublicPlans,
  getSelfSubscriptionFull,
} from '@/features/subscriptions/api'
import type {
  PlanRecord,
  SelfSubscriptionData,
  UserSubscriptionRecord,
} from '@/features/subscriptions/types'

interface BillingStatusCardProps {
  walletBalance: number
}

interface BillingStatusData {
  subscriptionData?: SelfSubscriptionData
  plans: PlanRecord[]
}

type BillingPreference =
  | 'subscription_first'
  | 'wallet_first'
  | 'subscription_only'
  | 'wallet_only'

const BILLING_PREFERENCE_META: Record<
  BillingPreference,
  {
    primaryLabelKey: string
    secondaryLabelKey: string
    descriptionKey: string
  }
> = {
  subscription_first: {
    primaryLabelKey: 'Subscription First',
    secondaryLabelKey: 'Wallet fallback',
    descriptionKey:
      'Requests use active subscription quota first. Wallet balance is used after subscription quota is depleted.',
  },
  wallet_first: {
    primaryLabelKey: 'Wallet First',
    secondaryLabelKey: 'Subscription fallback',
    descriptionKey:
      'Requests use wallet balance first. Active subscription quota is used after wallet balance is depleted.',
  },
  subscription_only: {
    primaryLabelKey: 'Subscription Only',
    secondaryLabelKey: 'No wallet fallback',
    descriptionKey:
      'Requests only use active subscription quota. Wallet balance will not be used as fallback.',
  },
  wallet_only: {
    primaryLabelKey: 'Wallet Only',
    secondaryLabelKey: 'No subscription fallback',
    descriptionKey:
      'Requests only use wallet balance. Active subscription quota will not be used.',
  },
}

function normalizeBillingPreference(value?: string): BillingPreference {
  if (
    value === 'subscription_first' ||
    value === 'wallet_first' ||
    value === 'subscription_only' ||
    value === 'wallet_only'
  ) {
    return value
  }

  return 'subscription_first'
}

function isSubscriptionPreference(value: BillingPreference): boolean {
  return value === 'subscription_first' || value === 'subscription_only'
}

function isActiveSubscription(record: UserSubscriptionRecord): boolean {
  const subscription = record.subscription
  const now = Date.now() / 1000

  return subscription.status === 'active' && subscription.end_time > now
}

function getRemainingDays(record: UserSubscriptionRecord): number {
  const endTime = Number(record.subscription.end_time || 0)
  if (!endTime) return 0

  return Math.max(0, Math.ceil((endTime - Date.now() / 1000) / 86400))
}

async function fetchBillingStatusData(): Promise<BillingStatusData> {
  const [subscriptionResult, plansResult] = await Promise.allSettled([
    getSelfSubscriptionFull(),
    getPublicPlans(),
  ])

  const subscriptionData =
    subscriptionResult.status === 'fulfilled' &&
    subscriptionResult.value.success
      ? subscriptionResult.value.data
      : undefined

  const plans =
    plansResult.status === 'fulfilled' && plansResult.value.success
      ? plansResult.value.data || []
      : []

  return {
    subscriptionData,
    plans,
  }
}

function BillingStatusSkeleton() {
  return (
    <div className='space-y-3'>
      <Skeleton className='h-16 w-full rounded-xl' />
      <Skeleton className='h-32 w-full rounded-xl' />
      <Skeleton className='h-14 w-full rounded-xl' />
    </div>
  )
}

export function BillingStatusCard({ walletBalance }: BillingStatusCardProps) {
  const { t } = useTranslation()

  const billingQuery = useQuery({
    queryKey: ['dashboard', 'overview', 'billing-status'],
    queryFn: fetchBillingStatusData,
    staleTime: 0,
    refetchOnMount: 'always',
  })

  const planTitleMap = useMemo(() => {
    const map = new Map<number, string>()
    for (const planRecord of billingQuery.data?.plans ?? []) {
      if (planRecord.plan?.id) {
        map.set(planRecord.plan.id, planRecord.plan.title || '')
      }
    }
    return map
  }, [billingQuery.data?.plans])

  const activeSubscription = useMemo(() => {
    const subscriptions = billingQuery.data?.subscriptionData?.subscriptions ?? []
    return subscriptions.find(isActiveSubscription) ?? null
  }, [billingQuery.data?.subscriptionData?.subscriptions])

  const subscription = activeSubscription?.subscription
  const hasActiveSubscription = Boolean(subscription)
  const planTitle = subscription
    ? planTitleMap.get(subscription.plan_id) || t('Subscription')
    : ''
  const totalAmount = Number(subscription?.amount_total || 0)
  const usedAmount = Number(subscription?.amount_used || 0)
  const hasQuotaLimit = totalAmount > 0
  const remainingAmount = hasQuotaLimit
    ? Math.max(0, totalAmount - usedAmount)
    : 0
  const usedPercent = hasQuotaLimit
    ? Math.min(100, Math.max(0, (usedAmount / totalAmount) * 100))
    : 0
  const remainingPercent = hasQuotaLimit
    ? Math.min(100, Math.max(0, (remainingAmount / totalAmount) * 100))
    : 100
  const savedBillingPreference = normalizeBillingPreference(
    billingQuery.data?.subscriptionData?.billing_preference
  )
  const effectiveBillingPreference =
    !hasActiveSubscription && isSubscriptionPreference(savedBillingPreference)
      ? 'wallet_first'
      : savedBillingPreference
  const billingPreferenceMeta =
    BILLING_PREFERENCE_META[effectiveBillingPreference]

  return (
    <div className='flex min-h-full flex-col gap-3 border-t p-4 sm:p-5 xl:border-t-0 xl:border-l'>
      <div className='flex flex-wrap items-center justify-between gap-3'>
        <div className='flex min-w-0 items-center gap-2'>
          <Crown className='text-muted-foreground size-4 shrink-0' />
          <h3 className='truncate text-base font-semibold'>
            {t('Billing Status')}
          </h3>
          <span
            className={cn(
              'rounded-md border px-1.5 py-0.5 text-xs font-medium',
              hasActiveSubscription
                ? 'border-success/25 bg-success/10 text-success'
                : 'border-border bg-muted text-muted-foreground'
            )}
          >
            {hasActiveSubscription ? t('Subscription active') : t('No Active')}
          </span>
        </div>
      </div>

      {billingQuery.isLoading ? (
        <BillingStatusSkeleton />
      ) : (
        <>
          <div className='rounded-xl border bg-background/60 p-3'>
            <div className='flex items-center gap-2 text-xs font-medium'>
              <span className='bg-success text-success-foreground flex size-5 shrink-0 items-center justify-center rounded-full text-[11px]'>
                1
              </span>
              <span className='shrink-0'>
                {t(billingPreferenceMeta.primaryLabelKey)}
              </span>
              <span className='border-border min-w-8 flex-1 border-t border-dashed' />
              <span className='bg-muted text-muted-foreground flex size-5 shrink-0 items-center justify-center rounded-full text-[11px]'>
                2
              </span>
              <span className='shrink-0'>
                {t(billingPreferenceMeta.secondaryLabelKey)}
              </span>
            </div>
            <p className='text-muted-foreground mt-2 text-xs leading-relaxed'>
              {t(billingPreferenceMeta.descriptionKey)}
            </p>
          </div>

          {subscription ? (
            <div className='rounded-xl border bg-background/60 p-3'>
              <div className='flex flex-wrap items-start justify-between gap-2'>
                <div className='min-w-0'>
                  <div className='truncate text-sm font-semibold'>
                    {planTitle} - {t('Subscription')} #{subscription.id}
                  </div>
                  <div className='text-muted-foreground mt-1 text-xs'>
                    {t('Until')} {formatTimestampToDate(subscription.end_time)}
                  </div>
                </div>
                <div className='text-muted-foreground shrink-0 text-xs font-medium'>
                  {t('{{count}} days remaining', {
                    count: getRemainingDays(activeSubscription),
                  })}
                </div>
              </div>

              <div className='mt-4 space-y-2'>
                <div className='flex flex-wrap items-center justify-between gap-2 text-xs'>
                  <span className='text-muted-foreground'>
                    {t('Total Quota')}:{' '}
                    {hasQuotaLimit
                      ? `${formatQuota(usedAmount)} / ${formatQuota(totalAmount)}`
                      : t('Unlimited')}
                  </span>
                  {hasQuotaLimit && (
                    <span className='text-success font-semibold'>
                      {t('Remaining')} {formatQuota(remainingAmount)}
                    </span>
                  )}
                </div>
                {hasQuotaLimit && (
                  <>
                    <div className='bg-muted h-2 overflow-hidden rounded-full'>
                      <div
                        className='bg-success h-full rounded-full transition-all'
                        style={{ width: `${remainingPercent}%` }}
                      />
                    </div>
                    <div className='text-muted-foreground flex justify-between text-xs'>
                      <span>
                        {t('Used')} {formatNumber(usedPercent)}%
                      </span>
                      <span>{formatNumber(remainingPercent)}%</span>
                    </div>
                  </>
                )}
              </div>

            </div>
          ) : (
            <div className='rounded-xl border bg-background/60 p-3'>
              <div className='text-sm font-semibold'>{t('No Active')}</div>
              <p className='text-muted-foreground mt-1 text-xs leading-relaxed'>
                {t('Subscribe to a plan for model access')}
              </p>
            </div>
          )}
        </>
      )}

      <div className='mt-auto flex items-center justify-between gap-3 rounded-xl border bg-muted/50 px-3 py-2.5 text-xs'>
        <div className='flex min-w-0 items-center gap-2'>
          <WalletCards className='text-muted-foreground size-3.5 shrink-0' />
          <div className='min-w-0'>
            <div className='text-muted-foreground truncate'>
              {t('Wallet balance')}
            </div>
            <div className='truncate font-semibold'>
              {formatQuota(walletBalance)}
            </div>
          </div>
        </div>
        <Button
          size='sm'
          className='h-8 shrink-0 justify-between gap-2'
          render={<Link to='/wallet' />}
        >
          <span>{t('Recharge')}</span>
          <ArrowRight data-icon='inline-end' />
        </Button>
      </div>
    </div>
  )
}
