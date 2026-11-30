# Changelog (0000078-tui-project-actions, 30 Nov 2026)

**Feature:** Project actions and two panes in the TUI
**Version:** set by the merge queue at merge
**PR:** pending

## What changed

- The TUI shows two panes. The left pane lists projects with a session count. The right pane shows the selected project's folder, Remote Control setting, and sessions. The panes stack below 80 columns.
- The project pane takes new keys. `a` adds a project, `d` removes one after `y`, `e` renames one, and `t` toggles Remote Control. `/` filters by name and `?` shows every key. `enter` joins `o` as a key that opens a session.
- A click selects a row and focuses its pane. The wheel scrolls the pane under the pointer.
- `ccl project rename {old} {new}` renames a project in place. `projects.Store.Rename` backs it.
- `tui.Backend` gains `AddProject`, `RemoveProject`, `RenameProject`, and `SetRemoteControl`.
- Breaking: the footer shows the keys of the focused pane only. The keys `s`, `R`, and `u` show in the `?` help view and no longer in the footer.
- Breaking: the `ccl project` usage line and the `project` help page list `rename`.

## Why

On 2026-11-30 the human asked for more UI to select projects and act on them without leaving the TUI. With 15 projects the list had no filter, and the screen showed no detail for the selected project.

## Deviations

- The prompt uses a small `field` type in `src/tui/field.go`. `charm.land/bubbles/v2/textinput` imports `github.com/atotto/clipboard`, a module that `go.sum` lacks and the chart does not list. The step adds no module.

## Validation results

- `go vet`, `golangci-lint`, and `go test -race ./...` pass. Coverage is 91.8%.
- Eight `freeze` images in `screenshots/` of the run archive show the new states. The font draws the `｡` glyph as a box. The captured text is right.

## Skipped phases

None.
