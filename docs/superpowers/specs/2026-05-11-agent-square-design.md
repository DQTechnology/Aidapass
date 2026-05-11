# Agent Square Custom Page Design

## Context

The product already supports administrator-managed top navigation and custom public content:

- `HeaderNavModules` controls the top navigation modules from the operation settings page.
- `HomePageContent` is edited from other settings and served by `GET /api/home_page_content`.
- `About` is edited from other settings and served by `GET /api/about`.
- The public Home and About pages render configured Markdown/HTML content and allow explicit iframe HTML to be embedded.

The new feature adds an "智能体广场" public page with the same configuration style as the existing homepage content flow. When no content is configured, the page shows an empty state.

## Goals

- Add a top navigation entry for `智能体广场`.
- Let root admins enable or disable that entry from `运营设置 -> 顶栏管理`.
- Let root admins configure the page body from `其他设置`, alongside `首页内容` and `关于`.
- Support Markdown, HTML, and explicit iframe HTML in the configured content.
- Show an empty state when the configured content is blank.
- Keep the change narrow and aligned with existing option, controller, routing, and frontend patterns.

## Non-Goals

- Do not build a structured agent catalog, search, cards, tags, or backend agent data model.
- Do not replace or rename existing `模型广场` behavior.
- Do not change protected project identity or attribution text.
- Do not add new frontend or backend dependencies.

## Recommended Approach

Use a dedicated option-backed custom page, mirroring the existing homepage/about flow.

New option key:

- `AgentSquareContent`

New public API:

- `GET /api/agent_square_content`

New frontend route:

- `/agents`

New top navigation module key:

- `agents`

This approach is intentionally small. It keeps the admin workflow familiar and avoids creating a generic custom-page system before there is a second page type with distinct behavior.

## Backend Design

`model.InitOptionMap` initializes `AgentSquareContent` to an empty string so the key exists in option reads and fresh installs.

`controller.GetAgentSquareContent` reads `common.OptionMap["AgentSquareContent"]` under the existing option map lock and returns the same response envelope used by `GetHomePageContent`:

```json
{
  "success": true,
  "message": "",
  "data": "<configured content>"
}
```

`router.SetApiRouter` exposes the handler at `GET /api/agent_square_content`.

`controller.UpdateOption` does not need special validation for this key because `HomePageContent` and `About` also persist as plain option values.

## Frontend Design

### Navigation

`useNavigation` adds a link:

- text: `t('智能体广场')`
- itemKey: `agents`
- to: `/agents`

Default nav modules include `agents: true`. Existing `HeaderNavModules` values from older installs will not contain `agents`; parsing code should merge parsed values onto defaults so the new entry is visible after upgrade unless an admin explicitly disables it later.

`SettingsHeaderNavModules` adds an `智能体广场` card in `运营设置 -> 顶栏管理`, persists it inside the existing `HeaderNavModules` JSON, and includes it in the reset default.

### Content Settings

`OtherSetting` adds `AgentSquareContent` to:

- the `inputs` state shape,
- `loadingInput`,
- option hydration from `/api/option/`,
- the personalization form.

The new text area sits near `首页内容` and `关于`, with a submit button labeled `设置智能体广场内容`.

The help text states that Markdown and HTML are supported, and iframe HTML may be used for embedding external pages.

### Public Page

Add `web/src/pages/AgentSquare/index.jsx` and lazy-load it from `App.jsx`.

The page fetches `/api/agent_square_content`, uses localStorage key `agent_square_content` for the same optimistic cached display pattern as Home/About, and renders:

- empty content: Semi `Empty` state with `管理员暂未设置任何智能体广场内容`;
- direct `https://` URL: iframe, matching the existing Home/About auto-iframe behavior;
- all other content: `marked.parse` followed by existing HTML rendering behavior, which supports explicit iframe HTML.

The explicit iframe path covers examples such as:

```html
<iframe src="http://10.86.168.123:3000" style="width:100%;height:100vh;border:none;"></iframe>
```

## Internationalization

Use Chinese source keys consistently with the current frontend i18n approach. Add or extract keys for:

- `智能体广场`
- `智能体广场内容`
- `设置智能体广场内容`
- `管理员暂未设置任何智能体广场内容`
- `在此输入智能体广场内容，支持 Markdown & HTML 代码。也可以填写 iframe HTML 用于嵌入外部页面`

Existing i18n tooling can sync non-Chinese locale entries after implementation.

## Error Handling

- API fetch failure shows `加载智能体广场内容失败...`.
- Invalid `HeaderNavModules` JSON falls back to defaults with `agents: true`, preserving navigation availability.
- Blank content never renders an empty HTML container; it renders the explicit empty state.

## Testing And Verification

Implementation should be verified with:

- Go tests or package compile coverage for changed backend route/controller/model option code.
- Frontend build with Bun from `web/`.
- Manual or browser verification for:
  - `/console/setting?tab=operation` shows the `智能体广场` top-nav switch.
  - `/console/setting?tab=other` shows the `智能体广场内容` editor.
  - `/agents` shows an empty state when content is blank.
  - `/agents` renders Markdown/HTML content.
  - `/agents` renders explicit iframe HTML.
  - disabling the top-nav module hides only the navigation entry, not the route.

## Open Decisions

No open decisions remain. The user selected the dedicated option-backed page approach and confirmed blank content should show an empty state.
