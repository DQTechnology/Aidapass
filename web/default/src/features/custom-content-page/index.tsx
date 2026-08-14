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
import '@/styles/home.css'
import { Construction } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { Markdown } from '@/components/ui/markdown'
import { Skeleton } from '@/components/ui/skeleton'
import { PublicLayout } from '@/components/layout'
import { getCustomContent } from './api'

type CustomContentPageProps = {
  endpoint: string
  queryKey: string
  cacheKey?: string
  titleKey: string
  emptyTitleKey: string
  emptyDescriptionKey: string
  errorTitleKey: string
  errorDescriptionKey: string
}

function isHttpsUrl(value: string) {
  try {
    const url = new URL(value)
    return url.protocol === 'https:'
  } catch {
    return false
  }
}

function readCachedContent(cacheKey: string) {
  if (typeof window === 'undefined') {
    return ''
  }

  try {
    return window.localStorage.getItem(cacheKey) ?? ''
  } catch {
    return ''
  }
}

function writeCachedContent(cacheKey: string, content: string) {
  if (typeof window === 'undefined') {
    return
  }

  try {
    if (content) {
      window.localStorage.setItem(cacheKey, content)
    } else {
      window.localStorage.removeItem(cacheKey)
    }
  } catch {
    // Cache persistence is best effort.
  }
}

function EmptyContentState(props: {
  titleKey: string
  descriptionKey: string
}) {
  const { t } = useTranslation()

  return (
    <div className='flex min-h-[60vh] items-center justify-center p-8'>
      <div className='max-w-2xl space-y-6 text-center'>
        <div className='flex justify-center'>
          <Construction className='text-muted-foreground h-24 w-24' />
        </div>
        <div className='space-y-2'>
          <h2 className='text-2xl font-bold'>{t(props.titleKey)}</h2>
          <p className='text-muted-foreground'>{t(props.descriptionKey)}</p>
        </div>
      </div>
    </div>
  )
}

export function CustomContentPage({
  endpoint,
  queryKey,
  cacheKey,
  titleKey,
  emptyTitleKey,
  emptyDescriptionKey,
  errorTitleKey,
  errorDescriptionKey,
}: CustomContentPageProps) {
  const { t } = useTranslation()
  const effectiveCacheKey = cacheKey ?? queryKey
  const [cachedContent, setCachedContent] = useState(() =>
    readCachedContent(effectiveCacheKey)
  )
  const { data, isError, isLoading } = useQuery({
    queryKey: ['custom-content-page', queryKey],
    queryFn: () => getCustomContent(endpoint),
  })

  useEffect(() => {
    setCachedContent(readCachedContent(effectiveCacheKey))
  }, [effectiveCacheKey])

  useEffect(() => {
    if (data === undefined) {
      return
    }

    const nextContent = data.data ?? ''
    setCachedContent(nextContent)
    writeCachedContent(effectiveCacheKey, nextContent)
  }, [data, effectiveCacheKey])

  const hasFreshData = data !== undefined
  const hasCachedContent = cachedContent.trim().length > 0
  const rawContent = (hasFreshData ? (data.data ?? '') : cachedContent).trim()
  const hasContent = rawContent.length > 0
  const isUrl = hasContent && isHttpsUrl(rawContent)

  if (isLoading && !hasCachedContent) {
    return (
      <PublicLayout>
        <div className='mx-auto flex max-w-4xl flex-col gap-4 py-12'>
          <Skeleton className='h-8 w-[45%]' />
          <Skeleton className='h-4 w-full' />
          <Skeleton className='h-4 w-[90%]' />
          <Skeleton className='h-4 w-[80%]' />
        </div>
      </PublicLayout>
    )
  }

  if (isError && !hasCachedContent) {
    return (
      <PublicLayout>
        <EmptyContentState
          titleKey={errorTitleKey}
          descriptionKey={errorDescriptionKey}
        />
      </PublicLayout>
    )
  }

  if (!hasContent) {
    return (
      <PublicLayout>
        <EmptyContentState
          titleKey={emptyTitleKey}
          descriptionKey={emptyDescriptionKey}
        />
      </PublicLayout>
    )
  }

  if (isUrl) {
    return (
      <PublicLayout showMainContainer={false}>
        <iframe
          src={rawContent}
          className='h-[calc(100vh-3.5rem)] w-full border-0'
          title={t(titleKey)}
        />
      </PublicLayout>
    )
  }

  return (
    <PublicLayout>
      <div className='home-custom-style mx-auto max-w-6xl px-4 py-8'>
        <Markdown className='prose-neutral dark:prose-invert max-w-none'>
          {rawContent}
        </Markdown>
        <p className='home-custom-footer-tips'>
          服务内测中，仅供向指定用户开放测试
        </p>
      </div>
    </PublicLayout>
  )
}
