# Upstream Sync Design

## Purpose

Synchronize the project with the latest `QuantumNous/new-api` upstream code while preserving local second-development features. The sync should follow upstream architecture where possible, avoid carrying obsolete paths forward, and keep locally required production behavior intact.

## Current Baseline

- Current local branch: `codex/merge-new-version`
- Upstream target: `upstream/main` at `fddf54ccc`
- Merge base: `2e610e5fb39cc8f4c873e0f8242ae73a39d68ac2`
- Local feature source tip: `7685c31f0`
- Spec-only planning commit: `5cbd63b8b`
- Local-only feature history from merge base: 34 commits (`2e610e5f..7685c31f0`)
- Upstream history from merge base: 129 commits
- Local changed files from merge base: 123
- Upstream changed files from merge base: 1954
- Overlapping changed files: 55
- High-risk overlap: 36 local frontend files under old `web/src` are deleted or relocated by upstream

The largest structural upstream change is the frontend split: the old frontend has moved to `web/classic`, and the new default frontend lives under `web/default`. The sync must not leave local frontend features stranded under obsolete `web/src`.

## Approved Direction

Use upstream `main` as the new baseline and replay local features into that baseline by functional area.

This is preferred over directly merging `upstream/main` into the current branch because the direct merge would produce noisy frontend delete/modify conflicts and would encourage preserving local features in obsolete paths.

Production frontend entry behavior should follow upstream defaults for future compatibility. Local features must be implemented in both frontends:

- `web/classic`: migrate existing local frontend work from old `web/src`.
- `web/default`: implement equivalent behavior using the new frontend structure and component patterns.

WeChat Native payment is production-critical and must be preserved. The current implementation has already passed testing and is the behavior contract for the sync. Internal integration may adapt to upstream code, but the existing payment API, response shape, callback routes, and status-query behavior must remain unchanged.

## Branch Strategy

Create a new sync branch from upstream:

- Keep `codex/merge-new-version` unchanged as the source branch for local custom functionality.
- Create `codex/sync-upstream-20260523` from `upstream/main`.
- Replay local feature work from `2e610e5fb39cc8f4c873e0f8242ae73a39d68ac2..7685c31f0dcd938e78d68f04a01ea6da3bc797be`.
- Treat `5cbd63b8b1fa803e5f877efea8abd92307a42a78` as documentation only, not as source code to replay into the sync branch unless the design document itself is intentionally carried.
- Replay work in small, functional commits.
- Do not include untracked runtime or build artifacts such as `.omx/`, `.playwright-mcp/`, `.superpowers/`, `bin/__pycache__/`, or `web/dist.zip`.

Each feature group should be independently reviewable and revertible.

## Feature Migration Order

### 1. Low-Coupling Configuration

Preserve classroom shared-IP rate-limit configuration.

Expected areas:

- `.env.example`
- `common/init.go`

The implementation should keep upstream environment parsing behavior intact while restoring the local configuration surface.

### 2. Token Credentials and Basic Auth

Preserve one-time token credential issuance, credential recovery support, and Basic auth support for relay tokens.

Expected areas:

- `common/token_credential.go`
- `controller/token.go`
- `model/token.go`
- `middleware/auth.go`
- `relay/common/override.go`
- `relay/common/relay_info.go`
- `router/api-router.go`
- recovery scripts under `bin/`
- related tests

The migration must not regress upstream auth, status, or token security fixes.

### 3. Raw Input Capture and Image Task Query

Preserve raw input capture for usage logs and async image task query/proxy behavior.

Expected areas:

- `controller/log_input.go`
- `model/log_input_payload.go`
- `service/log_input_capture.go`
- usage log frontend views
- `controller/image_task*.go`
- `dto/image_task.go`
- `model/image_task.go`
- `service/image_task_*.go`
- `router/relay-router.go`

The migration must keep upstream relay metadata extraction, disabled field filtering, and large base64 memory optimizations.

### 4. WeChat Native Payment

Preserve production WeChat Native wallet top-up, subscription purchase, QR checkout, order query fallback, polling recovery, and duplicate-fulfillment protection.

Expected areas:

- `setting/payment_wechat.go`
- `common/wechatpay.go`
- `service/wechatpay_v2*.go`
- `controller/topup_wechat.go`
- `controller/subscription_payment_wechat.go`
- `controller/payment_status*.go`
- `model/topup.go`
- `model/subscription.go`
- `model/payment_query_window.go`
- payment availability and router wiring
- related tests

The migration may integrate WeChat into upstream's payment organization only behind the current external behavior. It must respect upstream `PaymentProvider` protections, paid-feature compliance confirmation, payment availability checks, and existing provider behavior for Stripe, Epay, Creem, Waffo, and Waffo Pancake. It must not rename, replace, or change the existing WeChat payment API or query mechanism.

#### WeChat Existing Behavior Contract

The current WeChat Native implementation has already passed testing. The synced branch must preserve these contracts exactly unless the user explicitly approves a later breaking change:

| Area | Current contract to preserve |
| --- | --- |
| Provider marker | `setting.PaymentProviderModeWeChatNativeV2` value remains `wechat_native_v2`. |
| Payment method | WeChat orders continue to use `model.PaymentMethodWxpay`. |
| Wallet pay API | User wallet QR checkout continues through the existing authenticated `POST /api/user/pay` flow when WeChat Native mode is active. |
| Subscription pay API | Subscription QR checkout continues through the existing authenticated `POST /api/subscription/epay/pay` flow when WeChat Native mode is active. |
| Wallet callback | WeChat wallet callback remains `POST /api/user/wechat/notify`. |
| Subscription callback | WeChat subscription callback remains `POST /api/subscription/wechat/notify`. |
| Wallet status query API | Frontend continues to poll `GET /api/user/pay/status?trade_no=...`. |
| Subscription status query API | Frontend continues to poll `GET /api/subscription/pay/status?trade_no=...`. |
| Query mechanism | Pending WeChat orders continue to trigger signed WeChat Pay v2 `POST https://api.mch.weixin.qq.com/pay/orderquery` requests from the status endpoints. |
| Query throttling | Keep the current initial delay and cooldown behavior: 10 second initial delay and 5 second cooldown unless existing tests explicitly prove a compatible value. |
| QR response shape | Successful QR checkout responses keep `message: "success"` and `data.provider`, `data.display_mode`, `data.trade_no`, `data.payment_method`, `data.code_url`, `data.total_fee`, `data.expire_at`, and `data.poll_interval_seconds`. |
| Transport-unknown response shape | Transport-unknown unified-order responses keep a pending order and return `message: "error"` with `data.provider`, `data.trade_no`, `data.payment_method`, `data.status`, `data.expire_at`, and `data.poll_interval_seconds`; subscription responses also keep `data.total_fee`. |
| Signature checks | Notify and order-query signatures continue to use the existing WeChat Pay v2 XML signing helpers and `operation_setting.EpayKey`. |
| Merchant identity | App ID remains `setting.WeChatAppID`; merchant ID remains `operation_setting.EpayId`; unified-order endpoint remains `operation_setting.PayAddress`. |
| Completion behavior | Callback and query reconciliation continue to be idempotent and must not double-credit wallet quota or duplicate subscription fulfillment. |

### 5. Frontend Dual Adaptation

Preserve all local frontend features in both frontend trees.

Classic frontend:

- Move old `web/src` customizations into corresponding `web/classic/src` paths.
- Add locally created pages and helpers that do not yet exist in upstream classic.

Default frontend:

- Implement equivalent behavior using `web/default` structure and styling.
- Follow upstream default frontend patterns instead of porting old components mechanically.

Feature coverage:

- AgentSquare page and configurable content
- ConfigGuide page and configurable content
- custom branding initialization and footer/header behavior
- header navigation module visibility
- token credential display, copy, and recovery UI
- usage-log raw input modal
- WeChat QR top-up and subscription checkout flows
- language selection policy aligned with the approved local behavior

The final synced branch must not rely on obsolete `web/src` for active features.

## Functional Migration Matrix

The implementation plan should use this matrix as the minimum replay checklist.

| Capability | Local source commits/files | Upstream target shape | Required verification |
| --- | --- | --- | --- |
| Classroom shared-IP rate limits | `7685c31f0`; `.env.example`, `common/init.go` | Preserve upstream config loading while restoring local env support | configuration read test or targeted init test; `go test ./common` if available |
| One-time token credential issuance | `215e92fab`, `6ad85b6cc`; `common/token_credential.go`, `controller/token.go`, `model/token.go`, token frontend files | Preserve token security fixes and expose credential only at intended creation/recovery points | token controller/model tests; frontend token build coverage |
| Credential recovery script | `6ad85b6cc`; `bin/recover_token_credential.py`, `bin/test_recover_token_credential.py` | Carry script only if still compatible with current model schema | script unit test or documented manual check |
| Basic auth relay tokens | `7968fa6c3`; `middleware/auth.go`, `relay/common/override.go`, `relay/common/relay_info.go` | Preserve upstream relay metadata behavior and add Basic auth compatibility | middleware tests plus relay/common tests |
| Raw input capture | `c4d6a470c`; `controller/log_input.go`, `model/log_input_payload.go`, `service/log_input_capture.go`, usage-log frontend files | Preserve upstream usage-log filtering fixes while restoring raw input retrieval | controller/service/model tests and frontend modal check |
| Image task query/proxy | `f13e5c146`; `controller/image_task*.go`, `dto/image_task.go`, `model/image_task.go`, `service/image_task_*.go`, `router/relay-router.go` | Preserve upstream relay changes and add async image task status/content endpoints | image task controller/service/model tests |
| WeChat Native payment | `1aa46dc2a` through `0b5eda2bf`; WeChat controller/model/service/setting files | Preserve current tested external behavior; only adapt internals behind the same API/query contract | full WeChat focused tests listed in the verification matrix |
| AgentSquare and ConfigGuide | `57217b887` through `e3a4ec304`; misc option routes and old `web/src` pages/helpers | Backend option routes preserved; frontend implemented in both `web/classic` and `web/default` | misc controller tests; route/nav UI checks; both builds |
| Custom branding | `33ef77421`; old `web/src/helpers/branding.js`, layout/footer files | Preserve brand boot behavior in both frontend trees without changing protected identifiers | helper tests where portable; visual/manual smoke if needed |
| Language policy | `6834c5bfa`; old language selector and locale files | Keep approved local language behavior while avoiding broken upstream i18n loading | frontend build and language selector smoke test |

## Frontend Adaptation Matrix

The default frontend is structurally different from classic. Do not copy old JSX mechanically into `web/default`; map each behavior onto the new frontend's route, layout, and data-access conventions.

| Feature | Classic target | Default target | Notes |
| --- | --- | --- | --- |
| AgentSquare page | `web/classic/src/pages/AgentSquare/index.jsx`, classic routing/nav config | New default route/page under `web/default/src` matching upstream route conventions | Uses existing backend option/config content API. |
| ConfigGuide page | `web/classic/src/pages/ConfigGuide/index.jsx`, classic routing/nav config | New default route/page under `web/default/src` matching upstream route conventions | Keep configurable content behavior. |
| Header navigation modules | classic `helpers/headerNavModules.js`, `hooks/common/useHeaderBar.js`, `hooks/common/useNavigation.js` | default layout/top-nav config and permission/visibility layer | Must respect upstream public-module access control. |
| Token credential UI | classic token table/actions/modal/hooks | default token table/actions/components | Preserve one-time display and recovery behavior without exposing credentials in listing payloads. |
| Usage-log raw input modal | classic usage-log table and `RawInputModal` | default usage-log table/details pattern | API call should remain compatible with raw input backend endpoint. |
| WeChat QR checkout | classic top-up and subscription components plus QR modal | default wallet/subscription payment components | Poll existing status APIs; do not introduce new WeChat-specific frontend endpoints. |
| Branding boot behavior | classic `branding` helper and layout/footer usage | default layout/brand bootstrap equivalent | Do not change protected project or organization identifiers. |
| Language selector | classic language selector | default language switcher | Keep approved local language behavior while preserving upstream i18n initialization. |

## Conflict Handling Rules

- Prefer upstream directory structure, entry behavior, and framework abstractions.
- Preserve local business capabilities even when implementation details change.
- Resolve overlapping files by functional blocks, not by whole-file `ours` or `theirs` replacement.
- Do not revert upstream security or performance fixes.
- Do not remove or rename protected project and organization identifiers.
- Keep database logic compatible with SQLite, MySQL, and PostgreSQL.
- Use project JSON wrappers in Go business code for marshal/unmarshal operations.
- Keep frontend dependency management aligned with Bun where possible.

Specific upstream changes that must be retained include:

- `PaymentProvider` protection against cross-gateway callbacks
- paid-feature compliance confirmation
- relay request metadata extraction and disabled field filtering
- large base64 relay request memory optimization
- register/status/auth fixes
- default frontend routing and component structure

## Risk Register

| Risk | Likelihood | Impact | Mitigation | Exit criteria |
| --- | --- | --- | --- | --- |
| WeChat payment behavior drift while adapting to upstream payment code | Medium | High | Treat the current tested implementation as the contract; preserve routes, response fields, query gateway, throttling, and signing behavior | WeChat focused tests pass and diff review shows no external API/query change |
| Default frontend implementation underestimation | High | Medium | Implement classic first to preserve existing behavior, then map each feature into default using the frontend adaptation matrix | Both `web/classic` and `web/default` builds pass; feature checklist complete |
| Upstream payment provider changes conflict with local WeChat provider | Medium | High | Keep upstream provider protections and add WeChat behind the same guard model without altering existing providers | Stripe/Epay/Creem/Waffo/Waffo Pancake tests or targeted smoke checks still pass |
| Relay/auth regressions from Basic auth replay | Medium | High | Apply Basic auth changes only around credential-backed tokens and keep upstream relay metadata filtering intact | middleware and relay/common tests pass |
| Partial clone blob fetch failures slow conflict resolution | Medium | Medium | Fetch missing blobs before large diffs or use path-limited diffs; do not start destructive merge operations on a dirty worktree | implementation branch can run required diffs/tests without promisor fetch failures |
| Database compatibility regression | Low | High | Use GORM patterns and avoid database-specific SQL unless guarded by existing DB flags | changed model/migration tests pass on SQLite and SQL review confirms MySQL/PostgreSQL compatibility |
| Protected identifier edits | Low | High | Do not edit protected branding/metadata except where preserving local functionality requires additive code | final diff review confirms no protected identifier removal or rename |

## Verification Matrix

### Backend

Run broad backend verification:

- `go test ./...`

Run focused tests, adding or updating tests when the upstream baseline does not already cover the behavior:

- controller tests for token, payment, image task, raw input, and status endpoints
- model tests for token, top-up, subscription, payment query window, and migrations
- middleware tests for Basic auth behavior
- relay/common tests for override and relay info propagation
- WeChat wallet top-up tests covering QR response shape, callback success, callback idempotency, status polling, order-query reconciliation, failed query mapping, expiry behavior, and amount mismatch protection
- WeChat subscription tests covering QR response shape, callback success, callback idempotency, status polling, order-query reconciliation, failed query mapping, purchase cap behavior, and duplicate fulfillment prevention
- cross-provider callback protection tests to ensure WeChat changes do not weaken upstream `PaymentProvider` safeguards

Database compatibility should be checked through GORM-compatible patterns and at least SQLite execution for changed migration/model paths.

If a focused test cannot be run, the implementation report must name the exact command or test that could not run, the reason, and the residual risk. Review-only inspection is not sufficient for WeChat payment, Basic auth, token credential issuance, raw input capture, or image task query.

### Classic Frontend

Run:

- `cd web/classic && bun install && bun run build`

Verify:

- AgentSquare and ConfigGuide navigation and pages
- custom branding initialization
- token credential UI
- usage-log raw input modal
- WeChat QR checkout flows
- language selector behavior

### Default Frontend

Run:

- `cd web/default && bun install && bun run build`

Verify equivalent behavior for the same feature set implemented in the default frontend.

### Final Review

Before completion:

- confirm no active custom feature remains only under obsolete `web/src`
- inspect `git status`
- inspect final diff by feature group
- confirm untracked runtime artifacts are not staged
- report all executed tests and any known gaps

## Rollback Strategy

The current branch remains untouched, so coarse rollback is switching back to `codex/merge-new-version`.

The sync branch should use feature-group commits so individual capabilities can be reverted independently:

- low-coupling configuration
- token credentials and Basic auth
- raw input capture and image task query
- WeChat Native payment
- classic frontend migration
- default frontend adaptation

If default frontend adaptation proves higher risk during implementation, classic can remain the compatibility fallback while default fixes continue in follow-up commits. The final target remains dual-front-end feature parity.

## Deliverables

The sync is complete when these artifacts exist:

- branch `codex/sync-upstream-20260523` based on `upstream/main`
- preserved local backend and frontend features
- WeChat Native preserved behind its existing payment API and query contract, with any upstream payment integration kept internal
- local frontend features available in both `web/classic` and `web/default`
- reviewable commits grouped by feature
- verification evidence for backend tests, classic build, default build, and payment/token/log/image-task focused tests
- concise final sync report with changed files, preserved features, tests run, and remaining risks
