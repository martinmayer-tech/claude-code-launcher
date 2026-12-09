# Execution Plan - Waiting sessions stand out

**Feature:** 0000109-waiting-sessions-stand-out
**Version:** 0.29.0
**Status:** active

## Active Skills

None.

## Functional Requirements Directory

| File | Requirement |
|------|------------|
| [req-001-notify-setting.md](requirements/req-001-notify-setting.md) | The `notify` file, `Store.Notify`, `Store.SetNotify`, and `ccl notify` |
| [req-002-backend-notify.md](requirements/req-002-backend-notify.md) | `Backend.NotifyEnabled`, `Backend.Notify`, and the `osascript` call |
| [req-003-waiting-marker.md](requirements/req-003-waiting-marker.md) | The row marker, the count, and the footer total |
| [req-004-waiting-notification.md](requirements/req-004-waiting-notification.md) | One notification when a session changes to `waiting` |

## Non-Functional Requirements

| ID | Category | Requirement | Target | Measurement |
|----|----------|------------|--------|-------------|
| NFR-001 | Quality | Package coverage stays above the module gate | At least 80% | `scripts/coverage-gate.sh 80` |

## Component Interactions

```mermaid
flowchart LR
    T[tui] -->|NotifyEnabled, Notify| C[cli]
    C -->|Notify setting| P[projects]
    C -->|title and text as argv| S[/usr/bin/osascript/]
```

## Units

| Unit | Work | Requirement |
|------|------|-------------|
| u1-notify-setting | `notify` file, `Store.Notify`, `Store.SetNotify`, `ccl notify`, and its help page, with tests | REQ-001 |
| u2-backend-notify | `Backend.NotifyEnabled` and `Backend.Notify`, the `cli` implementation, and the fake in the `tui` tests | REQ-002 |
| u3-waiting-marker | The row marker and count, the footer total, and the theme tone | REQ-003 |
| u4-waiting-notification | Change detection in `setSessions` and the notify command | REQ-004 |
| u5-living-docs | Component manifests, component docs, the user guide, and the architecture records | all |

## Test impact

| Cause | Test | Unit |
|-------|------|------|
| Backlog entry id 0000104 | none found | u4 |
| New test file | none found | u1 |
| New `Backend` methods | `fakeBackend` in `src/tui/model_test.go` | u2 |
| Footer text change | footer tests in `src/tui/model_test.go` and `src/tui/projects_test.go` | u3 |
| New command in the help list | `src/cli/help_test.go` | u1 |

## Branch-point reads

| File | Commit read | Unit |
|------|-------------|------|
| `src/projects/store.go` | 5d9433f | u1 |
| `src/cli/motion.go` | 47d0003 | u1 |
| `src/cli/help.go` | b791388 | u1 |
| `src/tui/backend.go` | 99cf8b9 | u2 |
| `src/tui/model_test.go` | 99cf8b9 | u2 |
| `src/cli/tui_backend.go` | 99cf8b9 | u2 |
| `src/tui/layout.go` | f3aed55 | u3 |
| `src/tui/view.go` | 96bf3b3 | u3 |
| `src/tui/model.go` | 99cf8b9 | u4 |
| `docs/user-guide.md` | 99cf8b9 | u5 |
| `src/projects/component.yml` | 7fdc0d0 | u5 |
| `src/tui/component.yml` | 99cf8b9 | u5 |
| `src/cli/component.yml` | 99cf8b9 | u5 |

## Concurrency plan

| Unit | Depends on | Writes | Batch | Sequential reason | Shared resources |
|------|-----------|--------|-------|-------------------|------------------|
| u1 | none | `src/projects/store.go`, `src/projects/notify_test.go`, `src/cli/notify.go`, `src/cli/notify_test.go`, `src/cli/help.go` | 1 | u2 reads the setting that u1 adds | none |
| u2 | u1 | `src/tui/backend.go`, `src/tui/model_test.go`, `src/cli/tui_backend.go`, `src/cli/tui_notify.go`, `src/cli/tui_notify_test.go` | 2 | it changes the interface that u4 calls | none |
| u3 | u2 | `src/tui/layout.go`, `src/tui/view.go`, `src/tui/waiting_test.go` | 3 | it shares the `tui` package build with u2 | none |
| u4 | u3 | `src/tui/model.go`, `src/tui/notify_test.go` | 4 | it shares the `tui` package build with u3 | none |
| u5 | u1, u2, u3, u4 | `docs/user-guide.md`, `src/projects/component.yml`, `src/tui/component.yml`, `src/cli/component.yml`, and the `interface-contract.md` and `test-coverage.md` of those components | 5 | it describes the finished behaviour | none |

## Assumptions

| ID | Assumption | Impact if Wrong |
|----|-----------|----------------|
| A-001 | `osascript -e` with `on run argv` receives trailing arguments as argv | The notification text is empty, and a test of the real call finds it |
| A-002 | macOS shows a notification from `osascript` once the human allows it | The call succeeds and nothing shows |

## Open Questions

None.
