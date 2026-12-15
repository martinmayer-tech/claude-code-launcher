---
title: "Feature Brief - Scheduled vulnerability check"
summary: "A scheduled CI run of govulncheck on main shows a new advisory before any initiative starts."
status: "approved"
version: "0.1.0"
---
# Feature Brief - Scheduled vulnerability check

**Feature ID:** 0000134-scheduled-vulnerability-check

## Business Goal

Advisory GO-2026-7038 failed the `gates` job on PR 96 and stopped step 4 of an earlier initiative for three days. A scheduled run of `govulncheck` on `main` shows such an advisory before an initiative starts. This step takes the `ccl` part of backlog entry 0000128. The pack part goes to the pack repo as its own entry.

## Features

| Feature | User Stories | Priority | Wave |
|---------|-------------|----------|------|
| Scheduled `govulncheck` workflow | As a maintainer, I see a failed `govulncheck` run on `main` each day, so that I fix an advisory before an initiative starts. | must-have | 1 |

## Waves

| Wave | Features Included | Ships When |
|------|-------------------|------------|
| 1 | Scheduled `govulncheck` workflow | The workflow runs on its pull request |

## Target Architecture

### Components

| Component | Type | New or Existing | Responsibility |
|-----------|------|-----------------|---------------|
| none | none | none | The step adds one workflow file and owns no component. |

### Data Ownership

| Data Store | Owner Component | Shared With |
|------------|----------------|-------------|
| none | none | none |

### Integration Points

| From | To | Method | Contract |
|------|-----|--------|----------|
| GitHub Actions | `govulncheck@v1.10.0` | scheduled run | exit code 0 means no known advisory |

## Stack

| Concern | Decision |
|---------|----------|
| Language | Go, version from `go.mod` |
| CI | GitHub Actions |
| Build target | ci-only |

## Scope Boundaries

### In Scope
- `.github/workflows/govulncheck.yml` with a daily schedule, a manual trigger, and a pull request trigger on its own file.
- A change to living docs that names the workflow.

### Out of Scope
- The pack change that runs the CI gates at I-B Activate.
- Notifications beyond the default GitHub failure email.

### Deferred
- Nothing deferred.

## Non-Functional Requirements

| NFR | Target | Measurement |
|-----|--------|-------------|
| Detection delay | An advisory shows within 24 hours | The cron runs once a day |

## Constraints and Assumptions

### Constraints
- The workflow pins each action by commit and `govulncheck` by version, as `go.yml` does.
- The workflow requests `contents: read` only.

### Assumptions
- GitHub runs a scheduled workflow from the default branch only, so the schedule starts after the initiative reaches `main`.

## Scenario Paths

**Happy path:** the daily run finds no advisory and passes.

> The job checks out `main`, installs `govulncheck`, runs `govulncheck ./...`, and exits 0.

**First-run path:** before the first schedule fires.

> The `workflow_dispatch` trigger lets a maintainer start the first run. The pull request trigger runs it once on this step's PR.

**Error / sad path:** an advisory exists.

> `govulncheck` exits non-zero, the run fails, and GitHub emails the maintainer.

**Cross-session continuity:** the workflow holds no state, so an interruption leaves nothing to recover.

> None.

## Acceptance Criteria

- [ ] `.github/workflows/govulncheck.yml` runs `govulncheck ./...` on a schedule.
- [ ] The workflow also runs on `workflow_dispatch` and on a pull request that changes the file.
- [ ] The run passes on this step's PR.
