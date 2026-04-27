# Sync Upstream Main Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Rebase the internal `master` customization set onto `upstream/main` without touching the user's dirty working tree.

**Architecture:** Treat GitHub `QuantumNous/new-api` `main` as the new canonical base. Reapply only the local custom commits created after the repository import commit, resolve conflicts against upstream's newer implementations, then verify backend and frontend behavior on the resulting sync branch.

**Tech Stack:** Git worktrees, Git cherry-pick, Go backend, React frontend, Bun/npm tooling.

## Sync Record

### 2026-04-24 GitHub Upstream Sync

- GitHub upstream base used for this sync: `2e610e5fb39cc8f4c873e0f8242ae73a39d68ac2`
- GitHub upstream ref at the time: `upstream/main`
- Upstream tag at the time: `v0.13.0`
- Local sync result branch tip after replaying local custom commits: `015c35ffff9b2ddbaefca3e44bb5708e90b8f615`
- Remote `origin/master` force-updated to this synced tip on 2026-04-24: `015c35ffff9b2ddbaefca3e44bb5708e90b8f615`
- Pre-sync backup of the old internal `master`: `e060281f0ff9b28473cacf9dc2ff91c535106f47`
- Backup branch created for rollback/reference: `codex/backup-master-pre-sync-2026-04-24`

### Follow-up Notes

- Do not use the current `master` head as the next GitHub sync baseline unless you explicitly want to include post-sync local work.
- As of 2026-04-27, local `master` has advanced beyond the synced tip; the last pure GitHub-sync landing point remains `015c35ffff9b2ddbaefca3e44bb5708e90b8f615`.
- For the next upstream sync, compare from `2e610e5fb39cc8f4c873e0f8242ae73a39d68ac2` or from the last synced landing commit `015c35ffff9b2ddbaefca3e44bb5708e90b8f615`, depending on whether you want to measure GitHub drift only or GitHub drift plus later local development.

---

### Task 1: Establish A Safe Sync Workspace

**Files:**
- Create: `docs/superpowers/plans/2026-04-24-sync-upstream-main.md`
- Verify: `.git`, `.gitignore`, local worktree metadata

- [ ] **Step 1: Confirm the current workspace is not safe for direct sync**

```powershell
git status --short --branch
git remote -v
```

Expected: the main workspace shows local `.omx/` and artifact changes, so sync work must happen elsewhere.

- [ ] **Step 2: Create an isolated worktree on a Codex sync branch**

```powershell
$branch = 'codex/sync-upstream-2026-04-24'
$path = 'C:\Users\dunliang.h\.config\superpowers\worktrees\new-api\sync-upstream-2026-04-24'
New-Item -ItemType Directory -Force -Path (Split-Path $path) | Out-Null
git worktree add $path -b $branch
git status --short --branch
```

Expected: the worktree is clean and detached from the dirty primary workspace.

### Task 2: Measure Divergence Against GitHub Upstream

**Files:**
- Read: `.git/config`
- Verify: remote refs and commit graph

- [ ] **Step 1: Add and fetch the GitHub upstream remote**

```powershell
git remote add upstream https://github.com/QuantumNous/new-api.git
git fetch --filter=blob:none --no-tags upstream main
git fetch --unshallow upstream
```

Expected: `upstream/main` is available locally.

- [ ] **Step 2: Identify the real sync shape**

```powershell
git log --oneline upstream/main..master
git log --oneline master..upstream/main | Select-Object -First 20
git merge-base master upstream/main
```

Expected: no merge-base exists, proving the internal repository history is not directly related to GitHub history.

- [ ] **Step 3: Classify local commits**

```powershell
git show --stat --summary e3caf35e
git show --stat --summary 948832f8
git show --stat --summary 0e5c65f6
git show --stat --summary d571dcc3
git show --stat --summary e060281f
```

Expected: `e3caf35e` is the repository import/root commit, while the later four commits are the actual local customizations to preserve.

### Task 3: Reapply Local Customizations On Top Of Upstream

**Files:**
- Modify: files touched by `948832f8`, `0e5c65f6`, `d571dcc3`, `e060281f`
- Verify: resulting sync branch commit history

- [ ] **Step 1: Create the real sync result branch from upstream**

```powershell
git switch -c codex/sync-upstream-main-result upstream/main
git status --short --branch
```

Expected: branch starts clean from `upstream/main`.

- [ ] **Step 2: Cherry-pick the local customization commits in order**

```powershell
git cherry-pick 948832f8
git cherry-pick 0e5c65f6
git cherry-pick d571dcc3
git cherry-pick e060281f
```

Expected: either clean picks or explicit conflict markers limited to files also changed upstream.

- [ ] **Step 3: Resolve conflicts with upstream-first bias**

```powershell
git status --short
git diff --name-only --diff-filter=U
```

Expected: only the local business changes survive; outdated upstream snapshots or dependency drifts are not reintroduced.

### Task 4: Verify The Synced Branch

**Files:**
- Verify: backend and frontend files changed during cherry-picks

- [ ] **Step 1: Run frontend verification**

```powershell
Set-Location web
bun install
bun run build
```

Expected: frontend build succeeds on the synced branch.

- [ ] **Step 2: Run backend verification**

```powershell
Set-Location ..
go test ./...
```

Expected: Go tests pass, or failures are captured with exact packages and errors.

- [ ] **Step 3: Summarize delivery branch**

```powershell
git status --short
git log --oneline --decorate --max-count=10
```

Expected: clean working tree on a sync branch that contains `upstream/main` plus the preserved local commits.
