# Execution Plan - Copy and paste in the TUI

**Feature:** 0000100-copy-and-paste-in-the-tui
**Version:** 0.28.0
**Status:** active

## Active Skills

None.

## Functional Requirements Directory

| File | Requirement |
|------|------------|
| [req-001-paste-into-prompts.md](requirements/req-001-paste-into-prompts.md) | A paste event or `ctrl+v` fills the open prompt |
| [req-002-copy-on-select.md](requirements/req-002-copy-on-select.md) | A drag selects text and the release copies it |
| [req-003-clipboard-backend.md](requirements/req-003-clipboard-backend.md) | `Backend.Copy` and `Backend.Paste`, run by `pbcopy` and `pbpaste` |

## Non-Functional Requirements

| ID | Category | Requirement | Target | Measurement |
|----|----------|------------|--------|-------------|
| NFR-001 | Quality | Package coverage stays above the module gate | At least 80% | `scripts/coverage-gate.sh 80` |

## Component Interactions

```mermaid
flowchart LR
    T[tui] -->|Backend.Copy, Backend.Paste| C[cli]
    C -->|stdin| PC[/usr/bin/pbcopy/]
    C -->|stdout| PP[/usr/bin/pbpaste/]
```

## Units

| Unit | Work | Requirement |
|------|------|-------------|
| u1-clipboard-backend | `Backend.Copy` and `Backend.Paste`, the `cli` implementation with a stand-in runner, and the fake in the `tui` tests | REQ-003 |
| u2-paste | `tea.PasteMsg` and `ctrl+v` in the prompts | REQ-001 |
| u3-copy-on-select | Mouse selection, reverse-video overlay, and the copy on release | REQ-002 |
| u4-living-docs | Component manifests, component docs, the user guide, and the module file | all |

## Test impact

| Cause | Test | Unit |
|-------|------|------|
| Backlog entry id 0000098 | none found | u1 |
| New test file | none found | u1 |
| New `Backend` methods | `fakeBackend` in `src/tui/model_test.go` | u1 |

## Branch-point reads

| File | Commit read | Unit |
|------|-------------|------|
| `src/tui/backend.go` | b791388 | u1 |
| `src/tui/model_test.go` | b791388 | u1 |
| `src/cli/tui_backend.go` | b791388 | u1 |
| `src/cli/clipboard.go` | new | u1 |
| `src/cli/clipboard_test.go` | new | u1 |
| `src/tui/field.go` | 5d9433f | u2 |
| `src/tui/prompt.go` | b791388 | u2 |
| `src/tui/model.go` | b791388 | u2 |
| `src/tui/view.go` | b791388 | u3 |
| `src/tui/layout.go` | f3aed55 | u3 |
| `src/tui/select.go` | new | u3 |
| `src/tui/select_test.go` | new | u3 |
| `go.mod` | 13975b4 | u3 |
| `docs/user-guide.md` | 13975b4 | u4 |
| `src/tui/component.yml` | e3e2080 | u4 |
| `src/cli/component.yml` | b791388 | u4 |
| `src/tui/docs/interface-contract.md` | e3e2080 | u4 |
| `src/tui/docs/test-coverage.md` | e3e2080 | u4 |
| `src/tui/docs/quirks.md` | e3e2080 | u4 |
| `src/cli/docs/interface-contract.md` | b791388 | u4 |
| `src/cli/docs/test-coverage.md` | b791388 | u4 |

## Concurrency plan

| Unit | Depends on | Writes | Batch | Sequential reason | Shared resources |
|------|-----------|--------|-------|-------------------|------------------|
| u1 | none | `src/tui/backend.go`, `src/tui/model_test.go`, `src/cli/tui_backend.go`, `src/cli/clipboard.go`, `src/cli/clipboard_test.go` | 1 | it changes the interface that u2 and u3 call | none |
| u2 | u1 | `src/tui/field.go`, `src/tui/prompt.go`, `src/tui/model.go`, `src/tui/paste_test.go` | 2 | it shares the `tui` package build | none |
| u3 | u2 | `src/tui/select.go`, `src/tui/select_test.go`, `src/tui/view.go`, `src/tui/layout.go`, `src/tui/model.go`, `go.mod` | 3 | it shares `model.go` and the `tui` package build | none |
| u4 | u1, u2, u3 | `docs/user-guide.md`, `src/tui/component.yml`, `src/cli/component.yml`, `src/tui/docs/interface-contract.md`, `src/tui/docs/test-coverage.md`, `src/tui/docs/quirks.md`, `src/cli/docs/interface-contract.md`, `src/cli/docs/test-coverage.md` | 4 | it describes the finished behaviour | none |

## Assumptions

| ID | Assumption | Impact if Wrong |
|----|-----------|----------------|
| A-001 | Bubble Tea v2 delivers `tea.PasteMsg` for a bracketed paste | Cmd+V does nothing, and `ctrl+v` is the only route |
| A-002 | Cell-motion mouse mode reports motion while the left button stays down | A drag selects nothing |

## Open Questions

None.
