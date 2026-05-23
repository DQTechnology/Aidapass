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
  /^(.+?)涓嶈兘瓒呰繃(\d+)涓瓧绗.?$/,
] as const

const FIELD_LABELS: Record<string, string> = {
  'Buyer Name': 'Buyer Name',
  'Tax ID': 'Tax ID',
  'Registered Address': 'Registered Address',
  'Registered Phone': 'Registered Phone',
  'Bank Name': 'Bank Name',
  'Bank Account': 'Bank Account',
  Email: 'Email',
  Remark: 'Remark',
  发票抬头: 'Buyer Name',
  纳税人识别号: 'Tax ID',
  注册地址: 'Registered Address',
  注册电话: 'Registered Phone',
  开户行: 'Bank Name',
  银行账号: 'Bank Account',
  接收邮箱: 'Email',
  备注: 'Remark',
  '鍙戠エ鎶ご': 'Buyer Name',
  '绾崇◣浜鸿瘑鍒彿': 'Tax ID',
  '娉ㄥ唽鍦板潃': 'Registered Address',
  '娉ㄥ唽鐢佃瘽': 'Registered Phone',
  '寮€鎴疯': 'Bank Name',
  '閾惰璐﹀彿': 'Bank Account',
  '鎺ユ敹閭': 'Email',
  '澶囨敞': 'Remark',
}

function normalizeInvoiceFieldLabel(field: string): string {
  const normalized = field.trim()
  return FIELD_LABELS[normalized] ?? normalized
}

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
      field: t(normalizeInvoiceFieldLabel(field)),
      max,
    })
  }

  return t(rawMessage)
}
