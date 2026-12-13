# User guide

> Living document. Describes how to install, check, and recover `ccl`.

Last updated: 0000121-reopen-sessions-after-a-restart

`ccl` opens Claude Code sessions in visible Terminal windows. Remote Control is off until you turn it on for a project. You then drive that project's sessions from the Claude phone app. This guide covers setup, health checks, the security model, and recovery.

## Read the help

Every command answers `--help` and `-h`. Run `ccl help {command}` for the same page. `ccl --help` lists the commands.

Each page holds a usage line, a description, the flags, what the command changes, and examples. The page for `ccl project add` says when the command opens a window. The pages for `close`, `update`, `restart`, `snapshot`, `restore`, and `uninstall` name the windows they close or change.

A help flag among other arguments shows the page and runs nothing. `ccl project add . --help` adds no project and opens no window. `ccl project` with no subcommand prints the `project` page. After a usage error, `ccl` prints one message and `Run 'ccl {command} --help'` to stderr and exits 2.

## Install

Run the install script from the repo.

```sh
scripts/install.sh
```

The script does these steps:

1. Reads the newest tag with `git describe --tags --abbrev=0`.
2. Drops the leading `v` and builds `ccl` with the result as its version.
3. Runs `ccl install` and passes on your flags.

If the checkout has no tag, the script stops. Run `git fetch --tags`, then run it again. If the newest tag is not a version such as `v1.2.3`, the script also stops.

A plain `go build` gives a binary that reports `ccl dev`. `ccl install` still installs that binary, and it prints a warning that names the script.

Install does these steps:

1. Copies the binary to `~/.local/bin/ccl`.
2. Signs the copy with `codesign`.
3. Removes files and the session entry of an earlier hub install, if any exist.
4. Tests the Terminal Automation grant from two places.

Add `~/.local/bin` to your `PATH` if it is not there. Add this line to `~/.zshrc`:

```sh
export PATH="$HOME/.local/bin:$PATH"
```

### Signing

Install signs the binary ad hoc by default. An ad-hoc signature names no certificate, so it changes with each build. macOS may then ask for the Automation grant again.

To keep one identity, set `CCL_SIGN_ID` to the name of a signing certificate in your keychain.

```sh
CCL_SIGN_ID="Developer ID Application: Your Name (TEAMID)" scripts/install.sh
```

Install accepts letters, digits, spaces, and `. _ ( ) @ : -` in the identity. It stops with exit code 2 on any other character.

### The Automation prompts

macOS asks once for each place that controls Terminal. Install triggers both prompts so that you answer them in one sitting. Click **OK** or **Allow** on each.

| Place | What runs there |
|-------|-----------------|
| A Terminal window | `ccl probe terminal` in a window that `ccl` opens |
| A launchd job | A one-off job with `RunAtLoad` |

If you want install to skip the probes, pass `--no-probe`.

## Projects

A `ccl` project is a local folder that Claude Code trusts. It differs from Projects in the Claude apps. Claude Code asks you to trust a folder the first time it runs there. If Claude Code does not trust the folder yet, `ccl project add` offers to open Claude Code there for you.

| Command | What it does |
|---------|--------------|
| `ccl project add {path}` | Saves the folder as a project. `--name {name}` sets another name. If Claude Code does not trust the folder, it asks whether to open Claude Code there. |
| `ccl project root [path]` | Prints the projects folder. With a path, saves that folder first. |
| `ccl project list` | Lists each project with its git branch and its folder. |
| `ccl project rename {old} {new}` | Renames the project and updates its groups. The folder, the setting, and the sessions stay as they are. |
| `ccl project remove {name}` | Forgets the project and drops it from its groups. The folder stays. |
| `ccl project set {name} remote-control on` | Turns Remote Control on for the project. Use `off` to turn it off again. |

`ccl project add` reads `~/.claude.json`. It refuses a folder whose own entry lacks `hasTrustDialogAccepted: true`. A trusted parent folder does not count. If the file or the `projects` key is missing, the command fails and names both.

On a terminal, an untrusted folder leads to the question `Open Claude Code in {folder} to accept the trust prompt? [y/N]`. If you answer `y`, `ccl` opens a Terminal window that runs `claude` in the folder. Accept the prompt there. `ccl` reads the file every 2 seconds for up to 2 minutes and then adds the project. If the folder is still untrusted after 2 minutes, the command fails and names the folder. `ccl` never writes `~/.claude.json`, and the window is not a session. With `--json`, or with no terminal, the command asks nothing and fails as before.

The command prints `ccl open {name}` as the next step. Each project lives in `~/Library/Application Support/ccl/projects/{name}/`.

`ccl project list` shows the branch of each folder under `BRANCH`. A `*` after the branch marks uncommitted changes to tracked files. Untracked files do not count. A detached head shows the short commit hash. The column stays blank for a folder with no repository, or when `git` takes more than 2 seconds. With `--json`, each project holds `branch` and `dirty`.

### Default project names

The projects folder is `~/d` until you set another with `ccl project root {path}`. The path must be a folder that exists.

| Folder you add | Default name |
|----------------|--------------|
| `~/d/ravintio/zero` | `ravintio-zero` |
| `~/d/solo` | `solo` |
| `~/code/app`, outside the projects folder | `app` |

Pass `--name {name}` to choose another name. If the default name holds a space or another unsafe character, the add fails until you pass `--name`. The add also fails if another project holds the name. Projects that you added earlier keep their names.

`ccl` keeps the setting in `~/Library/Application Support/ccl/root`. If that file doesn't hold exactly one absolute path, a command that needs it fails and names the file. Run `ccl project root {path}` to replace it, or delete the file.

### Open a project

Run `ccl open {name}` or `ccl resume {name}` with the name of a project. Run `ccl project list` to see the names. A name must match a project exactly. A path, a short form, or a folder that you did not add fails. If no project has the name, the error names `ccl project add`.

Before version 0.15.0, `ccl` searched the roots in `~/.ccl/repos.json`, or `~/d`, and `ccl repos` listed the result. Both are gone. `ccl project list` replaces `ccl repos`. If the old file still exists, `ccl` ignores it and nothing deletes it. Delete it by hand, then run `ccl project add` for each folder you open.

### Remote Control for a project

Remote Control is off for every project until you turn it on. Run `ccl project set {name} remote-control on`. The next `ccl open`, `ccl resume`, or `ccl restore` for that folder passes `--remote-control`. A session that already runs keeps the setting it started with.

A resume follows the project's current setting, not the setting of the old session. A folder that is not a project opens with Remote Control off. `ccl project list` shows the setting. `ccl list` shows an `RC` column for each session.

### Project groups

A group is a named list of projects that you open with one command.

| Command | What it does |
|---------|--------------|
| `ccl group add {group} {project}...` | Saves the projects as a group, in the order you give them. |
| `ccl group list` | Lists each group with its projects. `--json` prints them as one object. |
| `ccl group remove {group}` | Removes the group. The projects stay. |
| `ccl open --group {group}` | Opens one session in each project of the group, in order. |

A group name follows the same rule as a project name. `ccl group add` refuses a taken group name and an unknown project. It names each one and saves nothing. To change a group, remove it and add it again.

`ccl open --group` uses each project's Remote Control setting. If a session fails to open, the command prints the project and its error. It still opens the rest, then exits 1. The flag takes no project name and no `--name`.

If you remove the last project of a group, the group stays in the list. `ccl open --group` then fails for that group.

## The TUI

Run `ccl` with no arguments, or `ccl tui`, in a terminal. The screen has two panes. The left pane lists your projects, each with its session count. The right pane shows the selected project: its folder, its Remote Control setting, and its sessions with their status. Sessions that belong to no project follow under **Other sessions**. Below 80 columns, the panes stack. The session list refreshes every 2 seconds.

Each project row shows the git branch of its folder, as in `demo main *`. The `*` marks uncommitted changes to tracked files. A long branch name ends with `…`. The branch refreshes every 10 seconds.

You can also click a row to select it and focus its pane, and scroll with the mouse wheel.

To copy text, drag over it with the left mouse button. The selection shows in reverse video, and the text goes to the clipboard when you release the button. The status line shows `{n} characters copied`. A drag works on any text in any view, and it leaves the selected row alone. A click with no drag still selects a row.

To paste, press Cmd+V in a prompt. If your terminal sends no paste event, press `ctrl+v` and the TUI reads the clipboard. Pasted text drops its line breaks.

The TUI uses one palette. After it starts, it asks your terminal for its background colour and picks a dark or light variant. The top line shows the version, the number of projects, and the number of running sessions. The focused pane has an accent border, and the selected row is a bar. Each session status shows as a badge: green for `running`, amber for `waiting`, and grey for `exited`. Set `NO_COLOR` to any value to draw no colour. The layout stays the same.

A waiting badge shows how long the session has waited, as in `waiting 12m`. Below a minute, the time reads `<1m`. After that, it shows the largest whole unit, rounded down. `ccl list` shows the same text in its status column, and `ccl list --json` adds `waitingSince` to each waiting session. For a session that `ccl` did not open, the wait comes from the session file of Claude Code. A session with no known start reads `waiting`.

| Key | Action |
|-----|--------|
| up, down | Move the selection in the focused pane |
| tab | Switch between the project pane and the session pane |
| `enter` in the project pane, `o` | Open a session for the selected project |
| `enter` in the session pane | Bring the Terminal window of a running or waiting session to the front. This includes an external session. On an ended session, the status line tells you to press `r`. |
| `r` | List the past sessions of the selected project. Enter resumes the selected one and esc returns. |
| `a` | Add a project. Type the folder path and press enter. Then confirm or edit the name, which starts as the default name of `ccl project add`, and press enter. Esc cancels. If Claude Code does not trust the folder, the status line offers to open Claude Code there. Press enter again to open it. The TUI then waits up to 2 minutes for you to accept the prompt and adds the project. Any other key cancels. |
| `d` | Remove the selected project. The status line asks first. Press `y` to confirm. Any other key cancels. Its sessions keep running. |
| `e` | Rename the selected project |
| `t` | Turn Remote Control on or off for the selected project |
| `/` | Filter the projects by name as you type. Enter keeps the filter and esc clears it. |
| `?` | Show every key. Press `?` or esc to close the view. |
| `c` | Close the selected session. Press `c` again to confirm. Any other key cancels. |
| `x` | Remove the selected session from the list. Only an exited session goes. The status line asks first. Press `x` again to confirm. Any other key cancels. |
| `s` | Snapshot the running sessions |
| `R` | Restore the snapshot. With no snapshot job, reopen the sessions that a restart ended |
| `u` | Update Claude Code. The status line asks first, because every session closes and reopens. Press `u` again to confirm. Any other key cancels. |
| `q` | Quit. Running sessions stay open. |

Exited sessions do not stay forever. `ccl list` and the first load of the TUI drop each exited session that is more than 7 days old. Run `ccl list --prune` to remove every exited session at once. It prints `pruned {name}` for each one. A session of any other status is never removed.

### Sessions that a restart ended

A crash or a forced reboot takes no snapshot. `ccl` marks each session that was live before the last boot and has since exited. At the first load, the TUI status line reads `{n} sessions ended at the last restart. Press R to reopen them.` `ccl list` shows such a session as `exited (restart)`, and `ccl list --json` adds `"endedAtRestart": true`.

Press `R` or run `ccl restore` to reopen them. If a snapshot job waits, `ccl` restores that job instead. Each marked session resumes in the project whose folder it ran in. The output holds one line for each session. A session with no session id or no matching project keeps its mark, and the line says why.

Closing a marked session removes its mark. `ccl` also drops a marked session after 7 days, as it does any exited session.

### Sessions that ccl did not open

`ccl list` and the TUI also show a live Claude Code session that you started by hand in the folder of a project. The row reads `external-{pid}` and carries the label `external`. Its status is `running` or `waiting`. `ccl list --json` adds `"external": true` to the row.

A session in a subfolder of a project does not show. Press `enter` on an external row to bring its window forward. `ccl` finds the window by the tty of the process. `c`, `x`, and `r` refuse an external row with a message in the status line, and `ccl close` refuses its name. `ccl` never writes an external session to the registry.

Each session row starts with a character that shows its state.

| Character | Shows |
|-----------|-------|
| Mochi smiles `(｡•ᴗ•｡)` and every few seconds blinks, bounces, glances, yawns, or stretches | The session runs |
| Mochi sleeps `(－ω－) zZz`, and now and then snores or dreams | The session waits for your input |
| Mochi falls asleep, then wakes with `(｡•ᴗ•｡)!` | The session starts to wait, then runs again |
| Mochi rests `(-_-)` | The session ended |
| Mochi is dizzy `(×﹏×) ✦ ✧` | The session lost its window, or `ccl` can't tell its state |
| Neko `ฅ^•ﻌ•^ฅ` trots along the project row | A session opens |
| Hamu `(っ˘ω˘ς )` puffs its cheeks in the status line | A snapshot stores sessions, or a restore releases them |
| Piyo `( ◯ )` rocks in the status line, then hatches `( •ө• )` | An update that you started with `u` runs, then ends |
| Mochi waves `(｡•ᴗ•｡)ﾉ゛` and fades | A close ended the session, or it exited |

Each row moves on its own timing, so the rows don't move in step. A window of 24 rows and 80 columns or more adds a larger sprite to the right pane. It shows the selected session's character above the folder. The sprite shows Hamu or Piyo instead while a snapshot, a restore, or an update runs.

Run `ccl --no-motion` or `ccl tui --no-motion` to show static faces. Run `ccl motion off` to keep them static every time, and `ccl motion on` to animate again. `ccl motion` prints the setting. The flag wins over the setting. The animation timer runs only while a character moves. With motion off, no timer runs.

A project row with a waiting session shows `! {n}` before its session count, and the footer ends with `{n} waiting`. When a session changes to `waiting`, the TUI also sends one macOS notification that names the session and its project. The first load sends none, and a session that stays `waiting` sends no second one. Run `ccl notify off` to turn the notification off and `ccl notify on` to turn it on again. `ccl notify` prints the setting. A missing setting means on. The first notification may ask you to allow notifications from Script Editor in System Settings.

If you pipe the output, or you pass `--json`, `ccl` with no arguments prints the help. `ccl tui` needs a terminal and fails without one. `ccl --help` always prints the help. No `ccl` command waits on a terminal colour query. Only the TUI asks the terminal when it starts.

## Check health

Run `ccl doctor`. Each check reports one of three levels.

| Level | Meaning | Exit code |
|-------|---------|-----------|
| `ok` | The check passed. | 0 |
| `warn` | Something is off, but `ccl` still works. | 0 |
| `fail` | `ccl` cannot work until you fix it. | 1 |

Each check that is not `ok` prints a fix. Run `ccl doctor --json` to read the same result as data. Each check has `name`, `status`, `detail`, and `fix`.

| Check | What it tests |
|-------|---------------|
| `platform` | The Mac runs macOS. |
| `claude-code` | The Homebrew cask `claude-code@latest` or `claude-code` exists, and `claude --version` runs. |
| `claude-auth` | `claude auth status` reports a login. The detail reads `logged in with claude.ai`, or the first output line if the JSON lacks the field. |
| `remote-control` | `claude --help` lists `remote-control`. |
| `automation-terminal-window` | A Terminal window can control Terminal. |
| `automation-launchd` | A launchd job can control Terminal. |
| `sleep-assertion` | Something keeps the Mac awake. |
| `window-restore` | Terminal does not restore old windows beside the ones `ccl` reopens. |
| `install` | The binary exists, and `~/.local/bin` is on the `PATH`. |

The `remote-control` and `window-restore` checks rest on behaviour that Anthropic and Apple do not document. They report `warn` and never `fail`.

## Uninstall

Run `ccl uninstall`. It removes any hub files from an earlier install, the binary, and the data folder at `~/Library/Application Support/ccl`. It then removes each empty folder that install made.

The data folder holds your session registry and your projects. To keep them, run `ccl uninstall --keep-data`.

Uninstall refuses while an update or restart job is open. Wait for the job to end, or see the recovery section.

## Security model

Remote Control lets the Claude phone app drive a session that runs on your Mac. `ccl` leaves it off until you turn it on for a project. Read Anthropic's current Remote Control documentation for the full details. These points matter most for `ccl`.

- The session runs on your Mac. Your files and tools stay there.
- Your Mac connects outward to Anthropic. Remote Control needs no inbound port.
- Anyone who signs in to your claude.ai account can drive your sessions. Protect that account with a strong password and two-factor sign-in.
- A session has your user rights. It can read and change any file you can.
- Claude Code still asks before it runs a tool outside the allowlist. You answer on the phone.

### What `ccl` stores

- Group files in `~/Library/Application Support/ccl/groups/`, each with a list of project names.
- Session names, folders, and ids in `~/Library/Application Support/ccl/sessions.json`, with mode `0600`.
- Launcher scripts with mode `0700`. They hold no token.
- Probe files that hold a status and a short note. Each probe deletes its file.

`ccl` stores no token and no password.

## Lid closed on battery

A Mac sleeps when you close the lid on battery power. Sessions stop while it sleeps, and the phone loses its way in. No setting in `ccl` changes this.

| Situation | Result |
|-----------|--------|
| Lid open, any power | `caffeinate -s` keeps the Mac awake on AC power. |
| Lid closed, on AC power, with an external display | The Mac stays awake in clamshell mode. |
| Lid closed, on battery | The Mac sleeps. |

To keep sessions alive, leave the lid open or use AC power with an external display. Run `caffeinate -s` in a Terminal window to keep the Mac awake while it charges. The `sleep-assertion` check warns when nothing holds the Mac awake.

## Recovery

### A doctor check fails

Read the `fix` line. Then run `ccl doctor` again.

| Check | Fix |
|-------|-----|
| `claude-code` | `brew install --cask claude-code@latest` |
| `claude-auth` | `claude auth login` |
| `remote-control` | `brew upgrade --cask claude-code@latest`, then `claude auth login` |
| Any `automation-` check | Open System Settings, then **Privacy & Security**, then **Automation**. Allow `ccl` to control Terminal. |
| `sleep-assertion` | `caffeinate -s` |
| `window-restore` | `defaults write com.apple.Terminal NSQuitAlwaysKeepsWindows -bool false` |
| `install` | `ccl install` |

If an Automation prompt never appeared, run `ccl install` again. If you clicked **Don't Allow**, change it in the Automation list.

### An old hub window or agent remains

The hub no longer exists. Run `ccl install` or `ccl uninstall` to stop the old supervisor and delete its files and its session entry. A hub window that stays open appears in the next snapshot as an ordinary session.

### Sessions did not come back after an update

Run `ccl restore`. It reopens each session once from the last snapshot. Run `ccl list` to see each session and its status.

### A job looks stuck

An update or restart job writes `job.json` and a log in `~/Library/Application Support/ccl/logs`. Read the newest log first. If the job process has ended, run `ccl restore`. The job lock clears when its process ends.

### Start again from nothing

Run `ccl uninstall`, then `ccl install`. Add `--keep-data` to uninstall to keep your sessions and repo list.
