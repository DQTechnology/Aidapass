# WeChat Native Pay V2 Order Query Fallback Design

## Goal

Add a server-side WeChat order-query fallback for the existing WeChat Pay API v2 Native flow, so wallet top-up and subscription purchase can still converge to the correct local order state when WeChat notify callbacks are delayed or missing.

The user-facing behavior should remain:

- frontend continues polling the existing local status endpoints
- backend may query WeChat on demand behind those endpoints
- successful payments should complete the existing local order flow immediately

## Non-Goals

- Do not remove the existing WeChat notify callback flow.
- Do not replace the current local status endpoints with a direct frontend-to-WeChat query.
- Do not add a new public query-order API in this change.
- Do not introduce a new local order status such as `unknown`.
- Do not add a background reconciliation worker in this change.
- Do not change the existing unified-order request contract, provider mode model, or QR modal flow.

## Decision

Keep the existing callback-driven flow as the primary path, and add an on-demand query-order fallback inside the local status endpoints.

Key decisions:

- Frontend continues polling:
  - `GET /api/user/pay/status`
  - `GET /api/subscription/pay/status`
- For WeChat Native v2 orders in local `pending` state:
  - do not query WeChat before the order has been pending for `10 seconds`
  - after `10 seconds`, allow at most one upstream query every `5 seconds`
- If upstream query confirms payment success, complete the local order immediately by reusing the same business completion path as notify handling.
- Keep existing local order statuses:
  - `pending`
  - `success`
  - `failed`
  - `expired`
- Add a persisted query throttle timestamp on both wallet and subscription order rows:
  - `provider_query_time`
- Do not add a new external admin/manual query endpoint in this phase.

## Why This Approach

### Rejected: query WeChat on every frontend poll

The frontend already polls every few seconds. Querying WeChat on every poll would produce unnecessary upstream load and make the fallback path behave like the primary payment confirmation path.

### Rejected: remove callback handling and rely only on active query

The callback is still the lowest-latency confirmation path and already drives the current completion logic. Removing it would increase time-to-confirm and widen operational risk.

### Rejected: add a new intermediate local status for "paid but not fulfilled"

That would introduce more state transitions, more UI branching, and a second fulfillment path. The current system already has idempotent completion logic; the better design is to reuse it.

### Selected: callback first, query fallback through existing status endpoints

This keeps the current frontend contract, requires no new public API surface, and limits the new behavior to orders that remain `pending` long enough to suggest callback loss or delay.

## Existing Context

The current WeChat Native v2 implementation already provides:

- unified-order request building and signing
- WeChat notify routes for wallet and subscription
- local status endpoints for wallet and subscription
- shared QR modal and frontend polling
- idempotent local completion logic for wallet quota credit and subscription activation

This design adds only the missing "upstream order confirmation fallback" layer.

## Trigger Rules

The fallback applies only when all of the following are true:

- the order is identified as `wechat_native_v2`
- local status is `pending`
- local order is not already expired

For matching orders:

1. If `now - create_time < 10 seconds`, return local `pending` without querying WeChat.
2. If `now - create_time >= 10 seconds` and `now - provider_query_time < 5 seconds`, return local `pending` without querying WeChat.
3. If `now - create_time >= 10 seconds` and the query cooldown has elapsed, perform exactly one upstream order query attempt.

This logic applies identically to:

- wallet top-up status endpoint
- subscription payment status endpoint

## Data Model Changes

Add one persisted throttle field to each payment-order table:

- `top_ups.provider_query_time BIGINT NOT NULL DEFAULT 0`
- `subscription_orders.provider_query_time BIGINT NOT NULL DEFAULT 0`

Purpose:

- coordinate query cooldown across concurrent requests
- persist query timing across process restarts
- avoid hiding operational throttling state inside JSON payloads

No additional JSON keys are required in `provider_payload`.

## API Surface

### Public APIs

Keep the current public APIs unchanged:

- `GET /api/user/pay/status?trade_no=...`
- `GET /api/subscription/pay/status?trade_no=...`

These endpoints remain the only frontend polling targets.

### Internal Service

Add an internal WeChat v2 order-query service module, for example:

- `service/wechatpay_v2_orderquery.go`

Responsibilities:

- build `orderquery` XML request
- sign request with API v2 key
- post to WeChat order-query gateway
- parse XML response
- verify response signature
- normalize upstream order result for controller use

The upstream gateway should be:

- `https://api.mch.weixin.qq.com/pay/orderquery`

The request should use:

- `appid`
- `mch_id`
- `out_trade_no`
- `nonce_str`
- `sign`

No merchant certificate is required for this query path.

## Controller Flow

The recommended design is:

- keep status endpoints as the orchestration surface
- keep upstream protocol code in `service`
- keep local order mutation and fulfillment orchestration in controller/model layers

### Wallet status flow

1. Load local order by `user_id + trade_no`.
2. If not a WeChat Native v2 order, keep current behavior.
3. If local status is not `pending`, return local status.
4. If local order is expired by canonical expiry time, return `expired`.
5. If order age is below `10 seconds`, return local `pending`.
6. Attempt a short transaction to update `provider_query_time = now` only when:
   - order is still `pending`
   - not expired
   - cooldown has elapsed
7. After that transaction commits, query WeChat without holding the local order lock.
8. Re-lock the order by `trade_no`, re-read local state, and reconcile:
   - if already completed by notify, return the latest local state
   - otherwise, apply upstream result mapping

### Subscription status flow

Use the same shape as wallet status flow, but operate on:

- subscription order table
- subscription completion path

## Upstream Result Mapping

Map WeChat query results into local actions as follows.

### Payment success

When WeChat returns a successful paid order, such as:

- `return_code = SUCCESS`
- `result_code = SUCCESS`
- `trade_state = SUCCESS`

then:

- verify amount matches local expected amount
- complete the local order immediately
- reuse the same local business completion path already used by notify handling

For wallet:

- mark top-up success
- add quota
- preserve idempotency

For subscription:

- mark subscription order success
- activate subscription
- preserve idempotency

### Still unpaid or user paying

When WeChat returns:

- `NOTPAY`
- `USERPAYING`

then keep local status as `pending`.

### Closed, revoked, or explicit pay failure

When WeChat returns:

- `CLOSED`
- `REVOKED`
- `PAYERROR`

then mark local order as `failed`.

### Unknown transport or invalid query result

When upstream query fails due to:

- timeout
- connection reset
- parse failure
- signature verification failure
- non-success `return_code` / `result_code` that cannot prove payment success

then keep local order as `pending`.

## Concurrency and Idempotency

The design must avoid double fulfillment when both callback and active query race.

Rules:

- Do not hold the per-order lock while calling WeChat.
- Use a short DB transaction to claim query eligibility by updating `provider_query_time`.
- After the upstream query returns, reacquire the existing per-order lock:
  - `LockOrder(tradeNo)`
  - `UnlockOrder(tradeNo)`
- Re-read the latest local order before applying any state mutation.
- If notify already completed the order, do nothing except return the current state.
- All success completion paths must continue using the existing idempotent business logic.

This preserves compatibility with:

- notify arriving first
- query arriving first
- duplicate frontend status polls
- multiple app instances handling the same order

## Expiry Contract

This fallback does not change the existing expiry source of truth.

Continue using the canonical expiry logic already in place:

- local expiry = `create_time + 30 minutes`
- status endpoints derive `expired` from that timestamp
- active query fallback does not extend or reset expiry

If an order is locally expired before query execution, return `expired` directly instead of querying WeChat.

## Logging

Add explicit logs around active query fallback:

- query skipped because order age < 10s
- query skipped because cooldown < 5s
- query started
- query result mapped to `pending`
- query result mapped to `failed`
- query result confirmed `success` and local completion started
- query completion no-op because callback already completed order

These logs should include:

- `trade_no`
- payment type (`wallet` or `subscription`)
- local status before query
- upstream `trade_state` when present

## Testing Strategy

Add focused tests in three groups.

### Service tests

- order-query request XML contains expected fields
- request signing is correct
- response XML parsing is correct
- response signature verification is correct
- upstream trade-state mapping is correct

### Controller tests

- pending order younger than 10 seconds does not query WeChat
- pending order older than 10 seconds can query WeChat
- repeated polls within 5-second cooldown do not re-query
- wallet query success completes top-up
- subscription query success completes subscription order
- `NOTPAY` / `USERPAYING` remain `pending`
- `CLOSED` / `REVOKED` / `PAYERROR` become `failed`
- locally expired order returns `expired` without upstream query

### Concurrency and idempotency tests

- notify wins, query arrives later
- query wins, notify arrives later
- two status polls race and only one upstream query is allowed through cooldown claim
- upstream query timeout leaves local status `pending`

## Rollout Notes

Operationally, this feature depends on the same configuration already required for WeChat Native v2:

- `PaymentProviderMode = wechat_native_v2`
- `WeChatAppID`
- `PayAddress`
- `EpayId`
- `EpayKey`
- `wxpay` enabled in pay methods

No frontend API changes are required.

## Manual Verification Checklist

1. Configure WeChat Native v2 mode normally.
2. Create a wallet QR payment and do not deliver callback immediately.
3. Poll wallet status:
   - before 10 seconds: still local `pending`, no upstream query
   - after 10 seconds: upstream query begins, respecting 5-second cooldown
4. Complete payment upstream and verify wallet order becomes `success`.
5. Repeat the same scenario for subscription purchase.
6. Verify duplicate callback after active-query completion remains idempotent.
7. Verify expired QR orders return `expired` without being revived by fallback logic.

## Scope Boundary

This spec is intentionally limited to "active order query fallback behind existing status endpoints."

Future work, if needed, should be separate specs:

- admin/manual query-order API
- periodic reconciliation worker
- refund and close-order support
- callback hardening and metrics dashboards
