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
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { SectionPageLayout } from '@/components/layout'
import type { InvoiceTopUpRow } from './types'
import { InvoicesTable } from './components/invoices-table'
import { InvoiceDetailDialog } from './components/dialogs/invoice-detail-dialog'
import { InvoiceRequestDialog } from './components/dialogs/invoice-request-dialog'

export function Invoices() {
  const { t } = useTranslation()
  const [requestRow, setRequestRow] = useState<InvoiceTopUpRow | null>(null)
  const [detailInvoiceId, setDetailInvoiceId] = useState<number | null>(null)
  const [refreshKey, setRefreshKey] = useState(0)

  return (
    <>
      <SectionPageLayout>
        <SectionPageLayout.Title>
          {t('Invoice Management')}
        </SectionPageLayout.Title>
        <SectionPageLayout.Description>
          {t('View and request invoices for completed top-up orders')}
        </SectionPageLayout.Description>
        <SectionPageLayout.Content>
          <InvoicesTable
            refreshKey={refreshKey}
            onRequestInvoice={setRequestRow}
            onViewInvoice={setDetailInvoiceId}
          />
        </SectionPageLayout.Content>
      </SectionPageLayout>

      <InvoiceRequestDialog
        row={requestRow}
        open={requestRow != null}
        onOpenChange={(open) => {
          if (!open) {
            setRequestRow(null)
          }
        }}
        onSubmitted={() => {
          setRefreshKey((current) => current + 1)
          setRequestRow(null)
        }}
      />

      <InvoiceDetailDialog
        invoiceId={detailInvoiceId}
        open={detailInvoiceId != null}
        onOpenChange={(open) => {
          if (!open) {
            setDetailInvoiceId(null)
          }
        }}
      />
    </>
  )
}
