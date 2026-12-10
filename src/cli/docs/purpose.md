# Purpose: cli

The `cli` component provides the `ccl` entry point. It parses the global flags, dispatches a command by name, and prints text or JSON.

## Responsibilities

- Parse `--version`, `--help`, and `--json`.
- Hold the command registry and the doctor check registry.
- Report each doctor check as `ok`, `warn`, or `fail`, with a fix (ADR-0000018).
- Run the doctor checks for Claude Code, auth, Remote Control, sleep, window restore, and the install.
- Run `ccl project add`, `list`, `rename`, `remove`, and `set` through the `projects` component.
- Run `ccl group add`, `list`, and `remove`, and `ccl open --group`, through the `projects` component.
- Look up the Remote Control setting of a folder for `ccl open`, `ccl resume`, and `ccl restore`, and pass it down.
- Start the TUI for `ccl` with no arguments on a terminal and for `ccl tui`, and implement its `Backend` over the existing packages.
- Run `ccl install`, `ccl uninstall`, and the hidden `ccl probe` through the `install` component.
- Print results through `Context.Print`.
- Keep a hidden command out of the help.

## Not responsible for

- Session, registry, or repo state.
- Calls to a network service.
- Drawing the screen. The `tui` component does that.

## Layout

| Path | Holds |
|------|-------|
| `src/cli/cli.go` | Registry, dispatch, output, and exit codes |
| `src/cli/doctor.go` | The check registry, the levels, and `ccl doctor` |
| `src/cli/doctor_checks.go` | The system checks and the probe checks |
| `src/cli/install.go` | `ccl install`, `ccl uninstall`, and `ccl probe`, which wire the real home, launchd, and Terminal |
| `src/cli/resume.go` | The `ccl resume` command. It wires the real terminal, registry, and process list. |
| `src/cli/group.go` | `ccl group`, which calls the `projects` component |
| `src/cli/list.go` | `ccl list`, which reconciles the registry and prints each entry |
| `src/cli/close.go` | `ccl close`, which calls the `sessions` component for one name or `--all` |
| `src/cli/snapshot.go` | `ccl snapshot`, which builds the job and calls the `lifecycle` component |
| `src/cli/restore.go` | `ccl restore`, which calls the same job to finish it |
| `src/cli/update.go` | `ccl update`, `ccl restart`, and the hidden `ccl job-run`, which call the `lifecycle` launcher and updater |
| `src/cli/open.go` | `ccl open`, which resolves a project name or a group and calls the `sessions` component |
| `src/cli/tui.go` | `ccl tui`, the terminal check, and the no-argument start |
| `src/cli/tui_backend.go` | The `Backend` that maps the `tui` calls to the existing packages |
| `src/cli/clipboard.go` | `Backend.Copy` and `Backend.Paste`, which run `/usr/bin/pbcopy` and `/usr/bin/pbpaste` |
| `src/cli/cmd/ccl/main.go` | The `main` function |
| `scripts/install.sh` | Builds `ccl` with the newest tag as its version and runs `ccl install` |
