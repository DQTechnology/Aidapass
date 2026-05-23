# Upstream Sync Verification Report

## Summary

- Sync branch: `codex/sync-upstream-20260523`
- Upstream baseline: `upstream/main@ebbe31553309b10ca743f968c173d8e48e75b846`
- Verified implementation head before this report commit: `3aa270f20ee79109a3bd9644cb19be94df8d86fa`
- Result: local second-development features were replayed onto the upstream baseline in small functional commits.
- Worktree: `D:\Code\Project\new-api-sync-upstream-20260523`

The original worktree at `D:\Code\Project\new-api` was not modified.
This report commit is documentation-only.

## Preserved Local Features

- Classroom shared-IP rate-limit configuration.
- Credential-backed relay tokens, credential recovery, and Basic auth compatibility.
- Raw input capture and image task query/proxy behavior.
- WeChat Native v2 wallet top-up and subscription checkout.
- AgentSquare and ConfigGuide backend option/content APIs.
- Custom public content and branding boot behavior after the upstream frontend split.
- Classic frontend parity under `web/classic/src`.
- Default frontend parity under `web/default/src`.

`git ls-files web/src` returns no tracked active old frontend tree. The remaining `web/src` mentions are documentation or example comments, not active feature files.

## WeChat Contract Verification

The synced branch preserves the required WeChat Native v2 external contract:

- Wallet QR checkout: `POST /api/user/pay`
- Subscription QR checkout: `POST /api/subscription/epay/pay`
- Wallet callback: `POST /api/user/wechat/notify`
- Subscription callback: `POST /api/subscription/wechat/notify`
- Wallet status polling: `GET /api/user/pay/status?trade_no=...`
- Subscription status polling: `GET /api/subscription/pay/status?trade_no=...`
- Query gateway remains signed WeChat Pay v2 `POST https://api.mch.weixin.qq.com/pay/orderquery`
- Provider marker remains `wechat_native_v2`
- Payment method remains `wxpay`

Frontend endpoint checks confirm both frontend trees still call the existing wallet/subscription pay and status APIs. No new WeChat-specific frontend endpoint was introduced.

## Frontend Coverage

Classic frontend:

- Token table supports mixed credential/non-credential rows.
- Normal API-key rows keep key reveal/copy, batch copy, chat actions, and connection-info copy.
- Credential rows expose username and explicit password recovery without falling back to row password data.
- Usage logs expose raw input details through the restored raw input endpoint.
- Wallet and subscription flows support WeChat QR checkout and status polling.
- Branding and custom content helpers were restored with focused tests.

Default frontend:

- Keys feature supports credential creation display, explicit password recovery, Basic auth header copy, and paginated filtered search.
- Usage logs expose raw input details through a dedicated dialog.
- Wallet and subscription flows support WeChat QR checkout and status polling against existing APIs.
- Credential UI locale keys exist in `en`, `zh`, `fr`, `ja`, `ru`, and `vi`; corrupted question-mark strings were removed from newly added credential locale entries.

## Verification

Passed:

- `bun test src/features/keys/lib/credentials.test.js` from `web/default`
- `bun run typecheck` from `web/default`
- `node --test src/helpers/branding.test.js src/helpers/headerNavModules.test.js src/helpers/customPageContent.test.js src/helpers/tokenCredential.test.js` from `web/classic`
- `node --max-old-space-size=8192 .\node_modules\vite\bin\vite.js build` from `web/classic`
- `PATH=C:\Users\dunliang.h\.cache\codex-runtimes\codex-primary-runtime\dependencies\node\bin;%PATH%; bun run build` from `web/default`
- `git diff --check -- web/classic/src web/default/src`
- Default credential locale key check for `en`, `zh`, `fr`, `ja`, `ru`, and `vi`
- Default credential locale corrupted-string scan for `fr`, `ja`, `ru`, and `vi`
- WeChat endpoint/marker scan across backend and both frontend trees
- Focused backend invariant test:

```powershell
go test ./controller ./model ./middleware ./relay/common ./service -run 'TestRequestPayWechatMode|TestWeChatTopUpNotify|TestGetWalletPayStatus|TestSubscriptionRequestWechatMode|TestGetSubscriptionPayStatus|TestSubscriptionWeChatNotify|TestTokenAuth|TestAddTokenCredential|TestGetTokenPassword|TestGetLogInputPayload|TestImageTask|TestApplyParamOverrideWithRelayInfo|TestBuildWeChatOrderQueryRequest|TestMapWeChatTradeStateToLocalAction' -count=1
```

Code review:

- High-effort spec review passed.
- High-effort code review found two classic token-table issues; both were fixed.
- High-effort re-review approved the fixed frontend migration with only low residual notes, which were also cleaned where relevant.

## Full Suite Status

`go test ./...` currently fails. These failures were observed as upstream-baseline issues during the sync validation, and the final fresh run still fails outside the preserved local payment/token/raw-input/frontend contract:

- `controller`
  - `TestListModelsTokenLimitIncludesTieredBillingModel`
- `relay/channel/claude`
  - `TestRequestOpenAI2ClaudeMessage_IgnoresUnsupportedFileContent`
  - `TestRequestOpenAI2ClaudeMessage_SupportsPDFFileContent`
  - `TestRequestOpenAI2ClaudeMessage_ConvertsTextFileContentToText`
- `relay/helper`
  - `TestStreamScannerHandler_StreamStatus_PreInitialized`
- `service`
  - `TestObserveChannelAffinityUsageCacheByRelayFormat_MixedMode`

An earlier upstream-baseline reproduction also included `TestObserveChannelAffinityUsageCacheByRelayFormat_UnsupportedModeKeepsEmpty`; it did not reproduce in the final fresh run.

Focused tests for the locally replayed invariants pass.

## Remaining Risks

- No browser smoke test was performed for classic/default UI flows.
- No live WeChat payment transaction was performed.
- Full `go test ./...` is not green because of the upstream-baseline failures listed above.
- Build artifacts from verification remain ignored under `web/classic/dist/`, `web/default/dist/`, `web/classic/node_modules/`, and `web/default/node_modules/`; they are not staged.
