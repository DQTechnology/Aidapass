# Image Task Query Design

## Goal

Add a server-side image task query interface for asynchronously-submitted upstream image generation tasks without moving image generation onto the existing local task billing and polling framework.

The immediate target is the current `POST /v1/images/generations` path when an upstream OpenAI-compatible provider returns a submitted task payload such as:

```json
{
  "code": 200,
  "data": [
    {
      "status": "submitted",
      "task_id": "task_xxx"
    }
  ]
}
```

The new capability should let clients query the task through new-api instead of calling the upstream provider directly.

## Non-Goals

- Do not move image generation billing to a separate completion-time settlement flow.
- Do not integrate image task querying into the existing `model.Task` polling loop.
- Do not introduce a generic cross-domain `/api/v1/tasks/{task_id}` contract in this change.
- Do not change the externally returned task ID; use the upstream task ID as-is.

## Decision

Implement a lightweight image-task index plus a dedicated query endpoint:

- Submission stays on `POST /v1/images/generations`.
- Billing remains fully completed during submission.
- When the upstream response contains an async image task ID, new-api stores a local lookup record keyed by the upstream task ID.
- Clients query `GET /v1/images/tasks/:task_id`.
- The query handler uses the stored channel context to call the upstream task-status endpoint and returns a normalized response.

This is intentionally narrower than the existing video task framework.

## Why This Approach

### Rejected: client queries upstream directly

This exposes upstream protocol differences, leaks routing details, and breaks the gateway abstraction. It also does not work well when the original submission was routed through channel selection logic the client cannot reconstruct.

### Rejected: reuse `model.Task`

The existing `model.Task` flow is tightly coupled to local task submission, polling, and converter behavior used by video-like workflows. Reusing it for image tasks would create unnecessary coupling with the current polling loop and expand the change surface far beyond the goal.

### Selected: lightweight lookup table

The server only needs enough state to answer a later status query:

- which user owns the task
- which channel submitted it
- which upstream task ID to query
- what the last known state was

That keeps the implementation bounded and avoids billing regressions.

## API Design

### Submit

No new submit endpoint is introduced.

Existing behavior remains:

- `POST /v1/images/generations`

Additional behavior:

- if the upstream returns a task-based async response, store a local image-task index record keyed by the upstream `task_id`

### Query

Add:

- `GET /v1/images/tasks/:task_id`

Authentication:

- use relay-style auth, not admin-only API auth
- recommended: `TokenOrUserAuth` if console users should be able to query directly
- minimum acceptable: `TokenAuth` if only API clients need it

Authorization:

- task lookup must be scoped by authenticated user ID
- a user must not be able to query another user's task even if they know the upstream task ID

## Response Contract

Normalize the response instead of forwarding arbitrary upstream bodies unchanged.

Recommended shape:

```json
{
  "task_id": "task_xxx",
  "status": "submitted",
  "progress": null,
  "data": null,
  "error": null
}
```

Status vocabulary:

- `submitted`
- `processing`
- `succeeded`
- `failed`

Rules:

- while unfinished, `data` is `null`
- on success, `data` contains the normalized image result payload
- on failure, `error` contains normalized failure details
- optional provider-specific raw payload may be stored internally, but should not be required by clients

## Data Model

Add a new lightweight table rather than reusing `tasks`.

Suggested table: `image_tasks`

Suggested fields:

- `id`
- `created_at`
- `updated_at`
- `task_id`
- `user_id`
- `channel_id`
- `channel_type`
- `platform`
- `model`
- `status`
- `progress`
- `request_body`
- `response_body`
- `fail_reason`

Notes:

- `task_id` stores the upstream task ID directly
- `channel_id` is required so query can reuse the original channel
- `channel_type` or `platform` should be stored to route provider-specific status parsing
- `response_body` is useful as a cache/debug snapshot, not the primary source of truth

## Submission Flow Changes

Current image submission remains in the relay image path.

Additional logic on successful image submit:

1. Inspect upstream response body.
2. Detect whether it is an async task submission response.
3. If no async task ID exists, do nothing.
4. If async task ID exists, insert or upsert an `image_tasks` record.

Important constraint:

- billing must remain exactly where it is today
- task-index creation is metadata persistence only and must not affect billing success/failure paths

## Query Flow

`GET /v1/images/tasks/:task_id` should work as follows:

1. Read authenticated user ID from context.
2. Query local `image_tasks` by `user_id + task_id`.
3. If not found, return not found.
4. Load the original channel by `channel_id`.
5. Use stored channel configuration to call the upstream image task query API.
6. Normalize the upstream result into the image-task response contract.
7. Update cached local status fields if the upstream state has changed.
8. Return the normalized response.

Important constraint:

- do not re-run `Distribute`
- do not select a different channel
- do not require the client to provide model, channel, or provider metadata again

## Provider Handling

The first supported query path should target the provider family currently returning async image tasks for the configured OpenAI channel path.

Provider query behavior should be encapsulated behind a small service/helper layer so future providers can be added without reshaping the endpoint contract.

Recommended structure:

- one generic controller handler
- one image-task query service
- one or more provider-specific query adapters/parsers

## Error Handling

User-visible outcomes:

- local task not found -> 404
- task exists but channel no longer exists -> 502 or 500 with a stable error code
- upstream temporarily unavailable -> 502
- upstream returns terminal failure -> 200 with `status = failed` and populated `error`, unless the provider response itself is malformed

Internal handling:

- preserve the latest known upstream error message in local storage
- do not delete task index records on failure

## Security

- task lookup must always be user-scoped
- do not allow querying by task ID without auth
- do not expose channel key, channel ID, raw provider auth data, or full provider-specific internals in the public response

## Backward Compatibility

- existing synchronous image responses remain unchanged
- existing async upstream submit payloads remain unchanged on submit
- new query endpoint is additive

## Minimal File-Level Impact

Expected implementation surface:

- router: add `GET /v1/images/tasks/:task_id`
- controller: add image task query handler
- model: add lightweight `image_tasks` persistence model
- relay OpenAI image response path: detect async task submit response and persist lookup metadata
- service: add upstream image task query orchestration and normalization

Avoid in this change:

- modifying the existing video task API behavior
- routing image tasks through `controller.RelayTask`
- plugging image tasks into `service.TaskPollingLoop`

## Testing Strategy

### Unit tests

- detect async image submit response and extract task ID
- image task lookup rejects wrong user
- query normalization maps upstream statuses into the chosen vocabulary

### Integration tests

- submit async image generation response -> local image task record created
- query existing task -> upstream queried using original channel
- query missing task -> 404
- query completed task -> normalized success payload returned

### Regression checks

- synchronous image generation path still returns original image response
- billing path for `POST /v1/images/generations` remains unchanged

## Risks

### Risk: provider response shape instability

Because async image submission is currently surfacing through a loosely-typed OpenAI-compatible image path, response detection must be conservative. False positives could cause incorrect local indexing.

Mitigation:

- only treat a response as async when a task-like payload is unambiguous
- keep detection/provider parsing in a narrow helper with tests

### Risk: channel drift after submit

If the original channel is deleted or disabled, later queries may fail.

Mitigation:

- store enough metadata to explain the failure clearly
- keep lookup bound to the original channel rather than silently rerouting

## Open Questions Resolved

- Public task ID format: use upstream task ID directly
- Billing model: no change; billing remains on submit
- Query route family: use image-specific route, not generic task route

## Recommendation

Proceed with the lightweight image-task index plus `GET /v1/images/tasks/:task_id`.

This delivers the required proxy-query behavior with the smallest safe change surface and avoids prematurely coupling image tasks to the existing local task framework.
