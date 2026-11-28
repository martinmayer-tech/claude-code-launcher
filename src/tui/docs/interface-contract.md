# Interface contract: tui

## Go API

| Name | Use |
|------|-----|
| `Run(b Backend, in io.Reader, out io.Writer) error` | Starts the program and returns when the human quits. |
| `New(b Backend) Model` | Builds the model. Tests call it with a fake backend. |
| `Backend` | The calls that the model makes. The `cli` component implements it. |
| `Project`, `Session`, `PastSession` | The row types that the backend returns. |
| `RefreshInterval` | The refresh interval, 2 seconds. |

## Backend

| Call | Use |
|------|-----|
| `Projects()` | Returns the projects with their Remote Control setting. |
| `Sessions()` | Returns the reconciled sessions with their status. |
| `PastSessions(project)` | Returns the past sessions of a project. |
| `Open(project)` | Opens a session and returns a result line. |
| `Resume(project, id)` | Resumes a past session and returns a result line. |
| `Close(name)` | Closes a session and returns a result line. |
| `Snapshot()` | Records and closes the running sessions and returns a result line. |
| `Restore()` | Reopens the recorded sessions and returns a result line. |

## Keys

| Key | Action |
|-----|--------|
| up, down | Move the selection |
| tab | Switch between the project and session lists |
| `o` | Open a session for the selected project |
| `r` | List the past sessions of the selected project, then enter resumes one |
| `c` | Close the selected session. A second `c` confirms. |
| `s` | Snapshot |
| `R` | Restore |
| `q`, ctrl+c | Quit |
