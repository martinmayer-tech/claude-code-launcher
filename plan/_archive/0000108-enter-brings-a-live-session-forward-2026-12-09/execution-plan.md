# Execution Plan - Enter brings a live session forward

**Feature:** 0000108-enter-brings-a-live-session-forward
**Version:** 0.28.0
**Status:** active

## Active Skills

None.

## Functional Requirements Directory

| File | Requirement |
|------|------------|
| [req-001-terminal-focus.md](requirements/req-001-terminal-focus.md) | `Focuser`, `focus.applescript`, and the fake |
| [req-002-backend-focus.md](requirements/req-002-backend-focus.md) | `Backend.Focus` and its `cli` implementation |
| [req-003-enter-key.md](requirements/req-003-enter-key.md) | `enter` focuses a live session and explains an ended one |

## Non-Functional Requirements

| ID | Category | Requirement | Target | Measurement |
|----|----------|------------|--------|-------------|
| NFR-001 | Quality | Package coverage stays above the module gate | At least 80% | `scripts/coverage-gate.sh 80` |

## Component Interactions

```mermaid
flowchart LR
    T[tui] -->|Backend.Focus| C[cli]
    C -->|entry by name| R[registry]
    C -->|Focus window id| X[terminal]
    X -->|argv| S[/usr/bin/osascript/]
```

## Units

| Unit | Work | Requirement |
|------|------|-------------|
| u1-terminal-focus | `Focuser`, `focus.applescript`, `AppleScript.Focus`, and `Fake.Focus`, with tests | REQ-001 |
| u2-backend-focus | `Backend.Focus`, the `cli` implementation, and `Focus` on the fake in the `tui` tests | REQ-002 |
| u3-enter-key | The `Open` binding keeps `o`, `enter` splits by pane and status, and the footer and help show it | REQ-003 |
| u4-living-docs | Component manifests, component docs, the user guide, and the architecture records | all |

## Test impact

| Cause | Test | Unit |
|-------|------|------|
| Backlog entry id 0000103 | none found | u3 |
| New test file | none found | u1 |
| New `Backend` method | `fakeBackend` in `src/tui/model_test.go` | u2 |
| Key split | `TestReq004EnterOAndRKeepTheirActions` in `src/tui/projects_test.go` | u3 |
| Embedded script | `src/terminal/osascript_test.go` | u1 |

## Branch-point reads

| File | Commit read | Unit |
|------|-------------|------|
| `src/terminal/terminal.go` | 6d42d35 | u1 |
| `src/terminal/osascript.go` | 17dfa49 | u1 |
| `src/terminal/fake.go` | 6d42d35 | u1 |
| `src/terminal/scripts/focus.applescript` | new | u1 |
| `src/tui/backend.go` | 96bf3b3 | u2 |
| `src/tui/model_test.go` | 96bf3b3 | u2 |
| `src/cli/tui_backend.go` | b791388 | u2 |
| `src/tui/keys.go` | 5d9433f | u3 |
| `src/tui/model.go` | 96bf3b3 | u3 |
| `src/tui/projects_test.go` | 96bf3b3 | u3 |
| `docs/user-guide.md` | 96bf3b3 | u4 |
| `src/terminal/component.yml` | 79351a1 | u4 |
| `src/tui/component.yml` | 96bf3b3 | u4 |
| `src/cli/component.yml` | 96bf3b3 | u4 |

## Concurrency plan

| Unit | Depends on | Writes | Batch | Sequential reason | Shared resources |
|------|-----------|--------|-------|-------------------|------------------|
| u1 | none | `src/terminal/terminal.go`, `src/terminal/osascript.go`, `src/terminal/fake.go`, `src/terminal/scripts/focus.applescript`, `src/terminal/focus_test.go` | 1 | u2 calls the interface that u1 adds | none |
| u2 | u1 | `src/tui/backend.go`, `src/tui/model_test.go`, `src/cli/tui_backend.go`, `src/cli/tui_focus_test.go` | 2 | it changes the interface that u3 calls | none |
| u3 | u2 | `src/tui/keys.go`, `src/tui/model.go`, `src/tui/projects_test.go`, `src/tui/focus_test.go` | 3 | it shares the `tui` package build with u2 | none |
| u4 | u1, u2, u3 | `docs/user-guide.md`, `src/terminal/component.yml`, `src/tui/component.yml`, `src/cli/component.yml`, `src/terminal/docs/interface-contract.md`, `src/tui/docs/interface-contract.md`, `src/cli/docs/interface-contract.md`, `src/terminal/docs/test-coverage.md`, `src/tui/docs/test-coverage.md`, `src/cli/docs/test-coverage.md` | 4 | it describes the finished behaviour | none |

## Assumptions

| ID | Assumption | Impact if Wrong |
|----|-----------|----------------|
| A-001 | Setting the window index to 1 and activating Terminal raises a window across Spaces | The order changes and the window may stay off screen |
| A-002 | The registry entry holds the Terminal window id of a live session | `Focus` returns an error and the status line shows it |

## Open Questions

None.
