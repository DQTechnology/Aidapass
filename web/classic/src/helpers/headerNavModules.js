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

export const defaultHeaderNavModules = {
  home: true,
  console: true,
  agents: true,
  configGuide: true,
  pricing: {
    enabled: true,
    requireAuth: false,
  },
  docs: true,
  about: true,
};

const cloneDefaultModules = () => ({
  ...defaultHeaderNavModules,
  pricing: {
    ...defaultHeaderNavModules.pricing,
  },
});

const parseHeaderNavModules = (modules) => {
  if (!modules) {
    return null;
  }

  if (typeof modules === 'string') {
    return JSON.parse(modules);
  }

  return modules;
};

export const normalizeHeaderNavModules = (modules) => {
  const defaults = cloneDefaultModules();
  const parsedModules = parseHeaderNavModules(modules);

  if (!parsedModules || typeof parsedModules !== 'object') {
    return defaults;
  }

  const normalized = {
    ...defaults,
    ...parsedModules,
  };

  if (typeof parsedModules.pricing === 'boolean') {
    normalized.pricing = {
      enabled: parsedModules.pricing,
      requireAuth: false,
    };
  } else if (
    parsedModules.pricing &&
    typeof parsedModules.pricing === 'object'
  ) {
    normalized.pricing = {
      ...defaults.pricing,
      ...parsedModules.pricing,
    };
  } else {
    normalized.pricing = defaults.pricing;
  }

  return normalized;
};

export const getPricingRequireAuth = (modules) => {
  try {
    return normalizeHeaderNavModules(modules).pricing?.requireAuth === true;
  } catch (error) {
    console.error('解析顶栏模块配置失败:', error);
    return false;
  }
};
