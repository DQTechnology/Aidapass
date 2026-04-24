# Image Task Query Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add `GET /v1/images/tasks/:task_id` backed by a lightweight local image-task index so clients can query upstream async image task state through new-api.

**Architecture:** Keep image submit billing unchanged on `POST /v1/images/generations`. Detect async submit responses on the existing image relay path, persist a lightweight lookup record keyed by upstream `task_id`, then use that lookup record to resolve the original channel and query upstream status on demand.

**Tech Stack:** Go, Gin, GORM, existing relay/controller/service/model layers, Go testing package with testify where already used.

---

### Task 1: Add Lightweight Image Task Persistence

**Files:**
- Create: `model/image_task.go`
- Modify: `model/main.go`
- Test: `model/image_task_test.go`

- [ ] Add failing model tests for insert, user-scoped lookup, and update paths.
- [ ] Run the model tests and confirm they fail because `ImageTask` does not exist.
- [ ] Implement the `ImageTask` model plus minimal CRUD helpers.
- [ ] Register `ImageTask` in database migration.
- [ ] Run the model tests and confirm they pass.

### Task 2: Detect Async Image Submit Responses And Persist Lookup Records

**Files:**
- Modify: `relay/channel/openai/relay-openai.go`
- Create: `service/image_task_submit.go`
- Test: `service/image_task_submit_test.go`

- [ ] Add failing tests for async image submit detection and no-op behavior for normal image responses.
- [ ] Run the submit-detection tests and confirm they fail.
- [ ] Implement response parsing plus lightweight image-task upsert on async submit responses.
- [ ] Keep response passthrough and billing behavior unchanged.
- [ ] Run the submit-detection tests and confirm they pass.

### Task 3: Add Upstream Image Task Query Service

**Files:**
- Create: `service/image_task_query.go`
- Test: `service/image_task_query_test.go`

- [ ] Add failing tests for user-scoped lookup, missing task, upstream request construction, and normalized status mapping.
- [ ] Run the service tests and confirm they fail.
- [ ] Implement query orchestration using stored channel metadata and upstream `GET /api/v1/tasks/{task_id}`.
- [ ] Persist latest known status and response snapshot when upstream replies successfully.
- [ ] Run the service tests and confirm they pass.

### Task 4: Expose `GET /v1/images/tasks/:task_id`

**Files:**
- Modify: `router/relay-router.go`
- Create: `controller/image_task.go`
- Test: `controller/image_task_test.go`

- [ ] Add failing handler/router tests for authenticated query success, 404 lookup, and upstream error propagation.
- [ ] Run the controller tests and confirm they fail.
- [ ] Implement the controller and register the new route.
- [ ] Use relay-style auth and avoid channel redistribution in the query path.
- [ ] Run the controller tests and confirm they pass.

### Task 5: Regression Verification

**Files:**
- Modify: `docs/openapi/relay.json` if the project currently maintains this spec manually for changed routes
- Test: existing targeted image-related tests plus newly added tests

- [ ] Run targeted tests for new model, service, and controller coverage.
- [ ] Run focused regression tests for existing image relay behavior if available.
- [ ] Summarize any remaining gaps, especially if upstream task-query mocking cannot cover all providers.
