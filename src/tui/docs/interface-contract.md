# Interface contract: tui

## Go API

| Name | Use |
|------|-----|
| `Run(b Backend, in io.Reader, out io.Writer, motion bool, version string) error` | Starts the program on the alternate screen and returns when the human quits. With motion false, the characters show static faces and no animation timer runs. The version goes into the header. |
| `New(b Backend, opts ...Option) Model` | Builds the model. Tests call it with a fake backend. Motion is off unless `WithMotion(true)` is passed. |
| `WithMotion(on bool) Option` | Lets the characters animate. |
| `WithVersion(v string) Option` | Sets the version that the header shows. |
| `WithPlain(on bool) Option` | Turns plain mode on or off. `New` turns it on when `NO_COLOR` holds any value. |
| `AnimInterval`, `BlinkInterval` | The animation interval of 400 ms and the idle burst interval of 8 seconds. |
| `Backend` | The calls that the model makes. The `cli` component implements it. |
| `Project`, `Session`, `PastSession`, `UpdateState` | The row types that the backend returns. `Session.WaitingSince` is the start of a wait, or zero when it is not known. `UpdateState` holds `Done`, `Failed`, and a one-line `Text`. |
| `RefreshInterval` | The refresh interval, 2 seconds. |
| `GitState` | The `Branch` and `Dirty` state of one project folder. |
| `GitInterval` | The git read interval, 10 seconds. |

## Dev tools

| Name | Use |
|------|-----|
| `TestCaptureFrames` | Writes each TUI state as `{prefix}-{state}.ansi` when `CCL_CAPTURE_DIR` and `CCL_CAPTURE_PREFIX` are set. |
| `scripts/render-tui-images.sh {capture dir} {output dir}` | Renders each `.ansi` capture to a PNG file of 900 by 560 pixels. A `light-*` or `*-light-*` file gets the `github` theme and a white background. It exits 1 on a failure and 2 on wrong arguments. `--help` shows the usage and the known glyph gap. |

## Backend

| Call | Use |
|------|-----|
| `Projects()` | Returns the projects with their Remote Control setting. |
| `Sessions()` | Returns the reconciled sessions with their status. |
| `GitStates(paths)` | Returns the git state of each folder that has a branch. The model calls it in a command after each load and on each git tick. |
| `PastSessions(project)` | Returns the past sessions of a project. |
| `Open(project)` | Opens a session and returns a result line. |
| `Resume(project, id)` | Resumes a past session and returns a result line. |
| `Close(name)` | Closes a session and returns a result line. |
| `Focus(name)` | Brings the Terminal window of a running or waiting session to the front and returns a result line. |
| `FocusExternal(pid)` | Brings the Terminal window of an external session to the front by the tty of its pid and returns a result line. |
| `DropOld()` | Removes each exited session older than 7 days. The model calls it once, before the first load. |
| `Forget(name)` | Removes the entry of one exited session and returns a result line. |
| `NotifyEnabled()` | Reports whether the notify setting is on. The model asks before each notification. |
| `Notify(title, text)` | Shows one macOS notification. |
| `Snapshot()` | Records and closes the running sessions and returns a result line. |
| `Restore()` | Reopens the recorded sessions, or the ones a restart ended, and returns a result line. |
| `AddProject(path, name)` | Checks that Claude Code trusts the folder and saves the project. Opens no window. Returns a result line. For an untrusted folder, the error wraps `ErrNotTrusted`. |
| `AddProjectAfterTrust(path, name)` | Opens Claude Code in the folder, waits up to 2 minutes for the trust flag, and saves the project. Returns when the wait ends. |
| `DefaultName(path)` | Returns the name that `ccl project add` gives the folder at `path`. |
| `RemoveProject(name)` | Deletes the project entry. Leaves the folder and every session alone. |
| `RenameProject(oldName, newName)` | Renames a project in place. |
| `SetRemoteControl(name, on)` | Writes the Remote Control setting of a project. |
| `Update()` | Starts the update job and returns at once with a result line. |
| `UpdateStatus(since)` | Reports the update job that started at or after `since`. The model calls it on each refresh tick while its own update runs. |
| `Copy(text)` | Writes `text` to the system clipboard. The model calls it when a drag ends. |
| `Paste()` | Returns the text on the system clipboard. The model calls it on `ctrl+v` in a prompt. |

## Keys

| Key | Action |
|-----|--------|
| up, down | Move the selection in the focused pane |
| tab | Switch between the project pane and the session pane |
| `enter` in the project pane, `o` | Open a session for the selected project |
| `enter` in the session pane | On a running or waiting session, bring its window to the front through `Focus`. On any other status, show a status line that names `r`. |
| `r` | List the past sessions of the selected project, then enter resumes one |
| `a` | Add a project. A path prompt comes first, then a name prompt filled by `DefaultName`. If that call fails, the prompt opens empty below the error. `esc` cancels. |
| `d` | Remove the selected project. The status line asks first. `y` confirms and any other key cancels. The project's sessions keep running. |
| `e` | Rename the selected project from a name prompt filled with its name |
| `t` | Turn Remote Control on or off for the selected project |
| `/` | Filter the projects by name as you type. `enter` keeps the filter and `esc` clears it. |
| `?` | Show every key. `?` or `esc` closes the view. |
| `c` | Close the selected session. A second `c` confirms. |
| `s` | Snapshot |
| `R` | Restore |
| `u` | Update Claude Code. The status line asks first, because every session closes and reopens. A second `u` confirms and any other key cancels. |
| `q`, ctrl+c | Quit |

## Paste and copy

- A paste event inserts its text at the cursor of the open prompt and drops every newline. With no prompt open, the model ignores it.
- `ctrl+v` in a prompt reads the clipboard through `Backend.Paste` and inserts the text the same way. A read error shows on the status line.
- A left press starts a selection. Motion with the button down moves the other end. The selection runs in reading order over the plain text of the screen, and it draws in reverse video.
- A release off the anchor calls `Backend.Copy` with the selected text, each line trimmed of trailing spaces. The status line then reads `{n} characters copied`, or `1 character copied`.
- A press and release on one cell copies nothing and selects the row, as a click does. A drag restores the pane focus and the row cursors from before the press.
- Any key press clears a shown selection. No key copies text, and `c` still closes a session.
- A selection works in every view: the panes, the help view, the past-session list, the prompts, and the footer. A selection across the two panes copies the text of both.

## Layout

- At 80 columns or more, the project pane sits left of the detail pane. Below 80, the detail pane sits below. A width of 0 counts as 100.
- The project pane lists each project with its session count. The count is the number of sessions whose `Repo` equals the project's `Path`.
- A project row shows the branch after the name in the dim colour, then `*` when dirty, as in `main *`. The branch ends with `…` when it does not fit, and goes when fewer than 2 columns remain. The name keeps priority.
- The detail pane shows the selected project's folder, Remote Control setting, and sessions. Sessions that match no project follow under `Other sessions`.
- A project row with waiting sessions shows `! {n}` before its session count, in the amber of the waiting badge.
- The footer shows the keys of the focused pane. When any session waits, it ends with `{n} waiting`. The footer drops keys before it drops that total. The help view shows every key.
- `x` in the session pane on an `exited` session asks `remove {name}? press x again to confirm, any other key cancels`. A second `x` calls `Forget`. On any other status the status line names the status and no call runs. `x` in the project pane does nothing.
- A `Session` with `External` set shows the label `external` after its badge. `enter` on it calls `FocusExternal` with its `PID`. `c`, `x`, and `r` on it show `{name} is a session ccl did not open. ccl cannot {close|remove|resume} it` and call nothing.
- The first load calls `DropOld` before it loads the lists. A refresh tick never calls it, and a failed drop never stops the load.
- At the first load only, a `Session` with `EndedAtRestart` sets the status line to `{n} sessions ended at the last restart. Press R to reopen them.` One session reads in the singular.
- While a restore runs, the model ignores `R`.
- A session that changes to `waiting` sends one notification through `Notify`. The first load and a session that stays `waiting` send none. The model calls `Notify` only when `NotifyEnabled` returns true. A failed call shows in the status line. The text reads `Session {name} in project {project} waits for you`, or `Session {name} waits for you` when no project holds the folder.
- The view sets the cell-motion mouse mode. A left click selects the row under the pointer and focuses its pane. A drag selects text instead. A click inside a pane focuses it. The wheel moves the cursor of the pane under the pointer.

## Colour

- The theme in `theme.go` holds every colour as a dark and a light value. The model starts with the dark theme.
- After the program starts, `Init` asks the terminal for its background colour. A light answer switches the theme. A terminal that does not answer keeps the dark theme.
- The header reads `ccl {version} · {n} projects · {k} running`. The counts ignore the filter.
- The focused pane draws its border in the accent colour. The other pane draws it muted.
- The selected row draws as a bar across the pane.
- A status draws as a badge. `running` draws on green, `waiting` on amber, and `exited` on grey. Any other status draws muted.
- A waiting badge holds the text of `WaitText(since, now)`, such as `waiting 12m`. A zero start gives `waiting`. The clock is `WithClock`, `time.Now` by default.
- The footer draws key names in the accent colour and labels muted.
- If `NO_COLOR` holds any value, the screen holds no colour code and keeps its layout. Bold and reverse stay, and the bar draws in reverse.

## Characters

| Character | Shows | Frames |
|-----------|-------|--------|
| Mochi, happy | A `running` session | `(｡•ᴗ•｡)` at rest. Each burst plays one idle action of 6 poses: blink, bounce, glance, yawn, or stretch. |
| Mochi, sleepy | A `waiting` session | A loop of 6 poses from `(－ω－) z` to `zZz`. Each pass ends with a snore, a dream, or a twitch. |
| Mochi, still | An `exited` session | `(-_-)`, dimmed, one frame |
| Mochi, dizzy | A `window-lost` or `unknown` session | A loop of 4 poses with twinkling sparks and spinning eyes. Each pass ends with a stagger, a spin, or a flop. |
| Neko | A project that opens | `ฅ^•ﻌ•^ฅ` trots one column each tick along a lane of 8 columns, in place of the session count |
| Hamu | A snapshot (storing) or a restore (releasing) | 6 poses from `(っ˘ω˘ς )` to `(っ●ω●ς )` with growing cheeks, in reverse for a restore |
| Piyo, egg | An update job that the model started and that still runs | `( ◯ )` rocks through 6 poses and cracks more each time, in the status line |
| Piyo, chick | An update job that finished with no failure | 6 poses from `( •ө• )` to `( -ө- )` with a hop and a note, for 6 animation ticks. With motion off, no chick shows. |
| Bye wave | A session that a close just ended, or that changed to `exited` | 6 poses of `(｡•ᴗ•｡)ﾉ` with a raised arm, then `(｡˘ᴗ˘｡)` dimmed, on a ghost row if the session left the list |
| Falling asleep | A session that changed from `running` to `waiting` | 5 poses from `(｡•ᴗ•｡)` to `(－ω－) z` |
| Waking | A session that changed from `waiting` to `running` | 5 poses from `(－ω－) zZz` to `(｡•ᴗ•｡)` |

Each pose pairs the one-line face with a sprite of 6 lines by 15 columns. The sprites use ASCII glyphs. A row picks its pose with a hash of the session name, so rows move out of step. A transition plays on a row once, when a refresh changes its status. The first refresh and motion off play none.

## Sprite

- The detail pane shows one sprite above the folder line. It shows the pose of the session under the cursor.
- While Hamu stores or releases, or Piyo rocks or hatches, the pane shows that sprite instead.
- The pane shows no sprite below 24 rows or 80 columns, before the first size message, or with no session under the cursor.

## Timers

- The blink timer fires every 8 seconds while a session runs. Each firing starts a burst of 7 animation ticks.
- The git timer fires every 10 seconds, with or without motion. Each firing reads the git state in a command.
- The animation timer fires every 400 ms while a character needs it. At most one runs. A character needs it during any of these:
  - A dizzy or waiting session.
  - An update, a chick, or an open.
  - A snapshot or a restore.
  - A wave, a transition, or a burst.
- With motion off, neither character timer starts. The 2-second refresh and the git timer stay.
