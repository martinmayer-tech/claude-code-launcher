# Security report - 0000078-tui-project-actions

**Overall risk rating:** low

## Findings

| Finding | Location | Severity | Mitigation |
|---------|----------|----------|-----------|
| The add prompt takes a folder path from the human | `src/cli/tui_backend.go` `AddProject`, `src/cli/project.go` `addProject` | Low | The backend runs the same `projectFolder`, `ValidName`, and `projects.CheckTrusted` calls as `ccl project add`, before `Store.Add`. `TestReq005BackendAddRefusesAnUntrustedFolder` covers it. Mitigated. |
| A project name joins a path | `src/projects/store.go` `Rename` | Low | `Rename` runs `folder` on both names, which enforces `^[A-Za-z0-9._-]+$`, rejects `.` and `..`, and caps the length before any join. `TestReq005RenameErrorsChangeNothing` covers `../x` and `bad name`. Mitigated. |
| A rename onto a name that differs only in case | `src/projects/store.go` `Rename` | Low | On a case-insensitive disk, the existence check reports `ErrExists`, so the rename never overwrites a folder. |
| A remove deletes a project entry by accident | `src/tui/model.go` `confirmRemove` | Low | The remove needs a `y`. The command removes the entry and never the project's own folder. |
| The text field takes pasted or typed text | `src/tui/field.go` | Low | The field holds runes and writes no file. The backend validates the text before it uses it. |
| The step adds no module | `go.mod`, `go.sum` | none | `govulncheck` reports no vulnerability. The step avoided `textinput` because it imports an unlisted module. |
| Credential handling | whole change | none | The change reads and writes no token. |

## Risk register cross-check

- R-001 (click rows drift from the drawn rows): mitigated. One geometry function serves the view and the hit test, and tests click each row. A real pseudo-terminal run selected the right rows.
- R-002 (an unlisted module): mitigated. The `field` type replaces `textinput`.
- R-003 (a glyph draws as a box in `freeze`): open. The PR notes the gap.
- R-004 (a script parses the old footer or usage line): open and accepted by the chart.

## Top actions before production

None.
