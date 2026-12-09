# Execution Plan - Show sessions ccl did not open

**Feature:** 0000111-show-sessions-ccl-did-not-open
**Version:** 0.31.0
**Status:** active

## Active Skills

None.

## Functional Requirements Directory

| File | Requirement |
|------|------------|
| [req-001-external-reader.md](requirements/req-001-external-reader.md) | `registry.External` and `Registry.External()` |
| [req-002-external-rows-cli.md](requirements/req-002-external-rows-cli.md) | External rows in `ccl list` and `Backend.Sessions`, `FocusExternal`, and the `ccl close` refusal |
| [req-003-external-rows-tui.md](requirements/req-003-external-rows-tui.md) | The label, `enter`, and the refusals in the TUI |

## Non-Functional Requirements

| ID | Category | Requirement | Target | Measurement |
|----|----------|------------|--------|-------------|
| NFR-001 | Quality | Package coverage stays above the module gate | At least 80% | `scripts/coverage-gate.sh 80` |

## Component Interactions

```mermaid
flowchart LR
    T[tui] -->|Sessions, FocusExternal| C[cli]
    C -->|External| R[registry]
    C -->|List, Focus| M[terminal]
```

## Units

| Unit | Work | Requirement |
|------|------|-------------|
| u1-external-reader | `registry.External`, `Registry.External()`, the option for tests, and tests | REQ-001 |
| u2-external-rows-cli | The project filter, the rows of `ccl list` and `Backend.Sessions`, `FocusExternal`, the `ccl close` refusal, and tests | REQ-002 |
| u3-external-rows-tui | `Session` fields, the label, `enter`, the refusals, the interface method, the fake, and tests | REQ-003 |
| u4-living-docs | Component manifests, component docs, the user guide, and the architecture records | all |

## Test impact

| Cause | Test | Unit |
|-------|------|------|
| Backlog entry id 0000106 | none found | u1 |
| New test file | none found | u1 |
| New `Backend` method | `fakeBackend` in `src/tui/model_test.go` | u3 |
| `Session` fields | `src/tui/*_test.go` literals use named fields | u3 |
| `ccl list` rows | `src/cli/list_test.go` | u2 |

## Branch-point reads

| File | Commit read | Unit |
|------|-------------|------|
| `src/registry/registry.go` | fd65059 | u1 |
| `src/registry/states.go` | 2b95a60 | u1 |
| `src/cli/list.go` | 803f9bc | u2 |
| `src/cli/close.go` | ee22f29 | u2 |
| `src/cli/tui_backend.go` | 99cf8b9 | u2 |
| `src/cli/tui_focus.go` | 99cf8b9 | u2 |
| `src/tui/backend.go` | 803f9bc | u3 |
| `src/tui/model.go` | 803f9bc | u3 |
| `src/tui/layout.go` | 8955e8c | u3 |
| `src/tui/model_test.go` | 803f9bc | u3 |
| `docs/user-guide.md` | 803f9bc | u4 |
| `src/registry/component.yml` | fd65059 | u4 |
| `src/cli/component.yml` | 803f9bc | u4 |
| `src/tui/component.yml` | 803f9bc | u4 |

## Concurrency plan

| Unit | Depends on | Writes | Batch | Sequential reason | Shared resources |
|------|-----------|--------|-------|-------------------|------------------|
| u1 | none | `src/registry/external.go`, `src/registry/external_test.go`, `src/registry/registry.go` | 1 | u2 calls the reader that u1 adds | none |
| u2 | u1 | `src/cli/external.go`, `src/cli/external_test.go`, `src/cli/list.go`, `src/cli/close.go`, `src/cli/tui_backend.go`, `src/cli/tui_focus.go` | 2 | it changes the interface that u3 calls | none |
| u3 | u2 | `src/tui/backend.go`, `src/tui/model.go`, `src/tui/layout.go`, `src/tui/model_test.go`, `src/tui/external_test.go` | 3 | it shares the `tui` package build with u2 | none |
| u4 | u1, u2, u3 | `docs/user-guide.md`, the `component.yml` of `registry`, `cli`, and `tui`, and the docs of those components | 4 | it describes the finished behaviour | none |

## Assumptions

| ID | Assumption | Impact if Wrong |
|----|-----------|----------------|
| A-001 | Claude Code keeps the four fields in the session file | No external row shows |
| A-002 | `ps -o tty=` reports the tty of the Terminal window | `enter` shows an error |

## Open Questions

None.
