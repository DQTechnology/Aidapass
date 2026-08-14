# Agent Square Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add a configurable public `智能体广场` page that is controlled from the existing top-nav and other-settings admin flows.

**Architecture:** Reuse the existing option-backed custom-content pattern. The backend stores `AgentSquareContent` in `OptionMap` and exposes it through a public API; the frontend adds a public route, top-nav module key, and settings editor.

**Tech Stack:** Go, Gin, GORM option storage, React 18, Vite, Semi UI, i18next, Bun.

---

## File Structure

- Modify `model/option.go`: initialize `AgentSquareContent`.
- Modify `controller/misc.go`: add `GetAgentSquareContent`.
- Modify `controller/misc_test.go`: add controller test for the new public content endpoint.
- Modify `router/api-router.go`: register `GET /api/agent_square_content`.
- Create `web/src/helpers/headerNavModules.js`: centralize default top-nav modules and parsing/backward compatibility.
- Create `web/src/helpers/headerNavModules.test.js`: verify defaults and legacy `pricing` normalization.
- Modify `web/src/helpers/index.js`: export the new helper.
- Modify `web/src/hooks/common/useNavigation.js`: add `智能体广场` to visible top navigation.
- Modify `web/src/hooks/common/useHeaderBar.js`: parse header nav settings through the helper.
- Modify `web/src/App.jsx`: register `/agents` route and reuse pricing auth helper.
- Modify `web/src/pages/Setting/Operation/SettingsHeaderNavModules.jsx`: add the `智能体广场` switch and preserve it when loading old JSON.
- Modify `web/src/components/settings/OtherSetting.jsx`: add the `智能体广场内容` editor and save button.
- Create `web/src/pages/AgentSquare/index.jsx`: fetch and render configured content or an empty state.
- Update frontend locale files under `web/src/i18n/locales/` using the existing i18n tooling or a minimal manual sync.

## Task 1: Backend Option And Endpoint

**Files:**
- Modify: `model/option.go`
- Modify: `controller/misc.go`
- Modify: `controller/misc_test.go`
- Modify: `router/api-router.go`

- [ ] **Step 1: Write the failing controller test**

Add this test to `controller/misc_test.go`:

```go
func TestGetAgentSquareContent(t *testing.T) {
	gin.SetMode(gin.TestMode)

	originalOptionMap := common.OptionMap
	t.Cleanup(func() {
		common.OptionMapRWMutex.Lock()
		common.OptionMap = originalOptionMap
		common.OptionMapRWMutex.Unlock()
	})

	common.OptionMapRWMutex.Lock()
	common.OptionMap = map[string]string{
		"AgentSquareContent": "<iframe src=\"http://10.86.168.123:3000\"></iframe>",
	}
	common.OptionMapRWMutex.Unlock()

	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodGet, "/api/agent_square_content", nil)

	GetAgentSquareContent(ctx)

	var response tokenAPIResponse
	if err := common.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to decode agent square response: %v", err)
	}
	if !response.Success {
		t.Fatalf("expected success response, got message: %s", response.Message)
	}

	var content string
	if err := common.Unmarshal(response.Data, &content); err != nil {
		t.Fatalf("failed to decode agent square content: %v", err)
	}
	if content != "<iframe src=\"http://10.86.168.123:3000\"></iframe>" {
		t.Fatalf("unexpected agent square content: %q", content)
	}
}
```

- [ ] **Step 2: Run the test and verify it fails**

Run:

```powershell
go test ./controller -run TestGetAgentSquareContent -count=1
```

Expected: FAIL because `GetAgentSquareContent` is not defined.

- [ ] **Step 3: Add the option default**

In `model/option.go`, place the new key next to `About` and `HomePageContent`:

```go
common.OptionMap["About"] = ""
common.OptionMap["HomePageContent"] = ""
common.OptionMap["AgentSquareContent"] = ""
common.OptionMap["Footer"] = common.Footer
```

- [ ] **Step 4: Add the controller handler**

In `controller/misc.go`, add this function immediately after `GetHomePageContent`:

```go
func GetAgentSquareContent(c *gin.Context) {
	common.OptionMapRWMutex.RLock()
	defer common.OptionMapRWMutex.RUnlock()
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data":    common.OptionMap["AgentSquareContent"],
	})
	return
}
```

- [ ] **Step 5: Register the API route**

In `router/api-router.go`, register the route near the homepage content route:

```go
apiRouter.GET("/home_page_content", controller.GetHomePageContent)
apiRouter.GET("/agent_square_content", controller.GetAgentSquareContent)
apiRouter.GET("/pricing", middleware.TryUserAuth(), controller.GetPricing)
```

- [ ] **Step 6: Run backend tests**

Run:

```powershell
go test ./controller -run "TestGetAgentSquareContent|TestGetStatusIncludesTokenCredentialModeFlag" -count=1
```

Expected: PASS.

- [ ] **Step 7: Commit backend endpoint**

Run:

```powershell
git add model/option.go controller/misc.go controller/misc_test.go router/api-router.go
git commit -m "Expose configurable agent square content" -m "The agent square page follows the existing option-backed homepage content path, so the backend only needs a persisted option default and a public read endpoint." -m "Constraint: Must preserve the current option response envelope
Rejected: Structured agent catalog API | current requirement is custom page content only
Confidence: high
Scope-risk: narrow
Directive: Keep AgentSquareContent as presentation content until product requirements define agent records
Tested: go test ./controller -run \"TestGetAgentSquareContent|TestGetStatusIncludesTokenCredentialModeFlag\" -count=1"
```

## Task 2: Top Navigation Defaults And Tests

**Files:**
- Create: `web/src/helpers/headerNavModules.js`
- Create: `web/src/helpers/headerNavModules.test.js`
- Modify: `web/src/helpers/index.js`
- Modify: `web/src/hooks/common/useNavigation.js`
- Modify: `web/src/hooks/common/useHeaderBar.js`
- Modify: `web/src/App.jsx`

- [ ] **Step 1: Write the failing helper tests**

Create `web/src/helpers/headerNavModules.test.js`:

```js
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

import assert from 'node:assert/strict';
import test from 'node:test';
import {
  getPricingRequireAuth,
  normalizeHeaderNavModules,
} from './headerNavModules.js';

test('defaults include the agent square navigation module', () => {
  const modules = normalizeHeaderNavModules();

  assert.equal(modules.agents, true);
  assert.deepEqual(modules.pricing, {
    enabled: true,
    requireAuth: false,
  });
});

test('legacy header nav JSON keeps the new agent square enabled', () => {
  const modules = normalizeHeaderNavModules(
    JSON.stringify({
      home: true,
      console: true,
      pricing: true,
      docs: false,
      about: true,
    }),
  );

  assert.equal(modules.agents, true);
  assert.equal(modules.docs, false);
  assert.deepEqual(modules.pricing, {
    enabled: true,
    requireAuth: false,
  });
});

test('pricing auth helper reads object pricing config', () => {
  const requireAuth = getPricingRequireAuth(
    JSON.stringify({
      pricing: {
        enabled: true,
        requireAuth: true,
      },
    }),
  );

  assert.equal(requireAuth, true);
});
```

- [ ] **Step 2: Run the helper tests and verify failure**

Run:

```powershell
Set-Location web
node --test src/helpers/headerNavModules.test.js
```

Expected: FAIL because `headerNavModules.js` does not exist.

- [ ] **Step 3: Add the navigation helper**

Create `web/src/helpers/headerNavModules.js`:

```js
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
  } else if (parsedModules.pricing && typeof parsedModules.pricing === 'object') {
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
```

- [ ] **Step 4: Export the helper**

In `web/src/helpers/index.js`, add:

```js
export * from './headerNavModules';
```

- [ ] **Step 5: Update `useNavigation`**

In `web/src/hooks/common/useNavigation.js`, import `defaultHeaderNavModules`:

```js
import { defaultHeaderNavModules } from '../../helpers';
```

Then replace the local default modules with:

```js
const modules = headerNavModules || defaultHeaderNavModules;
```

Add the `智能体广场` link between `控制台` and `模型广场`:

```js
{
  text: t('智能体广场'),
  itemKey: 'agents',
  to: '/agents',
},
```

- [ ] **Step 6: Update `useHeaderBar` parsing**

In `web/src/hooks/common/useHeaderBar.js`, extend the helpers import:

```js
import {
  getLogo,
  getSystemName,
  API,
  showSuccess,
  normalizeHeaderNavModules,
  getPricingRequireAuth,
} from '../../helpers';
```

Replace the current `headerNavModules` useMemo with:

```js
const headerNavModules = useMemo(() => {
  try {
    return normalizeHeaderNavModules(headerNavModulesConfig);
  } catch (error) {
    console.error('解析顶栏模块配置失败:', error);
    return null;
  }
}, [headerNavModulesConfig]);
```

Replace the current `pricingRequireAuth` useMemo with:

```js
const pricingRequireAuth = useMemo(
  () => getPricingRequireAuth(headerNavModules),
  [headerNavModules],
);
```

- [ ] **Step 7: Update `App.jsx` pricing auth parsing**

In `web/src/App.jsx`, extend the helper import:

```js
import {
  AuthRedirect,
  PrivateRoute,
  AdminRoute,
  getPricingRequireAuth,
} from './helpers';
```

Replace the existing pricing auth useMemo body with:

```js
const pricingRequireAuth = useMemo(
  () => getPricingRequireAuth(statusState?.status?.HeaderNavModules),
  [statusState?.status?.HeaderNavModules],
);
```

- [ ] **Step 8: Run helper tests**

Run:

```powershell
Set-Location web
node --test src/helpers/headerNavModules.test.js
```

Expected: PASS.

- [ ] **Step 9: Commit navigation helper**

Run:

```powershell
git add web/src/helpers/headerNavModules.js web/src/helpers/headerNavModules.test.js web/src/helpers/index.js web/src/hooks/common/useNavigation.js web/src/hooks/common/useHeaderBar.js web/src/App.jsx
git commit -m "Keep agent square visible in header navigation" -m "The header navigation now has a single compatibility helper so older HeaderNavModules JSON gains the new agent square entry without losing existing pricing auth behavior." -m "Constraint: Upgrades from boolean pricing config must keep working
Rejected: Duplicating agent defaults in every component | easy to drift as more modules are added
Confidence: high
Scope-risk: moderate
Tested: node --test src/helpers/headerNavModules.test.js"
```

## Task 3: Admin Settings And Public Page

**Files:**
- Modify: `web/src/pages/Setting/Operation/SettingsHeaderNavModules.jsx`
- Modify: `web/src/components/settings/OtherSetting.jsx`
- Create: `web/src/pages/AgentSquare/index.jsx`
- Modify: `web/src/App.jsx`
- Update: `web/src/i18n/locales/*.json`

- [ ] **Step 1: Update top-nav module settings**

In `web/src/pages/Setting/Operation/SettingsHeaderNavModules.jsx`, import the helper:

```js
import {
  defaultHeaderNavModules,
  normalizeHeaderNavModules,
} from '../../../helpers';
```

Initialize state with:

```js
const [headerNavModules, setHeaderNavModules] = useState(defaultHeaderNavModules);
```

Replace each local `defaultModules` object in `resetHeaderNavModules` and the JSON parse fallback with `defaultHeaderNavModules`.

When loading options, normalize parsed JSON:

```js
setHeaderNavModules(normalizeHeaderNavModules(props.options.HeaderNavModules));
```

Add this object to `moduleConfigs` between `console` and `pricing`:

```js
{
  key: 'agents',
  title: t('智能体广场'),
  description: t('展示管理员配置的智能体广场内容'),
},
```

- [ ] **Step 2: Add `AgentSquareContent` to setting state**

In `web/src/components/settings/OtherSetting.jsx`, add `AgentSquareContent` to the initial `inputs` object:

```js
AgentSquareContent: '',
```

Add `AgentSquareContent` to `loadingInput`:

```js
AgentSquareContent: false,
```

- [ ] **Step 3: Replace `submitOption` loading key logic**

In `web/src/components/settings/OtherSetting.jsx`, replace `submitOption` with:

```js
const submitOption = async (key, successMessage, errorMessage) => {
  try {
    setLoadingInput((loadingInput) => ({
      ...loadingInput,
      [key]: true,
    }));
    await updateOption(key, inputs[key]);
    showSuccess(successMessage);
  } catch (error) {
    console.error(errorMessage, error);
    showError(errorMessage);
  } finally {
    setLoadingInput((loadingInput) => ({
      ...loadingInput,
      [key]: false,
    }));
  }
};
```

Update the existing homepage button handler to:

```js
onClick={() =>
  submitOption(
    'HomePageContent',
    t('首页内容已更新'),
    t('首页内容更新失败'),
  )
}
```

- [ ] **Step 4: Add the agent square editor**

In `web/src/components/settings/OtherSetting.jsx`, add this block immediately after the homepage content button:

```jsx
<Form.TextArea
  label={t('智能体广场内容')}
  placeholder={t(
    '在此输入智能体广场内容，支持 Markdown & HTML 代码。也可以填写 iframe HTML 用于嵌入外部页面',
  )}
  field={'AgentSquareContent'}
  onChange={handleInputChange}
  style={{ fontFamily: 'JetBrains Mono, Consolas' }}
  autosize={{ minRows: 6, maxRows: 12 }}
/>
<Button
  onClick={() =>
    submitOption(
      'AgentSquareContent',
      t('智能体广场内容已更新'),
      t('智能体广场内容更新失败'),
    )
  }
  loading={loadingInput['AgentSquareContent']}
>
  {t('设置智能体广场内容')}
</Button>
```

- [ ] **Step 5: Create the public page**

Create `web/src/pages/AgentSquare/index.jsx`:

```jsx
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

import React, { useEffect, useState } from 'react';
import { Empty } from '@douyinfe/semi-ui';
import {
  IllustrationConstruction,
  IllustrationConstructionDark,
} from '@douyinfe/semi-illustrations';
import { marked } from 'marked';
import { useTranslation } from 'react-i18next';
import { API, showError } from '../../helpers';

const CACHE_KEY = 'agent_square_content';

const AgentSquare = () => {
  const { t } = useTranslation();
  const [content, setContent] = useState('');
  const [loaded, setLoaded] = useState(false);

  const displayAgentSquareContent = async () => {
    setContent(localStorage.getItem(CACHE_KEY) || '');

    const res = await API.get('/api/agent_square_content');
    const { success, message, data } = res.data;
    if (success) {
      const rawContent = data || '';
      const renderedContent = rawContent.startsWith('https://')
        ? rawContent
        : marked.parse(rawContent);

      setContent(renderedContent);
      localStorage.setItem(CACHE_KEY, renderedContent);
    } else {
      showError(message);
      setContent(t('加载智能体广场内容失败...'));
    }

    setLoaded(true);
  };

  useEffect(() => {
    displayAgentSquareContent().then();
  }, []);

  if (loaded && content === '') {
    return (
      <div className='mt-[60px] flex justify-center items-center h-screen p-8'>
        <Empty
          image={<IllustrationConstruction style={{ width: 150, height: 150 }} />}
          darkModeImage={
            <IllustrationConstructionDark style={{ width: 150, height: 150 }} />
          }
          description={t('管理员暂未设置任何智能体广场内容')}
          style={{ padding: '24px' }}
        />
      </div>
    );
  }

  return (
    <div className='overflow-x-hidden w-full'>
      {content.startsWith('https://') ? (
        <iframe src={content} className='w-full h-screen border-none' />
      ) : (
        <div
          className='mt-[60px]'
          dangerouslySetInnerHTML={{ __html: content }}
        />
      )}
    </div>
  );
};

export default AgentSquare;
```

- [ ] **Step 6: Register the public route**

In `web/src/App.jsx`, add the lazy import:

```js
const AgentSquare = lazy(() => import('./pages/AgentSquare'));
```

Add the route after the home route:

```jsx
<Route
  path='/agents'
  element={
    <Suspense fallback={<Loading></Loading>} key={location.pathname}>
      <AgentSquare />
    </Suspense>
  }
/>
```

- [ ] **Step 7: Sync i18n keys**

Run:

```powershell
Set-Location web
bun run i18n:extract
bun run i18n:sync
```

Expected: locale JSON files include the new Chinese source keys used in this task.

- [ ] **Step 8: Run frontend verification**

Run:

```powershell
Set-Location web
node --test src/helpers/headerNavModules.test.js
bun run build
```

Expected: helper tests PASS and Vite build succeeds.

- [ ] **Step 9: Commit frontend settings and page**

Run:

```powershell
git add web/src/pages/Setting/Operation/SettingsHeaderNavModules.jsx web/src/components/settings/OtherSetting.jsx web/src/pages/AgentSquare/index.jsx web/src/App.jsx web/src/i18n/locales
git commit -m "Add configurable agent square page" -m "Admins can now expose a top-nav agent square page and manage its body from the existing personalization settings, matching the homepage content flow." -m "Constraint: Blank agent square content must render an empty state
Rejected: Built-in agent cards | no structured agent source exists in this requirement
Confidence: high
Scope-risk: moderate
Tested: node --test src/helpers/headerNavModules.test.js; bun run build"
```

## Task 4: End-To-End Verification

**Files:**
- No planned file changes unless verification exposes a defect.

- [ ] **Step 1: Run backend package tests**

Run:

```powershell
go test ./controller ./model ./router
```

Expected: PASS.

- [ ] **Step 2: Run frontend build**

Run:

```powershell
Set-Location web
bun run build
```

Expected: Vite build succeeds.

- [ ] **Step 3: Inspect final diff**

Run:

```powershell
git diff --stat HEAD~3..HEAD
git diff --check HEAD~3..HEAD
```

Expected: diff contains only the planned backend, frontend, i18n, spec, and plan changes; whitespace check passes.

- [ ] **Step 4: Manual browser checks**

Start the app using the project’s normal local run command, then verify:

- `/console/setting?tab=operation` includes a `智能体广场` top-nav switch.
- `/console/setting?tab=other` includes a `智能体广场内容` editor and save button.
- `/agents` shows `管理员暂未设置任何智能体广场内容` when `AgentSquareContent` is blank.
- Saving `<h1>智能体广场</h1>` renders the heading on `/agents`.
- Saving `<iframe src="http://10.86.168.123:3000" style="width:100%;height:100vh;border:none;"></iframe>` renders an iframe on `/agents`.
- Turning off `智能体广场` in top-nav settings hides the top navigation link without breaking direct `/agents` access.

- [ ] **Step 5: Final commit only if verification required fixes**

If Task 4 changes files, commit with:

```powershell
git add <changed files>
git commit -m "Stabilize agent square verification" -m "Verification exposed small integration issues after the main feature commits, so this records the final behavior-preserving adjustments." -m "Constraint: Only verification fixes belong in this commit
Confidence: high
Scope-risk: narrow
Tested: go test ./controller ./model ./router; bun run build"
```

## Self-Review

- Spec coverage: backend option/API, top-nav control, other-settings editor, iframe-capable content rendering, blank empty state, i18n, and verification are each covered by tasks.
- Placeholder scan: no placeholder markers or deferred implementation language remain.
- Type consistency: `AgentSquareContent`, `/api/agent_square_content`, `/agents`, and `agents` are used consistently across tasks.
