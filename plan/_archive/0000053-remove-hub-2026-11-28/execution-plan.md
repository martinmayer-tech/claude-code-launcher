# Execution Plan - Remove the hub

> Every requirement traces to a user story or acceptance criterion.

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000053-remove-hub
**Version:** 0.17.0
**Status:** active

## Active Skills

| Skill | Scope | Purpose |
|-------|-------|---------|
| none | plan | No capability skill applies. |

## Functional Requirements Directory

| File | Requirement |
|------|------------|
| [req-001-legacy-cleanup.md](requirements/req-001-legacy-cleanup.md) | `ccl install` and `ccl uninstall` remove the old supervisor job, plist, and hub files. |
| [req-002-remove-hub-command.md](requirements/req-002-remove-hub-command.md) | The hub package and `ccl hub` are gone. |
| [req-003-drop-hub-flag.md](requirements/req-003-drop-hub-flag.md) | Sessions carry no hub flag, and commands treat every session alike. |
| [req-004-drop-hub-checks.md](requirements/req-004-drop-hub-checks.md) | `ccl doctor` and `ccl install` run no hub check or probe. |

## Non-Functional Requirements

| ID | Category | Requirement | Target | Measurement |
|----|----------|------------|--------|-------------|
| NFR-001 | Quality | Coverage holds | At least 80% of statements across the repo | `scripts/coverage-gate.sh 80` |
| NFR-002 | Safety | The cleanup deletes only named paths | Four fixed paths and one plist | A test lists each path |

## API Summary

The feature adds no HTTP API. It removes the `ccl hub` command and the `hub` key of `ccl list --json`.

## Data Model Summary

The feature removes data.

| Entity | Owner Component | Key Fields | Relationships |
|--------|----------------|------------|--------------|
| `hub-health.json` | hub (removed) | all | deleted by `install` |
| Session entry | registry | drops `hub` | none |
| Job session | lifecycle | drops `hub` | none |

## Component Interactions

```mermaid
flowchart LR
    CLI[cli] -->|Go call| I[install]
    I -->|launchctl bootout| L[(launchd)]
    I -->|delete| D[(data folder)]
```

## Migration proposals

| Proposal | Kind | Status |
|----------|------|--------|
| `src/hub/docs/migrations/proposed-remove-hub-component.md` | destructive | pending human approval |
| `src/registry/docs/migrations/proposed-remove-hub-field.md` | destructive | pending human approval |
| `src/lifecycle/docs/migrations/proposed-remove-hub-state-field.md` | destructive | pending human approval |

## Test impact

| Cause | Test | Unit |
|-------|------|------|
| Backlog entry id 0000045 | none found | U-docs |
| Moved or deleted source file | `grep -rn "src/hub" src/*/tests ravintio-zero/tests` found none. `src/cli/gates_test.go` and the doc trace tests read source and docs by path. | U-cli |
| Fixture-pinned line | `src/cli/guide_test.go` and `src/cli/cli_test.go` read help text | U-cli |
| Skill count, skill-text budget, size cap, workflow edit, reference edit | none found | none |

## Branch-point reads

| File | Commit read | Unit |
|------|-------------|------|
| src/install/install.go | 6d42d35 | U-core |
| src/install/uninstall.go | 6d42d35 | U-core |
| src/install/contexts.go | 6d42d35 | U-core |
| src/install/component.yml | 6d42d35 | U-docs |
| src/registry/registry.go | 3341edc | U-core |
| src/sessions/close.go | 6d42d35 | U-core |
| src/lifecycle/job.go | 3341edc | U-core |
| src/lifecycle/state.go | 6d42d35 | U-core |
| src/lifecycle/update.go | 6d42d35 | U-core |
| src/cli/install.go | 6d42d35 | U-cli |
| src/cli/doctor_checks.go | 3c4e4d8 | U-cli |
| src/cli/list.go | 3341edc | U-cli |
| src/cli/close.go | 3c4e4d8 | U-cli |
| src/cli/snapshot.go | 3341edc | U-cli |
| src/cli/cli.go | 0186897 | U-cli |
| src/resume/docs/scope.md | c6e4d85 | U-docs |
| product.yml | 0186897 | U-docs |
| docs/component-registry.md | 0186897 | U-docs |
| docs/dependency-graph.md | 0186897 | U-docs |
| docs/architecture-overview.md | 0186897 | U-docs |
| docs/decisions-index.md | 0186897 | U-docs |
| docs/user-guide.md | 0186897 | U-docs |
| src/hub/ | deleted | U-cli |

## Concurrency plan

| Unit | Depends on | Writes | Batch | Sequential reason | Shared resources |
|------|-----------|--------|-------|-------------------|------------------|
| U-core | none | `src/install/*.go`, `src/registry/*.go`, `src/sessions/*.go`, `src/lifecycle/*.go` | 1 | The packages share types with `cli` | build output |
| U-cli | U-core | `src/cli/*.go`, `src/hub/` (delete) | 2 | Needs the new `install` and `registry` types | build output |
| U-docs | U-core, U-cli | `src/*/docs/*`, `src/*/component.yml`, `docs/*`, `product.yml`, `README.md` | 3 | Describes the finished code | none |

## Assumptions

| ID | Assumption | Impact if Wrong |
|----|-----------|----------------|
| A-001 | An old `sessions.json` with `"hub": true` loads | `ccl list` fails on an old install |
| A-002 | `launchctl bootout` of an absent job exits non-zero | The cleanup ignores it, so no effect |

## Open Questions

None.
