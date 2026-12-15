---
title: "Discovery - 0000133-wide-project-names-fit-the-row"
summary: "Raw discovery-pass findings for initiative step 4."
---
# Discovery - 0000133-wide-project-names-fit-the-row

## Header (all modes)

| Field | Value |
|-------|-------|
| Adoption mode detected | `standard-iterative` |
| Detection signal | Source in `src/` beside `plan/_archive/` |
| Git pre-flight | Branch `feat/0000133-wide-project-names-fit-the-row`, cut by the driver from the initiative branch |
| Skills inbox | empty |
| Track | light |

## Mode Findings

### Standard Iterative

- Current version (`docs/about.md`): `0.36.0`. The step's `patch` bump plans for `0.36.1`.
- Prior features: `plan/_archive/`, latest 0000123.
- Backlog entry: 0000124, wide project names overfill the row.

### Evidence for entry 0000124

- `src/tui/layout.go` measures a name with `runewidth.StringWidth` and draws it inside a `lipgloss` box.
- `src/projects/names.go` allows only `^[A-Za-z0-9._-]+$`. Every character is one cell wide, so both measures agree.
- `Store.folder` checks `ValidName` on every `Add`, `Get`, and `Rename`. Group names use the same rule.
- `Store.List` calls `Get` for each folder under the project store. A folder with an emoji name makes `List` fail with `ErrInvalidName`. No row draws.
- A throwaway test confirmed it. `List` on a store holding the folder `👨‍👩‍👧x` returned `invalid project name`. `ValidName` rejected it and `é`.
- The TUI shows only `Project.Name` values from the store, so no wide name reaches the row.

## Baseline

`go test ./...` runs in the background. Result goes to `plan/current/baseline-failures.md`.
