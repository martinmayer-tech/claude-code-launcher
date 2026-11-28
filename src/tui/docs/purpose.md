# Purpose: tui

The `tui` component draws a terminal screen that lists projects and sessions. It opens, resumes, and closes sessions through a `Backend` interface. The `cli` component implements that interface over the existing packages.

## Responsibilities

- Hold the Bubble Tea model, its keys, and its views.
- Call `Backend.Open`, `Resume`, `Close`, `Snapshot`, and `Restore` for the matching keys.
- Reload the sessions every 2 seconds.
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
| `src/tui/run.go` | `Run`, which starts the program |
