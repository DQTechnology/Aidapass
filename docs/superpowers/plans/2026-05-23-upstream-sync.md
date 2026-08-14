# Upstream Sync Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a new `codex/sync-upstream-20260523` branch from `upstream/main` that preserves the approved local second-development features without changing the tested WeChat payment API or query behavior.

**Architecture:** Use an isolated git worktree based on `upstream/main`, then replay local changes from `2e610e5fb39cc8f4c873e0f8242ae73a39d68ac2..7685c31f0dcd938e78d68f04a01ea6da3bc797be` by feature group. Backend features are restored first with focused tests, then classic frontend parity is restored, then default frontend equivalents are implemented using upstream's new structure.

**Tech Stack:** Go 1.22+, Gin, GORM, SQLite/MySQL/PostgreSQL-compatible migrations, React 18, Vite, Semi UI for classic frontend, upstream default TypeScript frontend, Bun for frontend scripts, PowerShell on Windows.

---

## Execution Rules

- Run all commands from PowerShell.
- Do not implement in `D:\Code\Project\new-api`; create the sync worktree in `D:\Code\Project\new-api-sync-upstream-20260523`.
- Never use whole-file `ours` or `theirs` conflict resolution for overlapping project files.
- Preserve the WeChat behavior contract from the spec exactly:
  - `POST /api/user/pay`
  - `POST /api/subscription/epay/pay`
  - `POST /api/user/wechat/notify`
  - `POST /api/subscription/wechat/notify`
  - `GET /api/user/pay/status?trade_no=...`
  - `GET /api/subscription/pay/status?trade_no=...`
  - signed WeChat Pay v2 `POST https://api.mch.weixin.qq.com/pay/orderquery`
  - `wechat_native_v2` provider marker and `wxpay` payment method
- Keep `.omx/`, `.playwright-mcp/`, `.superpowers/`, `bin/__pycache__/`, `web/dist.zip`, and temporary patch files untracked.
- Commit after each feature group only when that group's focused verification passes.

## Planned File Areas

Backend configuration:
- Modify: `.env.example`
- Modify: `common/init.go`

Token credentials and Basic auth:
- Create: `common/token_credential.go`
- Modify: `model/token.go`
- Modify: `controller/token.go`
- Modify: `controller/misc.go`
- Modify: `controller/option.go`
- Modify: `middleware/auth.go`
- Modify: `relay/common/override.go`
- Modify: `relay/common/relay_info.go`
- Modify: `router/api-router.go`
- Create: `bin/recover_token_credential.py`
- Create: `bin/test_recover_token_credential.py`
- Test: `controller/token_test.go`
- Test: `controller/misc_test.go`
- Test: `controller/option_test.go`
- Test: `middleware/auth_test.go`
- Test: `relay/common/override_test.go`
- Test: `relay/common/relay_info_test.go`

Raw input and image task:
- Create: `controller/log_input.go`
- Create: `model/log_input_payload.go`
- Create: `service/log_input_capture.go`
- Modify: `controller/relay.go`
- Modify: `main.go`
- Modify: `model/main.go`
- Modify: `router/api-router.go`
- Create: `controller/image_task.go`
- Create: `controller/image_task_content.go`
- Create: `dto/image_task.go`
- Create: `model/image_task.go`
- Create: `service/image_task_query.go`
- Create: `service/image_task_submit.go`
- Modify: `router/relay-router.go`
- Modify: `relay/channel/openai/relay-openai.go`
- Test: related `*_test.go` files in `controller/`, `model/`, and `service/`

WeChat Native payment:
- Create: `setting/payment_wechat.go`
- Create: `common/wechatpay.go`
- Create: `service/wechatpay_v2.go`
- Create: `service/wechatpay_v2_orderquery.go`
- Create: `controller/topup_wechat.go`
- Create: `controller/subscription_payment_wechat.go`
- Create: `controller/payment_status.go`
- Create: `controller/payment_status_wechat_query.go`
- Modify: `controller/topup.go`
- Modify: `controller/subscription_payment_epay.go`
- Modify: `controller/payment_webhook_availability.go`
- Modify: `model/topup.go`
- Modify: `model/subscription.go`
- Create: `model/payment_query_window.go`
- Modify: `model/option.go`
- Modify: `router/api-router.go`
- Test: `controller/topup_wechat_test.go`
- Test: `controller/subscription_payment_wechat_test.go`
- Test: `controller/payment_webhook_availability_test.go`
- Test: `controller/topup_info_test.go`
- Test: `controller/option_test.go`
- Test: `model/payment_query_window_test.go`
- Test: `model/payment_method_guard_test.go`
- Test: `service/wechatpay_v2_test.go`
- Test: `service/wechatpay_v2_orderquery_test.go`

Backend custom content:
- Modify: `controller/misc.go`
- Modify: `model/option.go`
- Modify: `router/api-router.go`
- Test: `controller/misc_test.go`

Classic frontend:
- Modify/create under `web/classic/src` corresponding to local old `web/src` features.
- Create: `web/classic/src/components/table/usage-logs/modals/RawInputModal.jsx`
- Create: `web/classic/src/components/topup/modals/WeChatPayQRCodeModal.jsx`
- Create: `web/classic/src/helpers/branding.js`
- Create: `web/classic/src/helpers/customPageContent.js`
- Create: `web/classic/src/helpers/headerNavModules.js`
- Create: `web/classic/src/helpers/paymentStatusPolling.js`
- Create: `web/classic/src/pages/AgentSquare/index.jsx`
- Create: `web/classic/src/pages/ConfigGuide/index.jsx`

Default frontend:
- Modify/create under `web/default/src/features/keys`, `web/default/src/features/usage-logs`, `web/default/src/features/wallet`, `web/default/src/features/subscriptions`, `web/default/src/features/system-settings`, `web/default/src/components/layout`, `web/default/src/routes`, `web/default/src/lib`, and `web/default/src/i18n`.

## Task 1: Create Isolated Sync Worktree

**Files:**
- Create worktree directory: `D:\Code\Project\new-api-sync-upstream-20260523`
- Carry docs from source branch:
  - `docs/superpowers/specs/2026-05-23-upstream-sync-design.md`
  - `docs/superpowers/plans/2026-05-23-upstream-sync.md`

- [ ] **Step 1: Verify upstream main still matches the spec**

Run from `D:\Code\Project\new-api`:

```powershell
git fetch upstream --prune
git rev-parse upstream/main
```

Expected: `fddf54ccc5cf1c97c7a48c657c3cc204b3d9f68f`.

- [ ] **Step 2: Create the sync worktree**

```powershell
git worktree add ..\new-api-sync-upstream-20260523 -b codex/sync-upstream-20260523 upstream/main
```

Expected: command exits 0 and creates `D:\Code\Project\new-api-sync-upstream-20260523`.

- [ ] **Step 3: Carry the approved spec and plan into the sync branch**

Run from `D:\Code\Project\new-api-sync-upstream-20260523`:

```powershell
git checkout codex/merge-new-version -- docs/superpowers/specs/2026-05-23-upstream-sync-design.md docs/superpowers/plans/2026-05-23-upstream-sync.md
```

Expected: both docs appear as staged or unstaged additions/modifications.

- [ ] **Step 4: Commit the planning documents**

```powershell
git add docs/superpowers/specs/2026-05-23-upstream-sync-design.md docs/superpowers/plans/2026-05-23-upstream-sync.md
git commit -m "Preserve sync plan on upstream baseline" -m "The sync branch starts from upstream/main, so the approved design and implementation plan are carried forward before feature replay begins." -m "Constraint: Keep implementation work isolated from codex/merge-new-version" -m "Confidence: high" -m "Scope-risk: narrow" -m "Tested: Documentation carried onto upstream baseline" -m "Not-tested: Feature replay not started"
```

Expected: one documentation commit on `codex/sync-upstream-20260523`.

## Task 2: Capture Upstream Baseline Evidence

**Files:**
- No code changes.
- Use log output in the final sync report.

- [ ] **Step 1: Record branch and status**

```powershell
git status --short --branch
git rev-parse HEAD
git rev-parse upstream/main
```

Expected: current branch is `codex/sync-upstream-20260523`; `upstream/main` is `fddf54ccc5cf1c97c7a48c657c3cc204b3d9f68f`.

- [ ] **Step 2: Run a lightweight upstream baseline test**

```powershell
go test ./common ./setting/... ./model ./middleware ./relay/common ./controller -run 'TestGetOptions|TestGetStatus|TestPayment|TestToken|TestWeChat|TestImageTask|TestLogInput|TestApplyParamOverride|TestRelayInfo|TestTokenAuth' -count=1
```

Expected: PASS, or a clearly recorded upstream-only failure before local replay starts.

- [ ] **Step 3: Run frontend dependency presence checks**

```powershell
Test-Path .\web\classic\package.json
Test-Path .\web\default\package.json
```

Expected: both commands print `True`.

## Task 3: Restore Classroom Shared-IP Rate Limit Configuration

**Files:**
- Modify: `.env.example`
- Modify: `common/init.go`

- [ ] **Step 1: Generate the feature patch**

```powershell
$base = '2e610e5fb39cc8f4c873e0f8242ae73a39d68ac2'
$tip = '7685c31f0dcd938e78d68f04a01ea6da3bc797be'
$patch = Join-Path $env:TEMP 'new-api-classroom-rate-limit.patch'
git diff $base $tip -- .env.example common/init.go > $patch
Get-Item $patch
```

Expected: patch file exists and is non-empty.

- [ ] **Step 2: Apply the patch**

```powershell
git apply --3way $env:TEMP\new-api-classroom-rate-limit.patch
```

Expected: patch applies cleanly or leaves conflict markers only in `.env.example` / `common/init.go`.

- [ ] **Step 3: Resolve conflicts by preserving upstream init behavior**

Keep upstream environment initialization order and add the local classroom shared-IP rate-limit setting in the same section as the current `common/init.go` environment parsing. Do not remove any upstream environment variables.

- [ ] **Step 4: Run focused verification**

```powershell
go test ./common -count=1
```

Expected: PASS.

- [ ] **Step 5: Commit**

```powershell
git add .env.example common/init.go
git commit -m "Preserve classroom rate-limit configuration after upstream sync" -m "The upstream baseline keeps its environment initialization, while the local classroom shared-IP rate-limit configuration remains available." -m "Constraint: Do not regress upstream env parsing" -m "Confidence: high" -m "Scope-risk: narrow" -m "Tested: go test ./common -count=1" -m "Not-tested: Runtime deployment env loading"
```

Expected: commit succeeds.

## Task 4: Restore Token Credentials and Basic Auth

**Files:**
- Create/modify backend files listed in the token credentials and Basic auth file area.
- Create/modify tests listed in the same file area.
- Do not modify frontend in this task.

- [ ] **Step 1: Apply token and Basic auth tests first**

```powershell
$base = '2e610e5fb39cc8f4c873e0f8242ae73a39d68ac2'
$tip = '7685c31f0dcd938e78d68f04a01ea6da3bc797be'
$patch = Join-Path $env:TEMP 'new-api-token-basic-tests.patch'
git diff $base $tip -- controller/token_test.go controller/misc_test.go controller/option_test.go middleware/auth_test.go relay/common/override_test.go relay/common/relay_info_test.go bin/test_recover_token_credential.py > $patch
git apply --3way $patch
```

Expected: tests apply. Some Go tests may not compile until implementation files are applied.

- [ ] **Step 2: Run failing focused tests**

```powershell
go test ./controller ./middleware ./relay/common -run 'TestAddTokenCredentialModeReturnsUsernamePassword|TestGetAllTokensIncludesCredentialUsername|TestGetTokenPasswordRequiresOwnershipAndReturnsFullPassword|TestTokenAuthAcceptsBasicCredentialBackedToken|TestTokenAuthRejectsBasicForKeyOnlyToken|TestTokenAuthReadOnlyAcceptsBasicCredentialBackedToken|TestTokenAuthRejectsMalformedBasicHeader|TestTokenAuthRejectsBasicWhenAliasTokenSourceAlsoExists|TestTokenAuthRejectsMultipleAuthorizationHeaders|TestRelayInfoGetFinalRequestRelayFormat|TestCloneRequestHeadersExcludesSensitiveAuthorizationHeaders|TestApplyParamOverrideWithRelayInfo' -count=1
```

Expected: FAIL or compile failure caused by missing token credential implementation.

- [ ] **Step 3: Apply implementation patch**

```powershell
$patch = Join-Path $env:TEMP 'new-api-token-basic-implementation.patch'
git diff $base $tip -- common/token_credential.go controller/token.go controller/misc.go controller/option.go model/token.go middleware/auth.go relay/common/override.go relay/common/relay_info.go router/api-router.go setting/operation_setting/token_setting.go bin/recover_token_credential.py > $patch
git apply --3way $patch
```

Expected: patch applies or conflicts are limited to listed files.

- [ ] **Step 4: Resolve token conflicts without weakening upstream security**

Keep upstream token masking, status, auth, and relay metadata filtering. Preserve local behavior that returns credential username/password only at creation or explicit recovery endpoints, and never in list/search token responses.

- [ ] **Step 5: Run focused tests**

```powershell
go test ./controller ./middleware ./relay/common -run 'TestAddTokenCredentialModeReturnsUsernamePassword|TestGetAllTokensIncludesCredentialUsername|TestGetTokenPasswordRequiresOwnershipAndReturnsFullPassword|TestGetAllTokensMasksKeyInResponse|TestSearchTokensMasksKeyInResponse|TestGetTokenMasksKeyInResponse|TestUpdateTokenMasksKeyInResponse|TestGetTokenKeyRequiresOwnershipAndReturnsFullKey|TestTokenAuthAcceptsBasicCredentialBackedToken|TestTokenAuthRejectsBasicForKeyOnlyToken|TestTokenAuthReadOnlyAcceptsBasicCredentialBackedToken|TestTokenAuthRejectsMalformedBasicHeader|TestTokenAuthRejectsBasicWhenAliasTokenSourceAlsoExists|TestTokenAuthRejectsMultipleAuthorizationHeaders|TestApplyParamOverrideWithRelayInfo|TestRelayInfoGetFinalRequestRelayFormat|TestCloneRequestHeadersExcludesSensitiveAuthorizationHeaders' -count=1
```

Expected: PASS.

- [ ] **Step 6: Run recovery script test**

```powershell
python .\bin\test_recover_token_credential.py
```

Expected: exit code 0.

- [ ] **Step 7: Commit**

```powershell
git add common/token_credential.go controller/token.go controller/misc.go controller/option.go model/token.go middleware/auth.go relay/common/override.go relay/common/relay_info.go router/api-router.go setting/operation_setting/token_setting.go bin/recover_token_credential.py bin/test_recover_token_credential.py controller/token_test.go controller/misc_test.go controller/option_test.go middleware/auth_test.go relay/common/override_test.go relay/common/relay_info_test.go
git commit -m "Preserve credential-backed relay tokens after upstream sync" -m "Token credentials and Basic auth are restored on the upstream baseline while keeping upstream token masking and relay metadata behavior." -m "Constraint: Credential secrets must not appear in token list or search responses" -m "Rejected: Reuse raw token keys as Basic passwords | exposes bearer credentials directly" -m "Confidence: high" -m "Scope-risk: moderate" -m "Tested: focused controller, middleware, and relay/common token tests" -m "Tested: python .\\bin\\test_recover_token_credential.py" -m "Not-tested: External client Basic auth integration"
```

Expected: commit succeeds.

## Task 5: Restore Raw Input Capture and Image Task Query

**Files:**
- Create/modify raw input and image task files listed in the planned file areas.

- [ ] **Step 1: Apply raw input and image task tests first**

```powershell
$base = '2e610e5fb39cc8f4c873e0f8242ae73a39d68ac2'
$tip = '7685c31f0dcd938e78d68f04a01ea6da3bc797be'
$patch = Join-Path $env:TEMP 'new-api-raw-input-image-task-tests.patch'
git diff $base $tip -- controller/log_input_test.go model/log_input_payload_test.go service/log_input_capture_test.go controller/image_task_test.go controller/image_task_content_test.go model/image_task_test.go service/image_task_query_test.go service/image_task_submit_test.go > $patch
git apply --3way $patch
```

Expected: tests apply.

- [ ] **Step 2: Run failing focused tests**

```powershell
go test ./controller ./model ./service -run 'TestGetLogInputPayload|TestCreateLogInputPayload|TestEnrichLogInputPayload|TestDeleteExpiredLogInputPayloads|TestShouldCaptureLogInput|TestBuildLogInputPayloadIngress|TestGetImageTaskStatus|TestGetImageTaskContent|TestCreateImageTask|TestGetImageTaskByTaskID|TestUpdateImageTaskStatus|TestQueryImageTaskStatus|TestMaybeRecordAsyncImageTask' -count=1
```

Expected: FAIL or compile failure caused by missing implementation files.

- [ ] **Step 3: Apply implementation patch**

```powershell
$patch = Join-Path $env:TEMP 'new-api-raw-input-image-task-implementation.patch'
git diff $base $tip -- controller/log_input.go model/log_input_payload.go service/log_input_capture.go controller/relay.go main.go model/main.go router/api-router.go controller/image_task.go controller/image_task_content.go dto/image_task.go model/image_task.go service/image_task_query.go service/image_task_submit.go router/relay-router.go relay/channel/openai/relay-openai.go > $patch
git apply --3way $patch
```

Expected: patch applies or conflicts are limited to listed files.

- [ ] **Step 4: Resolve relay conflicts by keeping upstream performance fixes**

Preserve upstream request metadata extraction, disabled field filtering, and large base64 memory improvements. Add local raw input capture and image task recording around those upstream paths without reverting them.

- [ ] **Step 5: Run focused tests**

```powershell
go test ./controller ./model ./service ./relay/channel/openai -run 'TestGetLogInputPayload|TestCreateLogInputPayload|TestEnrichLogInputPayload|TestDeleteExpiredLogInputPayloads|TestShouldCaptureLogInput|TestBuildLogInputPayloadIngress|TestGetImageTaskStatus|TestGetImageTaskContent|TestCreateImageTask|TestGetImageTaskByTaskID|TestUpdateImageTaskStatus|TestQueryImageTaskStatus|TestMaybeRecordAsyncImageTask' -count=1
```

Expected: PASS.

- [ ] **Step 6: Commit**

```powershell
git add controller/log_input.go model/log_input_payload.go service/log_input_capture.go controller/relay.go main.go model/main.go router/api-router.go controller/image_task.go controller/image_task_content.go dto/image_task.go model/image_task.go service/image_task_query.go service/image_task_submit.go router/relay-router.go relay/channel/openai/relay-openai.go controller/log_input_test.go model/log_input_payload_test.go service/log_input_capture_test.go controller/image_task_test.go controller/image_task_content_test.go model/image_task_test.go service/image_task_query_test.go service/image_task_submit_test.go
git commit -m "Restore raw input capture and image task queries" -m "The upstream relay path keeps its performance and metadata fixes while local raw request capture and async image task querying are restored." -m "Constraint: Do not revert upstream large-base64 relay memory optimization" -m "Confidence: medium" -m "Scope-risk: moderate" -m "Tested: focused raw input and image task Go tests" -m "Not-tested: Live upstream image provider polling"
```

Expected: commit succeeds.

## Task 6: Restore WeChat Native Payment Without External API Changes

**Files:**
- Create/modify WeChat Native payment files listed in planned file areas.

- [ ] **Step 1: Apply WeChat payment tests first**

```powershell
$base = '2e610e5fb39cc8f4c873e0f8242ae73a39d68ac2'
$tip = '7685c31f0dcd938e78d68f04a01ea6da3bc797be'
$patch = Join-Path $env:TEMP 'new-api-wechat-payment-tests.patch'
git diff $base $tip -- controller/topup_wechat_test.go controller/subscription_payment_wechat_test.go controller/payment_webhook_availability_test.go controller/topup_info_test.go controller/option_test.go model/payment_query_window_test.go model/payment_method_guard_test.go service/wechatpay_v2_test.go service/wechatpay_v2_orderquery_test.go controller/subscription_payment_checkout_failure_test.go > $patch
git apply --3way $patch
```

Expected: tests apply.

- [ ] **Step 2: Run failing focused WeChat tests**

```powershell
go test ./controller ./model ./service -run 'TestRequestPayWechatMode|TestWeChatTopUpNotify|TestGetWalletPayStatus|TestSubscriptionRequestWechatMode|TestGetSubscriptionPayStatus|TestSubscriptionWeChatNotify|TestBuildUnifiedOrderRequest|TestSignWeChatV2|TestVerifyWeChat|TestBuildWeChatOrderQueryRequest|TestParseWeChatOrderQueryResponse|TestMapWeChatTradeStateToLocalAction|TestClaimTopUpProviderQueryWindow|TestClaimSubscriptionOrderProviderQueryWindow|TestIsWechatNativeV2WebhookConfigured|TestGetTopUpInfoWechatNativeV2|TestGetOptionsIncludesWeChatProviderModeAndAppID|TestCompleteSubscriptionOrder|TestUpdatePendingTopUpStatus|TestRechargeWaffoPancake' -count=1
```

Expected: FAIL or compile failure caused by missing implementation files.

- [ ] **Step 3: Apply implementation patch**

```powershell
$patch = Join-Path $env:TEMP 'new-api-wechat-payment-implementation.patch'
git diff $base $tip -- setting/payment_wechat.go common/wechatpay.go service/wechatpay_v2.go service/wechatpay_v2_orderquery.go controller/topup_wechat.go controller/subscription_payment_wechat.go controller/payment_status.go controller/payment_status_wechat_query.go controller/topup.go controller/subscription_payment_epay.go controller/subscription_payment_creem.go controller/subscription_payment_stripe.go controller/payment_webhook_availability.go model/topup.go model/subscription.go model/payment_query_window.go model/option.go router/api-router.go model/db_time.go > $patch
git apply --3way $patch
```

Expected: patch applies or conflicts are limited to listed files.

- [ ] **Step 4: Resolve payment conflicts by preserving both upstream providers and local WeChat contract**

Keep upstream Stripe/Epay/Creem/Waffo/Waffo Pancake behavior and `PaymentProvider` protections. Preserve the WeChat contract from the spec exactly:

```text
POST /api/user/pay
POST /api/subscription/epay/pay
POST /api/user/wechat/notify
POST /api/subscription/wechat/notify
GET /api/user/pay/status?trade_no=...
GET /api/subscription/pay/status?trade_no=...
POST https://api.mch.weixin.qq.com/pay/orderquery
provider = wechat_native_v2
payment_method = wxpay
```

- [ ] **Step 5: Run WeChat service tests**

```powershell
go test ./service -run 'TestBuildUnifiedOrderRequestIncludesNativeFields|TestBuildUnifiedOrderRequestSignsWhenSignKeyProvided|TestClassifyUnifiedOrderTransportErrorAsPending|TestSignWeChatV2|TestVerifyWeChatNotifySignature|TestVerifyWeChatUnifiedOrderResponseSignature|TestClassifyWeChatUnifiedOrderResponse|TestBuildWeChatOrderQueryRequestIncludesSignedFields|TestParseWeChatOrderQueryResponseAndVerifySignature|TestMapWeChatTradeStateToLocalAction' -count=1
```

Expected: PASS.

- [ ] **Step 6: Run WeChat model tests**

```powershell
go test ./model -run 'TestClaimTopUpProviderQueryWindow|TestClaimSubscriptionOrderProviderQueryWindow|TestRechargeWaffoPancake_RejectsMismatchedPaymentMethod|TestUpdatePendingTopUpStatus_RejectsMismatchedPaymentMethod|TestCompleteSubscriptionOrder_RejectsMismatchedPaymentMethod|TestCompleteSubscriptionOrder_DoesNotRecheckMaxPurchaseLimitAtFulfillment|TestEnsureSubscriptionPurchaseAllowed|TestCreatePendingSubscriptionOrderUnderCap|TestExpireSubscriptionOrder_RejectsMismatchedPaymentMethod' -count=1
```

Expected: PASS.

- [ ] **Step 7: Run WeChat controller tests**

```powershell
go test ./controller -run 'TestRequestPayWechatModeReturnsQRCodePayload|TestRequestPayWechatModeMarksFailedOnBusinessFailure|TestRequestPayWechatModeKeepsPendingOnTransportTimeout|TestWeChatTopUpNotifyCreditsQuota|TestWeChatTopUpNotifyRejectsInvalidSignature|TestWeChatTopUpNotifyIsIdempotent|TestWeChatTopUpNotifyRetriesAfterQuotaCreditFailure|TestGetWalletPayStatus|TestSubscriptionRequestWechatMode|TestGetSubscriptionPayStatus|TestSubscriptionWeChatNotify|TestGetTopUpInfoWechatNativeV2|TestGetOptionsIncludesWeChatProviderModeAndAppID|TestIsWechatNativeV2WebhookConfigured|TestSubscriptionRequestEpayModeUsesLegacyPath' -count=1
```

Expected: PASS.

- [ ] **Step 8: Verify WeChat external contract did not drift**

```powershell
rg -n 'POST\\(\"/wechat/notify\"|POST\\(\"/subscription/wechat/notify\"|GET\\(\"/pay/status\"|POST\\(\"/pay\"|POST\\(\"/epay/pay\"|orderquery|wechat_native_v2|PaymentMethodWxpay' router controller service setting model
```

Expected: output includes the preserved routes, `orderquery`, `wechat_native_v2`, and `PaymentMethodWxpay`.

- [ ] **Step 9: Commit**

```powershell
git add setting/payment_wechat.go common/wechatpay.go service/wechatpay_v2.go service/wechatpay_v2_orderquery.go controller/topup_wechat.go controller/subscription_payment_wechat.go controller/payment_status.go controller/payment_status_wechat_query.go controller/topup.go controller/subscription_payment_epay.go controller/subscription_payment_creem.go controller/subscription_payment_stripe.go controller/payment_webhook_availability.go model/topup.go model/subscription.go model/payment_query_window.go model/option.go router/api-router.go model/db_time.go controller/topup_wechat_test.go controller/subscription_payment_wechat_test.go controller/payment_webhook_availability_test.go controller/topup_info_test.go controller/option_test.go model/payment_query_window_test.go model/payment_method_guard_test.go service/wechatpay_v2_test.go service/wechatpay_v2_orderquery_test.go controller/subscription_payment_checkout_failure_test.go
git commit -m "Preserve tested WeChat Native payment on upstream baseline" -m "WeChat Native wallet and subscription checkout remain on the existing API and status-query contract while upstream payment-provider protections are retained." -m "Constraint: WeChat payment interfaces and query behavior must remain unchanged" -m "Constraint: Keep upstream Waffo Pancake, paid-compliance, and PaymentProvider protections" -m "Rejected: Introduce new WeChat-specific payment endpoints | breaks tested frontend and integration contract" -m "Confidence: high" -m "Scope-risk: broad" -m "Tested: focused WeChat controller, model, and service tests" -m "Not-tested: Live WeChat gateway transaction"
```

Expected: commit succeeds.

## Task 7: Restore AgentSquare and ConfigGuide Backend

**Files:**
- Modify: `controller/misc.go`
- Modify: `model/option.go`
- Modify: `router/api-router.go`
- Test: `controller/misc_test.go`

- [ ] **Step 1: Apply backend content tests**

```powershell
$base = '2e610e5fb39cc8f4c873e0f8242ae73a39d68ac2'
$tip = '7685c31f0dcd938e78d68f04a01ea6da3bc797be'
$patch = Join-Path $env:TEMP 'new-api-custom-content-backend-tests.patch'
git diff $base $tip -- controller/misc_test.go > $patch
git apply --3way $patch
```

Expected: tests apply.

- [ ] **Step 2: Apply backend content implementation**

```powershell
$patch = Join-Path $env:TEMP 'new-api-custom-content-backend-implementation.patch'
git diff $base $tip -- controller/misc.go model/option.go router/api-router.go > $patch
git apply --3way $patch
```

Expected: patch applies or conflicts are limited to listed files.

- [ ] **Step 3: Resolve misc/status conflicts**

Keep upstream `/api/status` fields, upstream register/status fixes, and local AgentSquare/ConfigGuide content endpoints/options.

- [ ] **Step 4: Run focused tests**

```powershell
go test ./controller -run 'TestGetStatusIncludesTokenCredentialModeFlag|TestGetAgentSquareContent|TestGetConfigGuideContent' -count=1
```

Expected: PASS.

- [ ] **Step 5: Commit**

```powershell
git add controller/misc.go controller/misc_test.go model/option.go router/api-router.go
git commit -m "Restore configurable public content endpoints" -m "AgentSquare and ConfigGuide content options are restored without dropping upstream status and registration fields." -m "Constraint: Keep upstream /api/status compatibility" -m "Confidence: high" -m "Scope-risk: narrow" -m "Tested: go test ./controller -run 'TestGetStatusIncludesTokenCredentialModeFlag|TestGetAgentSquareContent|TestGetConfigGuideContent' -count=1" -m "Not-tested: Frontend route rendering"
```

Expected: commit succeeds.

## Task 8: Restore Classic Frontend Feature Parity

**Files:**
- Modify/create under `web/classic/src` listed in the classic frontend file area.
- Do not create active feature files under old `web/src`.

- [ ] **Step 1: Generate classic patch from old frontend paths**

Run from sync worktree:

```powershell
$base = '2e610e5fb39cc8f4c873e0f8242ae73a39d68ac2'
$tip = '7685c31f0dcd938e78d68f04a01ea6da3bc797be'
$classicPatch = Join-Path $env:TEMP 'new-api-classic-frontend.patch'
git diff $base $tip -- web/src/App.jsx web/src/components/layout/Footer.jsx web/src/components/layout/PageLayout.jsx web/src/components/layout/headerbar/LanguageSelector.jsx web/src/components/settings/OtherSetting.jsx web/src/components/settings/PaymentSetting.jsx web/src/components/settings/SystemSetting.jsx web/src/components/table/tokens/TokensActions.jsx web/src/components/table/tokens/TokensColumnDefs.jsx web/src/components/table/tokens/TokensTable.jsx web/src/components/table/tokens/index.jsx web/src/components/table/tokens/modals/EditTokenModal.jsx web/src/components/table/usage-logs/index.jsx web/src/components/table/usage-logs/modals/RawInputModal.jsx web/src/components/topup/index.jsx web/src/components/topup/SubscriptionPlansCard.jsx web/src/components/topup/modals/WeChatPayQRCodeModal.jsx web/src/helpers/branding.js web/src/helpers/branding.test.js web/src/helpers/customPageContent.js web/src/helpers/customPageContent.test.js web/src/helpers/headerNavModules.js web/src/helpers/headerNavModules.test.js web/src/helpers/index.js web/src/helpers/paymentStatusPolling.js web/src/helpers/render.jsx web/src/helpers/token.js web/src/hooks/common/useHeaderBar.js web/src/hooks/common/useNavigation.js web/src/hooks/tokens/useTokensData.jsx web/src/hooks/usage-logs/useUsageLogsData.jsx web/src/i18n/locales/en.json web/src/i18n/locales/fr.json web/src/i18n/locales/ja.json web/src/i18n/locales/ru.json web/src/i18n/locales/vi.json web/src/i18n/locales/zh-CN.json web/src/i18n/locales/zh-TW.json web/src/pages/AgentSquare/index.jsx web/src/pages/ConfigGuide/index.jsx web/src/pages/Setting/Operation/SettingsGeneral.jsx web/src/pages/Setting/Operation/SettingsHeaderNavModules.jsx web/src/pages/Setting/Payment/SettingsPaymentGateway.jsx > $classicPatch
```

Expected: patch file exists. Do not apply it directly to `web/src`.

- [ ] **Step 2: Port patch hunks into `web/classic/src`**

For each `web/src/...` path in the patch, apply the same local behavior to `web/classic/src/...`. For files that already exist in `web/classic/src`, merge the local hunk into the upstream classic file. For files that do not exist, create the equivalent `web/classic/src/...` file.

Required created files:

```text
web/classic/src/components/table/usage-logs/modals/RawInputModal.jsx
web/classic/src/components/topup/modals/WeChatPayQRCodeModal.jsx
web/classic/src/helpers/branding.js
web/classic/src/helpers/branding.test.js
web/classic/src/helpers/customPageContent.js
web/classic/src/helpers/customPageContent.test.js
web/classic/src/helpers/headerNavModules.js
web/classic/src/helpers/headerNavModules.test.js
web/classic/src/helpers/paymentStatusPolling.js
web/classic/src/pages/AgentSquare/index.jsx
web/classic/src/pages/ConfigGuide/index.jsx
```

- [ ] **Step 3: Verify old frontend path is not active**

```powershell
git status --short | Select-String 'web/src'
```

Expected: no output for active feature changes under `web/src`.

- [ ] **Step 4: Run classic frontend install/build**

```powershell
Set-Location .\web\classic
bun install
bun run build
Set-Location ..\..
```

Expected: build exits 0.

- [ ] **Step 5: Run portable classic helper tests if script exists**

```powershell
Set-Location .\web\classic
if (Select-String -Path package.json -Pattern '"test"') { bun run test -- --run helpers } else { Write-Output 'classic has no test script; helper tests covered by build/import checks' }
Set-Location ..\..
```

Expected: either helper tests pass or the message confirms there is no classic test script.

- [ ] **Step 6: Commit**

```powershell
git add web/classic
git commit -m "Restore local features in classic frontend" -m "The old web/src customizations are migrated into upstream's classic frontend tree so no active behavior remains stranded under deleted paths." -m "Constraint: Do not use obsolete web/src as an active feature path" -m "Confidence: medium" -m "Scope-risk: moderate" -m "Tested: cd web/classic && bun install && bun run build" -m "Not-tested: Browser smoke test"
```

Expected: commit succeeds.

## Task 9: Implement Default Frontend Feature Parity

**Files:**
- Modify/create under `web/default/src`:
  - `web/default/src/routes`
  - `web/default/src/components/layout`
  - `web/default/src/features/keys`
  - `web/default/src/features/usage-logs`
  - `web/default/src/features/wallet`
  - `web/default/src/features/subscriptions`
  - `web/default/src/features/system-settings`
  - `web/default/src/lib`
  - `web/default/src/i18n`

- [ ] **Step 1: Inspect default frontend route conventions**

```powershell
git ls-tree -r --name-only HEAD:web/default/src/routes | Select-String 'wallet|keys|usage-logs|system-settings|index|about'
git ls-tree -r --name-only HEAD:web/default/src/features | Select-String 'keys|usage-logs|wallet|subscriptions|system-settings'
```

Expected: output shows the route and feature directories used as targets.

- [ ] **Step 2: Add default AgentSquare and ConfigGuide routes**

Create route files following the TanStack route file pattern already used under `web/default/src/routes`. Use the existing backend option/content APIs from Task 7. Keep names and navigation labels compatible with classic.

Minimum route targets:

```text
web/default/src/routes/_authenticated/agent-square/index.tsx
web/default/src/routes/_authenticated/config-guide/index.tsx
```

If upstream route generation requires an update command, run the existing default frontend route generation script from `web/default/package.json`.

- [ ] **Step 3: Add default navigation entries**

Modify the default navigation configuration to expose AgentSquare and ConfigGuide using upstream's nav module pattern:

```text
web/default/src/components/layout/config/top-nav.config.ts
web/default/src/lib/nav-modules.ts
```

Preserve upstream public-module access control.

- [ ] **Step 4: Add token credential UI to default keys feature**

Modify the default keys feature so token creation can display one-time credential username/password and explicit recovery can fetch the credential password without exposing it in list rows.

Target areas:

```text
web/default/src/features/keys
web/default/src/features/keys/components
web/default/src/features/keys/hooks or api files if present
```

Use existing backend token endpoints restored in Task 4.

- [ ] **Step 5: Add raw input modal to default usage logs**

Modify the default usage logs feature so authorized users can open raw input details from a usage log row.

Target areas:

```text
web/default/src/features/usage-logs/api.ts
web/default/src/features/usage-logs/components/dialogs
web/default/src/features/usage-logs/components/usage-logs-table.tsx
```

Use the raw input backend endpoint restored in Task 5.

- [ ] **Step 6: Add WeChat QR checkout to default wallet and subscription flows**

Modify default wallet and subscription features to handle the current WeChat QR response shape from the existing APIs:

```text
web/default/src/features/wallet/components/dialogs
web/default/src/features/wallet/hooks/use-payment.ts
web/default/src/features/wallet/lib/payment.ts
web/default/src/features/wallet/components/subscription-plans-card.tsx
web/default/src/features/subscriptions/api.ts
web/default/src/features/subscriptions/components/dialogs/subscription-purchase-dialog.tsx
```

Preserve frontend polling endpoints:

```text
/api/user/pay/status?trade_no=...
/api/subscription/pay/status?trade_no=...
```

- [ ] **Step 7: Preserve branding and language behavior**

Map classic branding and language behavior into default frontend without changing protected identifiers.

Target areas:

```text
web/default/src/components/layout/components/system-brand.tsx
web/default/src/components/layout/components/footer.tsx
web/default/src/components/language-switcher.tsx
web/default/src/i18n/config.ts
web/default/src/i18n/languages.ts
web/default/src/i18n/locales/en.json
web/default/src/i18n/locales/zh.json
```

- [ ] **Step 8: Build default frontend**

```powershell
Set-Location .\web\default
bun install
bun run build
Set-Location ..\..
```

Expected: build exits 0.

- [ ] **Step 9: Verify no obsolete frontend path is active**

```powershell
git status --short | Select-String 'web/src'
```

Expected: no output.

- [ ] **Step 10: Commit**

```powershell
git add web/default
git commit -m "Add local feature parity to default frontend" -m "The upstream default frontend now exposes the same local features as classic while preserving the existing backend and WeChat payment contracts." -m "Constraint: Follow upstream default frontend route and feature structure" -m "Constraint: Do not introduce new WeChat-specific frontend endpoints" -m "Confidence: medium" -m "Scope-risk: broad" -m "Tested: cd web/default && bun install && bun run build" -m "Not-tested: Browser smoke test"
```

Expected: commit succeeds.

## Task 10: Full Verification and Sync Report

**Files:**
- Create: `docs/superpowers/plans/2026-05-23-upstream-sync-report.md`

- [ ] **Step 1: Run full Go tests**

```powershell
go test ./...
```

Expected: PASS. If any test fails, stop and fix before continuing.

- [ ] **Step 2: Run focused invariant checks**

```powershell
go test ./controller ./model ./middleware ./relay/common ./service -run 'TestRequestPayWechatMode|TestWeChatTopUpNotify|TestGetWalletPayStatus|TestSubscriptionRequestWechatMode|TestGetSubscriptionPayStatus|TestSubscriptionWeChatNotify|TestTokenAuth|TestAddTokenCredential|TestGetTokenPassword|TestGetLogInputPayload|TestImageTask|TestApplyParamOverrideWithRelayInfo|TestBuildWeChatOrderQueryRequest|TestMapWeChatTradeStateToLocalAction' -count=1
```

Expected: PASS.

- [ ] **Step 3: Build both frontends**

```powershell
Set-Location .\web\classic
bun install
bun run build
Set-Location ..\default
bun install
bun run build
Set-Location ..\..
```

Expected: both builds exit 0.

- [ ] **Step 4: Verify WeChat contract strings**

```powershell
rg -n 'POST\\(\"/wechat/notify\"|POST\\(\"/subscription/wechat/notify\"|GET\\(\"/pay/status\"|POST\\(\"/pay\"|POST\\(\"/epay/pay\"|orderquery|wechat_native_v2|PaymentMethodWxpay|poll_interval_seconds|display_mode' router controller service setting model web/classic web/default
```

Expected: output includes preserved backend routes, status APIs, `orderquery`, `wechat_native_v2`, `PaymentMethodWxpay`, and frontend handling for `poll_interval_seconds` / `display_mode`.

- [ ] **Step 5: Verify no active features remain under obsolete `web/src`**

```powershell
git ls-files web/src
git status --short | Select-String 'web/src'
```

Expected: no tracked active feature files from this sync under `web/src`, and no pending `web/src` changes.

- [ ] **Step 6: Create sync report**

Create `docs/superpowers/plans/2026-05-23-upstream-sync-report.md` with this content shape:

```markdown
# Upstream Sync Report

## Baseline

- Upstream base:
- Sync branch:
- Local feature source:

## Preserved Local Features

- Classroom shared-IP rate limits
- Token credentials and Basic auth
- Raw input capture
- Image task query/proxy
- WeChat Native payment with unchanged API/query behavior
- AgentSquare and ConfigGuide
- Custom branding
- Language policy

## WeChat Contract Verification

- Payment routes:
- Callback routes:
- Status query routes:
- Order query behavior:
- Tests run:

## Frontend Coverage

- Classic:
- Default:

## Verification

- Go tests:
- Classic build:
- Default build:
- Focused tests:

## Remaining Risks

- List only verified residual risks with reason and owner.
```

Fill each bullet with actual commit hashes, commands, and outcomes from this implementation.

- [ ] **Step 7: Commit report**

```powershell
git add docs/superpowers/plans/2026-05-23-upstream-sync-report.md
git commit -m "Document upstream sync verification" -m "The report records the final baseline, preserved local features, WeChat contract checks, frontend coverage, and verification evidence." -m "Constraint: Report must name any verification gap explicitly" -m "Confidence: high" -m "Scope-risk: narrow" -m "Tested: go test ./...; classic build; default build; focused invariant checks" -m "Not-tested: Live production payment"
```

Expected: commit succeeds.

- [ ] **Step 8: Final branch status**

```powershell
git status --short --branch
git log --oneline --decorate --max-count=12
```

Expected: clean tracked worktree except explicitly ignored/untracked runtime artifacts; recent commits are feature-grouped.

## Self-Review Checklist

- [ ] Every spec feature maps to at least one task above.
- [ ] WeChat API and query behavior remain unchanged by contract and tests.
- [ ] No task uses `web/src` as a final active frontend location.
- [ ] Each backend task writes or applies tests before implementation.
- [ ] Each feature group has a commit boundary and verification command.
- [ ] Final report records commands, outcomes, and residual risks.
