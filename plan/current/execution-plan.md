# Execution Plan - Update and restart as a launchd job

> Every requirement traces to a user story or acceptance criterion.

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000018-update-restart
**Version:** 0.9.0
**Status:** active

## Active Skills

| Skill | Scope | Purpose |
|-------|-------|---------|
| none | plan | No capability skill applies. |

## Functional Requirements Directory

Functional requirements live in `plan/current/requirements/`.

| File | Requirement |
|------|------------|
| [req-001-update-status-file.md](requirements/req-001-update-status-file.md) | The status file `update.json` |
| [req-002-upgrade-and-reopen.md](requirements/req-002-upgrade-and-reopen.md) | The cask lookup, the upgrade, and the reopen |
| [req-003-hub-last.md](requirements/req-003-hub-last.md) | The hub closes with the others and reopens last |
| [req-004-launchd-launch.md](requirements/req-004-launchd-launch.md) | `ccl update` and `ccl restart` start a launchd job |

## Non-Functional Requirements

| ID | Category | Requirement | Target | Measurement |
|----|----------|------------|--------|-------------|
| NFR-001 | Quality | Statement coverage of the module | 80% or more | `go tool cover -func` total in CI |
| NFR-002 | Supply chain | Third-party Go modules | 0 | `go.mod` holds no `require` line |
| NFR-003 | Resilience | Sessions the job reopens after a success, a failure, and a timeout | All of them each time | Tests with a fake brew |
| NFR-004 | Privacy | Remote Control URLs in the status file and the log | 0 | A test with a fake that prints a URL |
| NFR-005 | Test speed | Real timers in the tests, except the process group test | 0, and the exception runs under 2 seconds | The tests inject a short timeout and fakes |

## API Summary

`ccl update`, `ccl restart`, and `ccl job-run` are commands, not HTTP endpoints. The component has no OpenAPI spec.

| Command | Description | Requirement |
|---------|-------------|-------------|
| `ccl update [--json]` | Start the update job and print its id | REQ-004 |
| `ccl restart [--json]` | Start the restart job and print its id | REQ-004 |
| `ccl job-run {kind} {id}` | Hidden. Run the job under launchd | REQ-002 |

## Data Model Summary

`lifecycle` owns the job files. It reads registry entries through the registry API and writes none. The schema is in `src/lifecycle/docs/data-contract.md`.

| Entity | Owner Component | Key Fields | Relationships |
|--------|----------------|------------|--------------|
| Update status | lifecycle | `id`, `kind`, `state`, `outcome`, `versionBefore`, `versionAfter` | Describes one job |
| Job session | lifecycle | `name`, `state`, `hub` | Gains the `hub` field |
| Job plist | lifecycle | label, arguments, environment | One file for each job id |

## Component Interactions

```mermaid
flowchart LR
    C[cli: update.go] -->|Start| L[lifecycle: Launcher]
    L -->|bootstrap| D[launchctl]
    D -->|runs job-run| C
    C -->|Run| U[lifecycle: Updater]
    U -->|Snapshot, Restore| J[lifecycle: Job]
    U -->|brew, claude| P[processes]
    J -->|Close| S[sessions]
    J -->|Resume| R[resume]
    J -->|Reconcile| G[registry]
```

## Test impact

| Cause | Test | Unit |
|-------|------|------|
| Backlog entry id 0000019 | none found. | U7 |
| New test file | none found. The repo's own tests live beside the Go code. | U1 |
| Skill count, skill-text budget, size cap | none found. The run edits no skill. | none |
| Workflow job or step edit | none found. The run edits no workflow. | none |
| Reference file edit | none found. | none |
| File move | none. The run moves no file. | none |

## Branch-point reads

Read from `origin/initiative/0000001-initial-build` at commit `7505873`.

| File | Commit read | Unit |
|------|-------------|------|
| `src/lifecycle/job.go` and `src/lifecycle/state.go` | 77aa2c7 | U1 |
| `src/lifecycle/status.go` and `src/lifecycle/brew.go` | new | U2 |
| `src/lifecycle/launchd.go` | new | U3 |
| `src/lifecycle/update.go` | new | U4 |
| `src/cli/cli.go` | 37cb524 | U5 |
| `src/cli/update.go` | new | U5 |
| `src/lifecycle/docs/*` and `src/lifecycle/component.yml` | 77aa2c7 | U6 |
| `src/cli/component.yml` and `src/cli/docs/*` | 7505873 | U7 |
| `product.yml` | 7505873 | U7 |
| `docs/component-registry.md` | 7505873 | U7 |
| `docs/dependency-graph.md` | 7505873 | U7 |
| `docs/architecture-overview.md` | 7505873 | U7 |
| `docs/decisions-index.md` | 7505873 | U7 |

## Concurrency plan

U1 changes the job. U2 writes the status file and the process runner. U3 writes the launcher. U4 writes the updater. U5 writes the commands. U6 writes the component docs. U7 writes the living docs.

| Unit | Depends on | Writes | Batch | Sequential reason | Shared resources |
|------|-----------|--------|-------|-------------------|------------------|
| U1 | none | `src/lifecycle/job.go`, `src/lifecycle/state.go`, `src/lifecycle/job_test.go`, `src/lifecycle/state_test.go` | 1 | none | none |
| U2 | none | `src/lifecycle/status.go`, `src/lifecycle/brew.go`, `src/lifecycle/status_test.go`, `src/lifecycle/brew_test.go` | 1 | none | none |
| U3 | none | `src/lifecycle/launchd.go`, `src/lifecycle/launchd_test.go` | 1 | none | none |
| U4 | U1, U2 | `src/lifecycle/update.go`, `src/lifecycle/update_test.go` | 2 | The updater calls the job and the runner. | none |
| U5 | U3, U4 | `src/cli/cli.go`, `src/cli/update.go`, `src/cli/update_test.go` | 3 | The commands call the launcher and the updater. | none |
| U6 | U5 | `src/lifecycle/docs/*`, `src/lifecycle/component.yml` | 4 | The docs describe the finished code. | none |
| U7 | U5 | `docs/*`, `src/cli/component.yml`, `src/cli/docs/*`, `product.yml` | 4 | The living docs describe the finished code. | none |

## Assumptions

| ID | Assumption | Impact if Wrong |
|----|-----------|----------------|
| A-001 | `launchctl bootstrap gui/{uid}` works from a Terminal session. | `ccl update` prints the error and starts no job. |
| A-002 | `claude --version` prints the version first. | The status file holds a wrong string. |

## Open Questions

None.
