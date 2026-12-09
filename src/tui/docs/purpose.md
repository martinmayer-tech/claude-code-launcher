# Purpose: tui

The `tui` component draws a terminal screen with two panes. The left pane lists projects with a session count. The right pane shows the selected project and its sessions. It acts on projects and sessions through a `Backend` interface. The `cli` component implements that interface over the existing packages.

## Responsibilities

- Hold the Bubble Tea v2 model, its keys, and its views.
- Call `Backend.Open`, `Resume`, `Close`, `Snapshot`, `Restore`, `Update`, `AddProject`, `AddProjectAfterTrust`, `RemoveProject`, `RenameProject`, and `SetRemoteControl` for the matching keys.
- Draw the panes side by side at 80 columns or more, and stack them below 80.
- Run the path, name, rename, and filter prompts on a small text field of its own.
- Ask for a confirmation before a remove, and show the full help view on `?`.
- Turn mouse clicks and wheel moves into row selection and scrolling.
- Ask for a confirmation before an update, and poll `Backend.UpdateStatus` while it runs.
- Reload the sessions every 2 seconds.
- Draw one animated kaomoji character for each session and for each open, snapshot, restore, update, and close.
- Run an animation timer only while a character animates, and none with motion off.
- Show backend errors and results in a status line.
- Draw one theme in a dark and a light variant, with a header, focus borders, a highlight bar, and status badges.
- Draw no colour when the environment holds `NO_COLOR`.

## Not responsible for

- Owning or writing data.
- Opening a Terminal window or reading a registry.
- Importing another component of the repo.

## Layout

| Path | Holds |
|------|-------|
| `src/tui/backend.go` | The `Backend` interface and its types |
| `src/tui/model.go` | The model, its messages, and its update loop |
| `src/tui/view.go` | The screen, the status line, the footer, the help view, and the past-session list |
| `src/tui/layout.go` | The two panes, their row geometry, and the mouse hit tests |
| `src/tui/prompt.go` | The path, name, rename, and filter prompts, and the project actions |
| `src/tui/field.go` | The one-line text field |
| `src/tui/keys.go` | The key bindings, the footer lists, and the help groups |
| `src/tui/theme.go` | The palette, the theme styles, the badges, the highlight bar, and the colour stripper for plain mode |
| `src/tui/characters.go` | The cast as frame lists, padded to one width for each character |
| `src/tui/run.go` | `Run`, which starts the program |
