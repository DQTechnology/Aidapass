/*
Copyright (C) 2025 QuantumNous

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

import { marked } from 'marked';

const getCustomPageFailureRender = (failureContent) => ({
  type: 'html',
  content: failureContent,
});

export const getCustomPageContentRender = (rawContent) => {
  const content = (rawContent || '').trim();

  if (content === '') {
    return {
      type: 'empty',
      content: '',
    };
  }

  if (content.startsWith('https://')) {
    return {
      type: 'iframe',
      content,
    };
  }

  if (content.startsWith('<iframe')) {
    return {
      type: 'html',
      content,
    };
  }

  return {
    type: 'html',
    content: marked.parse(content),
  };
};

export const fetchCustomPageContentRender = async ({
  api,
  endpoint,
  cacheKey,
  storage = globalThis.localStorage,
  failureContent,
  onFailure,
}) => {
  try {
    const res = await api.get(endpoint);
    const { success, message, data } = res.data;

    if (success) {
      const rawContent = data || '';
      storage?.setItem(cacheKey, rawContent);
      return getCustomPageContentRender(rawContent);
    }

    onFailure?.(message);
  } catch {
    // The shared API interceptor already reports rejected requests.
  }

  return getCustomPageFailureRender(failureContent);
};
