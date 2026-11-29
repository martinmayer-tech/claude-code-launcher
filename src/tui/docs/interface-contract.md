# Interface contract: tui

## Go API

| Name | Use |
|------|-----|
| `Run(b Backend, in io.Reader, out io.Writer, motion bool) error` | Starts the program on the alternate screen and returns when the human quits. With motion false, the characters show static faces and no animation timer runs. |
| `New(b Backend, opts ...Option) Model` | Builds the model. Tests call it with a fake backend. Motion is off unless `WithMotion(true)` is passed. |
| `WithMotion(on bool) Option` | Lets the characters animate. |
| `AnimInterval`, `BlinkInterval` | The animation interval of 400 ms and the idle blink interval of 3 seconds. |
| `Backend` | The calls that the model makes. The `cli` component implements it. |
| `Project`, `Session`, `PastSession`, `UpdateState` | The row types that the backend returns. `UpdateState` holds `Done`, `Failed`, and a one-line `Text`. |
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
| `Update()` | Starts the update job and returns at once with a result line. |
| `UpdateStatus(since)` | Reports the update job that started at or after `since`. The model calls it on each refresh tick while its own update runs. |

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
| `u` | Update Claude Code. The status line asks first, because every session closes and reopens. A second `u` confirms and any other key cancels. |
| `q`, ctrl+c | Quit |

## Characters

| Character | Shows | Frames |
|-----------|-------|--------|
| Mochi, happy | A `running` session | `(｡•ᴗ•｡)`, and `(｡-ᴗ-｡)` for one tick every 3 seconds |
| Mochi, sleepy | A `waiting` session | `(－ω－) z`, `zZ`, `zZz` |
| Mochi, still | An `exited` session | `(-_-)`, dimmed, one frame |
| Mochi, dizzy | A `window-lost` or `unknown` session | `(×﹏×) ✦ ✧` and `(×﹏×) ✧ ✦` |
| Neko | A project that opens | `ฅ^•ﻌ•^ฅ` trots one column each tick along a lane of 8 columns |
| Hamu | A snapshot (storing) or a restore (releasing) | `(っ˘ω˘ς )`, `(っ◕ω◕ς )`, `(っ●ω●ς )`, in reverse for a restore |
| Piyo, egg | An update job that the model started and that still runs | `( ◯ )` rocks through `(◯  )`, `( ◯ )`, `(  ◯)` in the status line |
| Piyo, chick | An update job that finished with no failure | `( •ө• )` and `( •ө• )♪` for 4 animation ticks. With motion off, no chick shows. |
| Bye wave | A session that a close just ended | `(｡•ᴗ•｡)ﾉ`, `ﾉ゛`, `ﾉ`, then `(｡˘ᴗ˘｡)` dimmed, on a ghost row if the session left the list |

## Timers

- The blink timer fires every 3 seconds while a session runs. The blink lasts one animation tick.
- The animation timer fires every 400 ms while a character needs it. That covers a dizzy or waiting session, an update, a chick, an open, a snapshot, a restore, a wave, or a blink. At most one runs.
- With motion off, neither timer starts. The 2-second refresh stays.
