# Purpose: tui

The `tui` component draws a terminal screen that lists projects and sessions. It opens, resumes, and closes sessions through a `Backend` interface. The `cli` component implements that interface over the existing packages.

## Responsibilities

- Hold the Bubble Tea v2 model, its keys, and its views.
- Call `Backend.Open`, `Resume`, `Close`, `Snapshot`, `Restore`, and `Update` for the matching keys.
- Ask for a confirmation before an update, and poll `Backend.UpdateStatus` while it runs.
- Reload the sessions every 2 seconds.
- Draw one animated kaomoji character for each session and for each open, snapshot, restore, update, and close.
- Run an animation timer only while a character animates, and none with motion off.
- Show backend errors and results in a status line.

## Not responsible for

- Owning or writing data.
- Opening a Terminal window or reading a registry.
- Importing another component of the repo.

## Layout

| Path | Holds |
|------|-------|
| `src/tui/backend.go` | The `Backend` interface and its types |
| `src/tui/model.go` | The model, its messages, and its update loop |
| `src/tui/view.go` | The views |
| `src/tui/characters.go` | The cast as frame lists, padded to one width for each character |
| `src/tui/run.go` | `Run`, which starts the program |
