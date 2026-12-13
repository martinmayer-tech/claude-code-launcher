# Interface contract: cli

## Command line

`ccl [--json] <command> [args]`

| Call | Result |
|------|--------|
| `ccl --version` | Prints `ccl {version}`. Exit 0. |
| `ccl --version --json` | Prints `{"version":"{version}"}`. Exit 0. |
| `ccl` | On a terminal, opens the TUI. With `--json`, or when standard output isn't a terminal, prints the sorted command list. Exit 0. |
| `ccl tui [--no-motion]` | Opens the TUI. With `--no-motion` the characters show static faces. Exit 1 when standard output or input isn't a terminal. Exit 2 for another argument or `--json`. |
| `ccl --no-motion` | Opens the TUI with static faces, as `ccl tui --no-motion` does. |
| `ccl motion [on\|off]` | Prints the motion setting, or sets it. The `--no-motion` flag wins over the setting. Exit 2 for another argument. See `src/projects/docs/interface-contract.md`. |
| `ccl notify [on\|off]` | Prints the notify setting, or sets it. Exit 2 for another argument. See `src/projects/docs/interface-contract.md`. |
| `ccl --help`, `ccl -h`, `ccl help` | Prints the sorted command list. Exit 0. |
| `ccl {command} --help`, `ccl {command} -h`, `ccl help {command}` | Prints the page of the command: usage, description, flags, what it changes, and examples. Runs nothing. Exit 0. A help flag anywhere after the command name has the same effect, as in `ccl project add . --help`. |
| `ccl project add --help`, `ccl help project add` | Prints the page of the subcommand. The same holds for `list`, `rename`, `remove`, `set`, and `root`. |
| `ccl project` | Prints the `project` page. Exit 0. |
| `ccl help {topic}` | Prints a usage error for a topic that names no command. Exit 2. |
| `ccl doctor` | Prints one line per check with its level and a fix. Exit 0, or exit 1 if a check fails. A warning exits 0. |
| `ccl list` | Also lists each live Claude Code session that runs in a project folder and that no entry holds. The row is named `external-{pid}` and its text ends with `external`. `--json` adds `"external": true` to the row. The `cwd` must equal the project folder. |
| `ccl list`, waiting rows | The status reads `waiting 12m`, from the entry's `updatedAt` or the external `StatusUpdatedAt`. `--json` keeps `status` as `waiting` and adds `waitingSince` in RFC 3339 form. |
| `ccl list`, restart rows | A flagged exited entry reads `exited (restart)`. `--json` adds `"endedAtRestart": true`. |
| `ccl restore`, no job | Reopens each flagged session under the job lock. Prints `Reopened {name}` or `Not reopened {name}: {reason}`. `--json` lists them in `sessions`. |
| `ccl close {name}` | Also clears the restart flag of the entry. |
| `ccl list --prune` | Removes every exited session and prints `pruned {name}` for each. `ccl list` alone drops each exited session older than 7 days. See `src/sessions/docs/interface-contract.md`. |
| `ccl list`, `ccl close` | After the command, remove the launchers of ended sessions. A prune failure never fails the command. |
| `ccl doctor --json` | Prints `{"checks":[{"name","ok","status","detail","fix"}]}`. The `status` field reads `ok`, `warn`, or `fail`. The `ok` field is false only for `fail`. |
| `ccl install`, `ccl uninstall` | Place and sign the binary and remove files from an old hub install, or remove the binary and the data. See `src/install/docs/interface-contract.md`. |
| `ccl install` from a `dev` binary | Installs, prints a warning that names `scripts/install.sh`, and exits 0. |
| `scripts/install.sh [flags]` | Builds `ccl` with the newest tag as its version, then runs `ccl install {flags}`. Exit 1 when no tag exists or the tag is not a version. |
| `ccl probe terminal --out {file}` | Hidden. Writes the Automation probe result. See `src/install/docs/interface-contract.md`. |
| `ccl resume {project} [{id}]` | Lists past sessions, or resumes one. `{project}` is a project name and nothing else. A name with no project fails and names `ccl project add`. It follows the project's current Remote Control setting. See `src/resume/docs/interface-contract.md`. |
| `ccl open {project} [--name {name}]` | Opens a session in the project's folder. A name with no project fails and names `ccl project add`. Passes `--remote-control` only when the project has the setting on. See `src/sessions/docs/interface-contract.md`. |
| `ccl open --group {group}` | Opens one session in each project of the group, in the saved order, with each project's Remote Control setting. A failed open prints `ccl: {project}: {error}`, the rest still open, and the exit code is 1. An unknown or empty group exits 1. `--name` or a project argument with `--group` exits 2. With `--json`, prints `{"group","sessions","failures"}`. |
| `ccl list` | Lists the sessions with their reconciled status. See `src/sessions/docs/interface-contract.md`. |
| `ccl close {name}`, `ccl close --all` | Closes one session, or every session that has not exited. See `src/sessions/docs/interface-contract.md`. |
| `ccl snapshot`, `ccl restore` | Records and closes the running sessions, then reopens each one once. See `src/lifecycle/docs/interface-contract.md`. |
| `ccl update`, `ccl restart` | Start a launchd job that closes every session, upgrades Claude Code for `update`, and reopens the sessions in list order. Print the job id. See `src/lifecycle/docs/interface-contract.md`. |
| `ccl hub` | Removed. The command prints the unknown command error. |
| `ccl project add {path} [--name {name}]`, `ccl project list`, `ccl project rename {old} {new}`, `ccl project remove {name}`, `ccl project set {name} remote-control on|off`, `ccl project root [path]` | Adds, lists, renames, removes, or sets up a project: a local folder that Claude Code trusts. `add` saves the project. When Claude Code does not trust the folder, it asks `Open Claude Code in {folder} to accept the trust prompt? [y/N]` on a terminal. On yes, it opens a Terminal window that runs `claude` in the folder, reads the trust flag every 2 seconds for up to 2 minutes, and then saves the project. With `--json`, with no terminal, or on any other answer, it opens no window and fails with the trust error. Its default name joins the path below the projects folder with hyphens. `root` prints or saves that folder. `list` shows a `BRANCH` column with `*` when dirty, and `--json` adds `branch` and `dirty`. Run `ccl open {name}` to start a session. See `src/projects/docs/interface-contract.md`. |
| `ccl group add {group} {project}...`, `ccl group list [--json]`, `ccl group remove {group}` | Saves, lists, or removes a project group. `add` refuses a taken group name and each unknown project, names each one, and saves nothing. Exit 1 for those and for an unknown group. Exit 2 for a bad name or argument count. See `src/projects/docs/interface-contract.md`. |
| `ccl repos` | Removed. `ccl project list` replaces it. The command prints the unknown command error. |
| `ccl nope` | Prints a usage error and `Run 'ccl --help'` to stderr. Exit 2. |

`--json` works in any position. With `--json`, an error is `{"error":"..."}` on stderr. A usage error adds a `hint` field. With `--json`, a help page prints as `{"name","usage","description","flags","changes","examples"}`.

A usage error prints `ccl: {message}` and then `Run 'ccl {command} --help'` to stderr. The pointer names the command that failed, or `ccl --help` when the command is unknown. A runtime failure prints no pointer.

## TUI clipboard

| Call | Result |
|------|--------|
| `tuiBackend.Copy(text)` | Runs `/usr/bin/pbcopy` with `text` on stdin. A failure returns an error that starts `pbcopy:`. |
| `tuiBackend.Paste()` | Runs `/usr/bin/pbpaste` and returns its output. A failure returns an error that starts `pbpaste:`. |

Neither call uses a shell or builds an argument from the text.

## Exit codes

| Code | Meaning |
|------|---------|
| 0 | Success |
| 1 | Runtime failure, or a failed doctor check |
| 2 | Usage error |

## Go API for later steps

| Name | Use |
|------|-----|
| `Register(Command)` | Add a command from `init`. Panics on an empty or duplicate name. `Hidden` keeps the command out of the help. Every registered command needs a page in `helpPages`, and a test fails without one. |
| `RegisterCheck(Check)` | Add a doctor check from `init`. Panics on an empty or duplicate name. |
| `CheckError`, `Warn(msg, fix)`, `Fail(msg, fix)` | Return from `Check.Run` to report a level and a fix. Any other error counts as `fail`. |
| `Context.Print(human, v)` | Print text, or `v` as JSON when `--json` is set. |
| `UsageErrorf(format, ...)` | Return from a command to exit 2. |
| `ErrReported` | Return after the command printed its own failure. Exit 1. |
| `Version` | Set at build time with `-ldflags "-X .../src/cli.Version=x.y.z"`. Defaults to `dev`. |

## TUI focus

| Call | Result |
|------|--------|
| `tuiBackend.Focus(name)` | Reads the registry entry by name and calls `Focus` on the terminal with its window id. It returns `Brought session {name} to the front.` An unknown name wraps `registry.ErrNotFound`. An entry with no window id returns an error that names the session. |

## TUI git state

| Call | Result |
|------|--------|
| `tuiBackend.GitStates(paths)` | Runs `git --no-optional-locks -c core.fsmonitor=false -C {path} status --porcelain=v2 --branch --untracked-files=no` for each folder at once, with a 2-second timeout. It removes `GIT_DIR`, `GIT_WORK_TREE`, and `GIT_INDEX_FILE`. A folder that fails has no entry. |

## TUI external sessions

| Call | Result |
|------|--------|
| `tuiBackend.Sessions()` | Also returns each external session of a project folder with `External` and `PID` set. A failure to read the files or the projects adds no row. A waiting row holds `WaitingSince`. |
| `tuiBackend.FocusExternal(pid)` | Runs `ps -o tty= -p {pid}`, lists the Terminal windows, and calls `Focus` on the window with that tty. It returns `Brought session external-{pid} to the front.` A pid with no tty or no matching window returns an error that names the session. |
| `ccl close external-{pid}` | Returns `{name} is a session ccl did not open. ccl cannot close it` when no entry holds the name. |

## TUI notification

| Call | Result |
|------|--------|
| `tuiBackend.NotifyEnabled()` | Reads the `notify` setting on each call. A store that can't be read returns true. |
| `tuiBackend.Notify(title, text)` | Runs `/usr/bin/osascript` with a fixed script that uses `on run argv`. The title and text follow `--` as arguments. The script holds no caller text. A failed run returns an error that starts `notification:`. |

## TUI session removal

| Call | Result |
|------|--------|
| `tuiBackend.DropOld()` | Reconciles the registry and removes each exited entry older than 7 days. The TUI calls it once, before its first load. |
| `tuiBackend.Forget(name)` | Removes the entry when it reads `exited` and returns `removed {name}`. Any other status returns an error that names the status. An unknown name wraps `registry.ErrNotFound`. |
