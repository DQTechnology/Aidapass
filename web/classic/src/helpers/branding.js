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

export function getCachedSystemName(storage = globalThis?.localStorage) {
  const systemName = storage?.getItem?.('system_name');

  if (typeof systemName !== 'string') {
    return '';
  }

  return systemName.trim();
}

export function getBootstrapDocumentTitle({
  storage = globalThis?.localStorage,
  hostname = globalThis?.location?.hostname || '',
  fallback = 'AIPass',
} = {}) {
  const cachedSystemName = getCachedSystemName(storage);
  if (cachedSystemName) {
    return cachedSystemName;
  }

  return fallback || hostname.trim();
}

export function applyDocumentBranding({
  documentRef = globalThis?.document,
  title,
  logo,
} = {}) {
  if (!documentRef) {
    return;
  }

  if (title) {
    documentRef.title = title;
  }

  if (logo) {
    const linkElement = documentRef.querySelector("link[rel~='icon']");
    if (linkElement) {
      linkElement.href = logo;
    }
  }
}
