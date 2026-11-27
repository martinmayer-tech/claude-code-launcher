# Execution Plan - Remote Control as a per-project setting

> Every requirement traces to a user story or acceptance criterion.

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000050-remote-control-setting
**Version:** 0.14.0
**Status:** active

## Active Skills

| Skill | Scope | Purpose |
|-------|-------|---------|
| none | plan | No capability skill applies. |

## Functional Requirements Directory

| File | Requirement |
|------|------------|
| [req-001-setting-store.md](requirements/req-001-setting-store.md) | The `projects` store reads, sets, and looks up the setting. Off is the default. |
| [req-002-set-command.md](requirements/req-002-set-command.md) | `ccl project set` turns the setting on or off. |
| [req-003-launch-follows-setting.md](requirements/req-003-launch-follows-setting.md) | Open, resume, and restore pass the flag only when the setting is on. |
| [req-004-show-the-setting.md](requirements/req-004-show-the-setting.md) | `ccl list` and `ccl project list` show the setting. |

## Non-Functional Requirements

| ID | Category | Requirement | Target | Measurement |
|----|----------|------------|--------|-------------|
| NFR-001 | Security | The setting defaults to off | A missing file, unknown text, or an unmatched folder never turns the flag on | CI test with fakes |
| NFR-002 | Quality | Coverage holds | At least 80% of statements in the module | `scripts/coverage-gate.sh 80` |

## API Summary

The feature adds no HTTP API. It adds one subcommand.

| Command | Description | Feature |
|---------|-------------|---------|
| `ccl project set {name} remote-control on\|off` | Write the setting for one project | remote control setting |

## Data Model Summary

| Entity | Owner Component | Key Fields | Relationships |
|--------|----------------|------------|--------------|
| Project | projects | name, `path` file, `remote-control` file | none |
| Session entry | registry | `remoteControl` | none |

## Component Interactions

```mermaid
flowchart LR
    CLI[cli] -->|Go call| P[projects]
    CLI -->|Request.RemoteControl| S[sessions]
    CLI -->|Request.RemoteControl| R[resume]
    S -->|remoteControl| G[registry]
    R -->|remoteControl| G
```

## Test impact

| Cause | Test | Unit |
|-------|------|------|
| Backlog entry id 0000043 | none found | U-docs |
| New test file | repo-wide style test `test-0000164-req-008` does not scan Go tests | U-projects |
| Reference file edit | none found | U-docs |
| Fixture-pinned line | none found | U-docs |
| Skill count, skill-text budget, size cap, workflow edit | none found | none |

## Branch-point reads

| File | Commit read | Unit |
|------|-------------|------|
| src/projects/store.go | e0af595 | U-projects |
| src/sessions/open.go | 6d42d35 | U-launch |
| src/resume/resume.go | 6d42d35 | U-launch |
| src/registry/registry.go | 6d42d35 | U-launch |
| src/cli/open.go | 6d42d35 | U-cli |
| src/cli/resume.go | 3112a9c | U-cli |
| src/cli/snapshot.go | 6d42d35 | U-cli |
| src/cli/project.go | e0af595 | U-cli |
| src/cli/list.go | 3c4e4d8 | U-cli |
| src/projects/component.yml | e0af595 | U-docs |
| src/cli/component.yml | 3c4e4d8 | U-docs |
| docs/user-guide.md | 3c4e4d8 | U-docs |
| product.yml | 3c4e4d8 | U-docs |

## Concurrency plan

| Unit | Depends on | Writes | Batch | Sequential reason | Shared resources |
|------|-----------|--------|-------|-------------------|------------------|
| U-projects | none | `src/projects/store.go`, `src/projects/store_test.go` | 1 | none | none |
| U-launch | none | `src/sessions/open.go`, `src/sessions/open_test.go`, `src/resume/resume.go`, `src/resume/resume_test.go`, `src/registry/registry.go` | 1 | none | none |
| U-cli | U-projects, U-launch | `src/cli/project.go`, `src/cli/open.go`, `src/cli/resume.go`, `src/cli/snapshot.go`, `src/cli/list.go`, `src/cli/*_test.go` | 2 | Calls both APIs | none |
| U-docs | U-projects, U-launch, U-cli | `src/*/docs/*`, `src/*/component.yml`, `docs/*`, `product.yml` | 3 | Describes the finished code | none |

## Assumptions

| ID | Assumption | Impact if Wrong |
|----|-----------|----------------|
| A-001 | `ccl open` takes a repo name or a folder, so the code finds the project by path | An unmatched project opens with the flag off |

## Open Questions

None.
