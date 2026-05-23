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
import { useEffect, useMemo } from 'react'
import { Loader2 } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { CopyButton } from '@/components/copy-button'
import { StatusBadge } from '@/components/status-badge'
import { encodeBasicAuthHeader } from '../../lib'
import { type CredentialSecretEntry } from '../../types'
import { useApiKeys } from '../api-keys-provider'

function SecretField({
  label,
  value,
  copyValue,
}: {
  label: string
  value: string
  copyValue?: string
}) {
  return (
    <div className='space-y-1.5'>
      <div className='text-muted-foreground text-xs font-medium'>{label}</div>
      <div className='flex items-start gap-2'>
        <textarea
          readOnly
          value={value}
          rows={value.length > 72 ? 3 : 1}
          className='bg-muted/50 min-h-10 flex-1 resize-none rounded-md border px-3 py-2 font-mono text-xs outline-none'
        />
        <CopyButton
          value={copyValue ?? value}
          tooltip={label}
          successTooltip='Copied!'
          className='mt-1'
        />
      </div>
    </div>
  )
}

export function CredentialSecretDialog() {
  const { t } = useTranslation()
  const {
    credentialDialog,
    closeCredentialDialog,
    resolveCredentialPassword,
    resolvedPasswords,
    loadingPasswords,
  } = useApiKeys()
  const recoverToken =
    credentialDialog?.source === 'recover' ? credentialDialog.token : null
  const recoveredPassword = recoverToken
    ? resolvedPasswords[recoverToken.id]
    : undefined

  useEffect(() => {
    if (!recoverToken || recoveredPassword) {
      return
    }

    void resolveCredentialPassword(recoverToken.id)
  }, [recoverToken, recoveredPassword, resolveCredentialPassword])

  const entries = useMemo(() => {
    if (!credentialDialog) return []
    if (credentialDialog.source === 'create') return credentialDialog.entries
    if (!recoverToken || !recoveredPassword) return []

    const recoveredEntry: CredentialSecretEntry = {
      tokenId: recoverToken.id,
      name: recoverToken.name,
      username: recoverToken.username || '',
      password: recoveredPassword,
      credentialType: recoverToken.credential_type || '',
    }

    return [recoveredEntry]
  }, [credentialDialog, recoverToken, recoveredPassword])

  const isRecovering =
    !!recoverToken && !!loadingPasswords[recoverToken.id] && !recoveredPassword

  return (
    <Dialog
      open={credentialDialog !== null}
      onOpenChange={(open) => !open && closeCredentialDialog()}
    >
      <DialogContent className='max-sm:w-[calc(100vw-1.5rem)] sm:max-w-2xl'>
        <DialogHeader>
          <DialogTitle>{t('Basic Authentication Credential')}</DialogTitle>
          <DialogDescription>
            {credentialDialog?.source === 'create'
              ? t(
                  'Save this credential now. Its password is hidden from the list and will only be shown again after explicit recovery.'
                )
              : t(
                  'This password is hidden from the list. Keep it secure after copying.'
                )}
          </DialogDescription>
        </DialogHeader>

        {isRecovering ? (
          <div className='flex min-h-40 items-center justify-center gap-2'>
            <Loader2 className='size-4 animate-spin' />
            <span className='text-muted-foreground text-sm'>
              {t('Loading...')}
            </span>
          </div>
        ) : (
          <div className='max-h-[60vh] space-y-4 overflow-y-auto pr-1'>
            {entries.map((entry) => {
              const basicAuthHeader = encodeBasicAuthHeader(
                entry.username,
                entry.password
              )

              return (
                <section
                  key={`${entry.tokenId}-${entry.username}`}
                  className='bg-card space-y-4 rounded-xl border p-4'
                >
                  <div className='flex flex-wrap items-center justify-between gap-2'>
                    <div className='min-w-0'>
                      <div className='truncate text-sm font-semibold'>
                        {entry.name}
                      </div>
                      <div className='text-muted-foreground text-xs'>
                        {t('Token ID')}: {entry.tokenId}
                      </div>
                    </div>
                    <StatusBadge
                      label={t('Basic Authentication')}
                      variant='neutral'
                      copyable={false}
                    />
                  </div>

                  <SecretField label={t('Username')} value={entry.username} />
                  <SecretField label={t('Password')} value={entry.password} />
                  <SecretField
                    label={t('Basic Authorization Header')}
                    value={basicAuthHeader}
                  />
                </section>
              )
            })}
          </div>
        )}

        <DialogFooter>
          <Button variant='outline' onClick={closeCredentialDialog}>
            {t('Close')}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
