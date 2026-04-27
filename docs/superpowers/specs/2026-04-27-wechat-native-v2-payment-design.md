# WeChat Native Pay V2 Design

## Goal

Add WeChat Pay API v2 Native payment support for both wallet top-up and subscription purchase while reusing the existing payment settings surface and the current local order lifecycle.

The change should let the project run in either:

- `epay` mode using the current third-party gateway flow
- `wechat_native_v2` mode using direct WeChat unified order requests

The target user flows are:

- wallet top-up from the existing console recharge page
- subscription purchase from the existing subscription purchase modal

## Non-Goals

- Do not implement WeChat Pay API v3 in this change.
- Do not implement JSAPI, H5, app payment, refunds, or close-order support.
- Do not add multi-merchant or multi-AppID routing.
- Do not replace or remove the current epay capability.
- Do not redesign the payment settings UI into a new standalone WeChat page.
- Do not add active upstream order-query fallback in the first iteration.

## Decision

Implement WeChat Pay API v2 Native as a second provider mode behind the existing payment entrypoints and settings page.

Key decisions:

- Keep the current payment settings tab and extend it with `PaymentProviderMode` and `WeChatAppID`.
- Reuse existing configuration fields in WeChat mode:
  - `PayAddress` -> WeChat unified order URL
  - `EpayId` -> `mch_id`
  - `EpayKey` -> API v2 key
- Keep existing user-facing entrypoints:
  - wallet top-up: `POST /api/user/pay`
  - subscription purchase: `POST /api/subscription/epay/pay`
- Add provider-mode dispatch in the backend so those handlers can call either epay or WeChat Native v2.
- Return `code_url` for WeChat Native and render the QR code on the frontend.
- Add WeChat-specific notify routes instead of reusing the existing epay callback routes.
- Use `product_id = trade_no` for both wallet top-up and subscription purchase.
- Use a fixed 30-minute QR-code validity window in phase 1.
- Treat transport-layer unified-order uncertainty as `pending`, not `failed`.

## Why This Approach

### Rejected: replace epay with WeChat directly

This would create the smallest apparent config surface but would break an existing supported payment path, widen regression risk, and make future compatibility work harder if epay still needs to be supported.

### Rejected: add a fully separate WeChat payment subsystem

This keeps boundaries cleaner on paper, but it duplicates controller entrypoints, settings flow, and frontend payment branching. That is more code and more UI churn than the goal requires.

### Selected: provider-mode dispatch behind existing surfaces

This preserves the current admin workflow and the current wallet/subscription purchase entrypoints while containing change mostly to:

- configuration read/write
- payment initiation dispatch
- WeChat XML request/notify handling
- QR-code modal presentation

That is the lowest-risk path that still leaves epay intact.

## External Constraints

WeChat Pay API v2 Native uses:

- unified order
- `trade_type=NATIVE`
- XML request/response payloads
- signed notify callbacks
- `code_url` as the payment payload for QR-code rendering

Per the official WeChat Pay API v2 unified-order documentation, Native payment does not require merchant API certificates for this flow and returns `code_url` for QR payment.

Reference:

- [WeChat Pay API v2 Unified Order](https://pay.wechatpay.cn/doc/v2/merchant/4011935214)

## Configuration Design

### New options

Add two option keys:

- `PaymentProviderMode`
  - allowed values: `epay`, `wechat_native_v2`
  - default: `epay`
- `WeChatAppID`

### Reused options in WeChat mode

- `PayAddress`
  - recommended default: `https://api.mch.weixin.qq.com/pay/unifiedorder`
- `EpayId`
  - interpreted as `mch_id`
- `EpayKey`
  - interpreted as API v2 key

### Option handling

Extend existing option initialization and update wiring in [model/option.go](/D:/Code/Project/new-api/model/option.go:76) and [model/option.go](/D:/Code/Project/new-api/model/option.go:354).

No schema migration is required because options are stored in the existing key/value option store.

### Product and expiry contract

To keep phase 1 small and consistent:

- `product_id` is always equal to the local `trade_no`
- QR-code validity is fixed at 30 minutes
- the canonical local expiry timestamp is `create_time + 30 minutes`
- the unified-order `time_expire` field must be generated from that canonical local expiry timestamp
- API response `expire_at` and status derivation for `expired` must use the same canonical expiry timestamp

This keeps a single expiry contract without introducing new payment-specific configuration in phase 1.

## Admin UI Design

Keep the current payment settings tab [web/src/pages/Setting/Payment/SettingsPaymentGateway.jsx](/D:/Code/Project/new-api/web/src/pages/Setting/Payment/SettingsPaymentGateway.jsx:1).

Add:

- `PaymentProviderMode` select
  - `Epay`
  - `WeChat Direct v2 Native`
- `WeChatAppID` input

Keep the existing fields visible so the same form continues to work in both modes.

Field interpretation by mode should be documented inline in the UI, but no new settings page or tab should be introduced.

## Backend Module Design

### Controller entrypoints

Keep existing routes:

- `POST /api/user/pay`
- `POST /api/subscription/epay/pay`

These handlers become dispatch entrypoints:

- `epay` mode -> existing epay flow
- `wechat_native_v2` mode -> new WeChat Native flow

### New notify routes

Add:

- `POST /api/user/wechat/notify`
- `POST /api/subscription/wechat/notify`

Separate routes are preferred because:

- WeChat uses XML instead of form/query payloads
- signature verification differs from epay
- logging and failure semantics are easier to keep explicit

### Service layer

Add a new service file, for example:

- `service/wechatpay_v2.go`

Responsibilities:

- build unified-order payload
- sign request parameters
- post XML to WeChat
- parse unified-order XML response
- parse and verify notify XML payload

Use the standard library plus already-present project dependencies. Do not add a new package dependency for this first iteration.

Recommended standard-library usage:

- `net/http`
- `encoding/xml`
- `crypto/md5`
- `sort`
- `strings`

### Order lifecycle reuse

Reuse existing models and completion flows:

- wallet top-up order: [model.TopUp](/D:/Code/Project/new-api/model/topup.go:12)
- subscription payment order: [model.SubscriptionOrder](/D:/Code/Project/new-api/model/subscription.go:184)
- subscription completion: [CompleteSubscriptionOrder](/D:/Code/Project/new-api/model/subscription.go:498)
- order mutex: [LockOrder/UnlockOrder](/D:/Code/Project/new-api/controller/topup.go:270)

Both wallet and subscription flows should create the local pending order before calling WeChat unified order.

## API Design

### Wallet payment request

Keep:

- `POST /api/user/pay`

Request shape remains:

```json
{
  "amount": 100,
  "payment_method": "wxpay"
}
```

Behavior by provider mode:

- `epay`: existing response contract remains unchanged
- `wechat_native_v2`: return QR-code payload data

Recommended success response in WeChat mode:

```json
{
  "message": "success",
  "data": {
    "provider": "wechat_native_v2",
    "display_mode": "qr_code",
    "trade_no": "USR1NOWX123",
    "payment_method": "wxpay",
    "code_url": "weixin://wxpay/bizpayurl?pr=sampletoken",
    "total_fee": 100,
    "expire_at": 1770000000,
    "poll_interval_seconds": 3
  }
}
```

`expire_at` must equal the canonical expiry timestamp used to build unified-order `time_expire`.

### Subscription payment request

Keep:

- `POST /api/subscription/epay/pay`

Request shape remains:

```json
{
  "plan_id": 1,
  "payment_method": "wxpay"
}
```

Behavior by provider mode:

- `epay`: existing response contract remains unchanged
- `wechat_native_v2`: return the same QR-code response shape as wallet top-up

### Status query endpoints

Add:

- `GET /api/user/pay/status?trade_no=...`
- `GET /api/subscription/pay/status?trade_no=...`

Authentication and authorization:

- both endpoints must require authenticated user context
- wallet status lookup must be scoped by `user_id + trade_no`
- subscription status lookup must be scoped by `user_id + trade_no`

Recommended response:

```json
{
  "success": true,
  "data": {
    "trade_no": "USR1NOWX123",
    "status": "pending",
    "payment_method": "wxpay",
    "complete_time": 0
  }
}
```

Supported status vocabulary:

- `pending`
- `success`
- `failed`
- `expired`

These status endpoints are additive and are required because Native QR payment has no reliable browser-return flow.

`expired` must be derived from the same canonical expiry timestamp used for unified-order `time_expire` and API `expire_at`.

## Frontend Design

### QR-code presentation

Do not create a standalone payment page.

Add one shared modal component, for example:

- `web/src/components/topup/modals/WeChatPayQRCodeModal.jsx`

Responsibilities:

- render QR code from `code_url`
- show order number and expiry
- poll local payment status endpoints
- close on success, failure, or expiry
- trigger existing wallet or subscription refresh callbacks

Use the existing `qrcode.react` dependency already present in the project.

### Wallet flow

Current wallet top-up is initiated in [web/src/components/topup/index.jsx](/D:/Code/Project/new-api/web/src/components/topup/index.jsx:235).

New behavior:

- if `/api/user/pay` returns the existing epay structure, keep form-submit behavior
- if it returns `display_mode=qr_code`, open the shared QR modal instead

### Subscription flow

Current subscription epay purchase is initiated in [web/src/components/topup/SubscriptionPlansCard.jsx](/D:/Code/Project/new-api/web/src/components/topup/SubscriptionPlansCard.jsx:171).

New behavior:

- if `/api/subscription/epay/pay` returns the existing epay structure, keep form-submit behavior
- if it returns `display_mode=qr_code`, open the shared QR modal instead

### Payment-method exposure

In `wechat_native_v2` mode, the backend should only expose `wxpay` from `pay_methods`.

This avoids showing methods such as `alipay` in the wallet or subscription UI when the active provider only supports WeChat direct payment.

## Unified Order Flow

### Wallet top-up

1. Validate provider mode and required WeChat config.
2. Validate amount and payment method.
3. Create local `TopUp` order with `status = pending`.
4. Build unified-order request with:
   - `appid`
   - `mch_id`
   - `nonce_str`
   - `body`
   - `out_trade_no`
   - `product_id`
   - `total_fee`
   - `spbill_create_ip`
   - `notify_url`
   - `time_expire`
   - `trade_type=NATIVE`
5. Sign request with API v2 key.
6. POST XML to WeChat.
7. Parse response and extract `code_url`.
8. Return QR-code payload to the frontend.

Field rules:

- `product_id = trade_no`
- `time_expire = create_time + 30 minutes`, formatted per WeChat API v2 requirements

### Subscription purchase

Follow the same pattern, but create `SubscriptionOrder` first and use the subscription notify URL.

Subscription uses the same rules:

- `product_id = trade_no`
- `time_expire = create_time + 30 minutes`

## Notify Flow

### Common processing

For both wallet and subscription notify handlers:

1. Read raw XML body.
2. Parse XML into a notify struct.
3. Validate:
   - `return_code == SUCCESS`
   - `result_code == SUCCESS`
   - signature is valid
   - `appid` matches configured `WeChatAppID`
   - `mch_id` matches configured merchant ID
   - `out_trade_no` exists
4. Lock the order by `trade_no`.
5. Load the local pending order.
6. Verify the paid amount matches the local expected amount.
7. Complete the order idempotently.
8. Return WeChat XML success response.

### Wallet completion

- require `payment_method == wxpay`
- require `status == pending`
- update local order to `success`
- call `IncreaseUserQuota`
- record top-up log

### Subscription completion

- require `payment_method == wxpay`
- require `status == pending`
- call `CompleteSubscriptionOrder`

### Notify response XML

Success:

```xml
<xml>
  <return_code><![CDATA[SUCCESS]]></return_code>
  <return_msg><![CDATA[OK]]></return_msg>
</xml>
```

Failure:

```xml
<xml>
  <return_code><![CDATA[FAIL]]></return_code>
  <return_msg><![CDATA[signature error]]></return_msg>
</xml>
```

## Signature and Amount Handling

### Signature

Implement the standard API v2 signing flow:

- remove empty values
- exclude the `sign` field itself
- sort keys lexicographically
- join as query-style `k=v`
- append `&key=API_V2_KEY`
- MD5 hash
- uppercase hex output

Use the same logic for request signing and notify signature verification.

### Amount

Compare amounts in integer fen, not `float64` directly.

Use decimal-safe conversion from the local money amount into integer fen before comparing with WeChat `total_fee`.

This avoids false mismatches caused by floating-point rounding.

## Error Handling

### Configuration errors

If WeChat mode is active and any required field is missing:

- `PaymentProviderMode`
- `WeChatAppID`
- `PayAddress`
- `EpayId`
- `EpayKey`

then the pay request should fail before any upstream call.

### Unified-order failure

If WeChat unified order fails:

- explicit upstream business failure may mark the local order as `failed`
- transport-layer uncertainty such as timeout, EOF, connection reset, or ambiguous upstream acceptance must keep the local order as `pending`
- ambiguous results must return a stable user-facing error that includes the local `trade_no` so the client can continue polling local order status
- do not collapse unknown upstream outcome into a terminal local failure

### Notify validation failure

If signature, amount, merchant, or app validation fails:

- do not credit quota
- do not create subscription
- respond with XML failure

### Duplicate notify

Notify handling must be idempotent:

- use the existing order lock
- if the local order is already `success`, respond with XML success

### Transport uncertainty after local order creation

If the local order is already created but unified-order transport fails with an ambiguous outcome:

- keep local status as `pending`
- return the `trade_no` to the caller
- allow the caller to continue polling local status
- let later WeChat notify complete the order if the upstream request was actually accepted

### Expiry and cancellation

The QR modal should stop polling when `expire_at` is reached.

The local status endpoint should derive `expired` from the same canonical expiry timestamp defined as `create_time + 30 minutes` if the order is still pending.

### Notify delay

If notify arrives after the user closes the modal:

- local completion should still succeed
- later UI refresh should show the updated balance or subscription state

## Security

- Verify notify signature before any business-side completion.
- Validate `appid`, `mch_id`, `out_trade_no`, and `total_fee`.
- Do not trust client-provided amounts after order creation.
- Do not expose raw API key or sensitive provider payloads to the frontend.

## Minimal File-Level Impact

Expected implementation surface:

- `model/option.go`
- `setting/operation_setting/payment_setting_old.go` or the appropriate payment config holder
- `controller/topup.go`
- `controller/subscription_payment_epay.go`
- `controller/payment_webhook_availability.go`
- `router/api-router.go`
- new `service/wechatpay_v2.go`
- new QR-code modal in `web/src/components/topup/modals/`
- wallet top-up frontend in `web/src/components/topup/index.jsx`
- subscription purchase frontend in `web/src/components/topup/SubscriptionPlansCard.jsx`
- admin payment settings UI in `web/src/pages/Setting/Payment/SettingsPaymentGateway.jsx`

Avoid in this change:

- renaming old epay routes
- creating a new admin settings page

## Testing Strategy

### Unit tests

- WeChat request signing
- notify signature verification
- XML request and response parsing
- amount-to-fen conversion
- provider-mode dispatch
- `product_id = trade_no` request construction
- `time_expire` generation from local canonical expiry timestamp

### Controller tests

- wallet pay request returns QR payload in WeChat mode
- subscription pay request returns QR payload in WeChat mode
- status endpoint returns pending, success, failed, and expired correctly
- notify handler rejects invalid signature
- notify handler is idempotent under repeated callback
- ambiguous unified-order transport failure keeps local order as `pending`

### Integration-style tests

- wallet notify completes quota credit
- subscription notify completes subscription order
- WeChat mode filters `pay_methods` to `wxpay`

### Manual checks

- admin can save WeChat mode plus AppID
- wallet top-up shows QR code and auto-refreshes after payment
- subscription purchase shows QR code and refreshes subscription state after payment
- QR expiry path shows a recoverable retry message
- unified-order timeout returns a `trade_no` and the later notify can still complete the order

## Implementation Sequence

1. Add `PaymentProviderMode` and `WeChatAppID` options plus admin UI fields.
2. Add WeChat provider-mode dispatch in payment initiation handlers.
3. Implement WeChat API v2 unified-order service and notify verification.
4. Add wallet notify and wallet status endpoints.
5. Add subscription notify and subscription status endpoints.
6. Add shared QR-code modal and connect wallet flow.
7. Connect subscription flow to the shared QR-code modal.
8. Add focused tests for signing, notify idempotency, and provider-mode branching.

## Open Naming Debt

The route and handler names still contain `epay` in places where the logic will become provider-dispatched. That naming mismatch is acceptable in this change because preserving current entrypoints minimizes risk. A later cleanup may rename these surfaces once the new behavior is stable.
