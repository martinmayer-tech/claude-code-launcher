# Decisions Index

> Living document. Index of all ADRs across all features. Updated after every pipeline run.
> Do not archive this file. Update it in place.

Last updated: 0000131-restart-mark-survives-a-failed-check

## All Architecture Decision Records

| ADR | Title | Feature | Status | Summary |
|-----|-------|---------|--------|---------|
| ADR-0000001 | Build ccl in Go with the standard library only | 0000002-scaffold-and-gates | amended | No third-party module, so the audit surface stays small. ADR-0000028 allows the three TUI modules. |
| ADR-0000002 | Register commands and checks from init functions | 0000002-scaffold-and-gates | active | A step adds a file and edits no shared list. |
| ADR-0000003 | The registry component owns sessions.json | 0000006-session-registry | active | One owner and one API for the session file. |
| ADR-0000004 | Write sessions.json through a temp file under an flock lock | 0000006-session-registry | active | A crash keeps the old file and writers lose no entry. |
| ADR-0000005 | Run fixed AppleScript files and pass values through argv | 0000004-terminal-adapter | active | User text never enters AppleScript source. |
| ADR-0000006 | Run Claude Code through a private launcher script | 0000004-terminal-adapter | active | Terminal runs only a `0700` script that quotes every value. |
| ADR-0000007 | Read only the head and tail of a transcript | 0000014-resume-session | active | The reader takes the folder from the records and the title from the first and last 64 KiB. |
| ADR-0000008 | Retry a failed resume once with --settings | 0000014-resume-session | active | A resume that exits within 10 seconds retries once, then fails. |
| ADR-0000009 | The repos component owns the repo config | 0000008-repo-catalogue | superseded by ADR-0000026 | One owner for the config, and `cli` calls it through a Go API. |
| ADR-0000010 | Name resolution never guesses | 0000008-repo-catalogue | superseded by ADR-0000026 | Exact name, then unique prefix, else a failure that names the candidates. |
| ADR-0000011 | A close checks the tty before it types | 0000012-list-close-sessions | active | A matching claude process allows the close. Another program refuses it. |
| ADR-0000012 | A job file makes the reopen run exactly once | 0000016-snapshot-restore | active | Each phase and state reaches `job.json` first, and `ErrSessionOpen` counts as reopened. |
| ADR-0000013 | The hub runs under a fixed allowlist | 0000020-hub-session | superseded by ADR-0000031 | The hub folder allows five subcommands, asks for three, and denies two. Every start rewrites it. |
| ADR-0000014 | A one-shot launchd job runs the update and the restart | 0000018-update-restart | active | The job outlives the hub, closes every session, upgrades, and reopens the hub last. |
| ADR-0000015 | The supervisor backs off and takes the job lock | 0000022-hub-supervisor | superseded by ADR-0000031 | `ccl hub ensure` reopens a missing hub, stops after three starts in ten minutes, and skips while a job runs. |
| ADR-0000016 | Install at a fixed path and sign ad hoc by default | 0000024-install-doctor-guide | active | `ccl install` copies the binary to `~/.local/bin/ccl` and signs it, using `CCL_SIGN_ID` when set. |
| ADR-0000017 | Probe the Automation grant from three contexts | 0000024-install-doctor-guide | active | A hidden `ccl probe` command runs from a Terminal window, the hub's Bash tool, and a launchd job. |
| ADR-0000018 | The doctor reports three levels with a fix | 0000024-install-doctor-guide | active | Each check reports `ok`, `warn`, or `fail`, and only a `fail` makes the doctor exit 1. |
| ADR-0000019 | Keep the launcher after an unconfirmed open | 0000032-terminal-adapter-real-terminal | active | Open removes the launcher only when osascript failed before a window opened. |
| ADR-0000020 | Hang up the window programs before close | 0000032-terminal-adapter-real-terminal | active | Close sends a hangup to the tty programs, because a running program blocks the close. |
| ADR-0000021 | Lifecycle exports the status file path | 0000037-hub-reads-update-status | active | `lifecycle.StatusPath` names the update status file. The hub wiring in `cli` calls it. |
| ADR-0000023 | The projects component owns the project config | 0000049-project-config | active | One folder for each project with a `path` file. No file holds config for more than one project. |
| ADR-0000024 | The trust check reads claude.json and fails closed | 0000049-project-config | active | Only the folder's own entry with `hasTrustDialogAccepted: true` passes. A missing file, key, or flag fails. |
| ADR-0000022 | The supervisor stops until the human restarts the hub | 0000039-hub-supervisor-stops | superseded by ADR-0000031 | After 3 failed starts the supervisor writes `stopped` and opens nothing until `ccl hub start`. |
| ADR-0000025 | Remote Control defaults to off and follows the project setting | 0000050-remote-control-setting | active | Only the text `on` in a project's `remote-control` file turns it on. Open, resume, and restore read the setting at launch. |
| ADR-0000026 | The project list is the only source of folders | 0000051-remove-repo-search | active | `ccl open` and `ccl resume` take a project name and nothing else. The `repos` component and `ccl repos` go. |
| ADR-0000027 | The TUI talks to a backend interface | 0000052-session-tui | active | The `tui` component calls a `Backend` that the `cli` component implements, so `tui` imports no other component. |
| ADR-0000028 | Link the three charmbracelet modules for the TUI | 0000052-session-tui | amended | Amends ADR-0000001. ADR-0000034 moved the modules to their v2 paths. The build links the three Charm modules, and the licence file lists every linked module. |
| ADR-0000029 | Animate with frame lists and on-demand timers | 0000055-tui-animated-characters | active | The `tui` component draws characters from frame lists and links no `harmonica`. It runs a timer only while a character animates. |
| ADR-0000030 | The projects component owns the motion setting | 0000055-tui-animated-characters | active | The `motion` file sits beside `projects/`. `off` means off and anything else means on. |
| ADR-0000031 | Remove the hub and clean up its install | 0000053-remove-hub | active | `ccl hub` and the `hub` component go. `ccl install` and `ccl uninstall` delete the old supervisor job, plist, and hub files. |
| ADR-0000032 | Prune launchers by the uuid in the window title | 0000054-launcher-cleanup | active | `ccl list` and `ccl close` remove launchers of ended sessions and keep the launchers of live windows. |
| ADR-0000033 | Print help from a page table before the command runs | 0000064-standard-cli-help | active | `Run` prints the page of a command for a help flag, and the command never runs. |
| ADR-0000034 | Move the TUI to Bubble Tea v2 | 0000065-tui-bubbletea-v2 | active | The `tui` component imports `charm.land/bubbletea/v2`, `lipgloss/v2`, and `bubbles/v2`, so no `ccl` command queries the terminal at start-up. |
| ADR-0000035 | Read the waiting status from the Claude Code session files | 0000066-tui-piyo-and-waiting | active | The registry reads `status` for each session from `~/.claude/sessions/{pid}.json`, adds the `waiting` status, and falls back to `running` on any failure. |
| ADR-0000036 | Stamp the version from the newest tag | 0000091-install-stamps-the-version | active | `scripts/install.sh` builds `ccl` with the newest tag as its version, and `ccl install` warns on a `dev` binary. |
| ADR-0000037 | The projects component owns the projects folder setting | 0000090-project-names-from-path | active | A `root` file holds the path of the projects folder, and `projects.DefaultName` names a new project for the command and the TUI. |
| ADR-0000038 | Render TUI captures with a Bash script | 0000092-script-renders-the-tui-images | active | `scripts/render-tui-images.sh` holds the `freeze` flags and the stdin fix. |
| ADR-0000039 | Install removes the hub entry through the registry | 0000099-sessions-match-by-session-id | active | `ccl install` calls `Registry.RemoveByRepoPath`, so the registry stays the only writer of `sessions.json`. |
| ADR-0000040 | The backend carries the clipboard | 0000100-copy-and-paste-in-the-tui | active | `Backend` gains `Copy` and `Paste`. The `cli` backend runs `pbcopy` and `pbpaste`, so `tui` runs no process. |
| ADR-0000041 | Focus is its own terminal interface | 0000108-enter-brings-a-live-session-forward | active | `terminal` gains `Focuser`, and `Backend` gains `Focus`. The `cli` backend runs it, so `tui` runs no process. |
| ADR-0000042 | ccl runs git with no monitor and no lock | 0000119-project-rows-show-the-git-branch | active | A branch read starts no monitor command and takes no index lock. |
| ADR-0000043 | The registry reads the wait start from the session file | 0000120-waiting-sessions-show-how-long | active | The wait of an external session starts at `statusUpdatedAt`, read as Unix milliseconds. |
| ADR-0000044 | The projects component owns the project groups | 0000122-project-groups | active | Each group is one file of project names. A project rename or remove updates the groups that name it. |
| ADR-0000045 | Mark the sessions that a restart ended by boot time | 0000121-reopen-sessions-after-a-restart | active | `Reconcile` flags a live or `unknown` entry that turns `exited` when its last real change is older than the boot. |

## Status Definitions

| Status | Meaning |
|--------|---------|
| active | Decision stands. Implementation follows it. |
| superseded | A later ADR replaced it. The ADR body names the later one. |
| amended | The core decision stands but its conditions or scope changed. |
