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
type InvoiceTranslator = (
  key: string,
  options?: Record<string, string | number>
) => string

const FIELD_LENGTH_PATTERNS = [
  /^(.+?)\s+cannot exceed\s+(\d+)\s+characters$/i,
  /^(.+?)不能超过\s*(\d+)\s*个字符[。.!?？]?$/,
  /^(.+?)涓嶈兘瓒呰繃\s*(\d+)\s*涓瓧绗[。.!?？]?$/,
] as const

export function translateInvoiceApiError(
  message: string | null | undefined,
  fallbackKey: string,
  t: InvoiceTranslator
): string {
  const rawMessage = message?.trim()
  if (!rawMessage) {
    return t(fallbackKey)
  }

  for (const pattern of FIELD_LENGTH_PATTERNS) {
    const match = rawMessage.match(pattern)
    if (!match) continue

    const [, field, max] = match
    return t('{{field}} cannot exceed {{max}} characters', {
      field: t(field.trim()),
      max,
    })
  }

  return t(rawMessage)
}
