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
| `ccl --help`, `ccl -h`, `ccl help` | Prints the sorted command list. Exit 0. |
| `ccl doctor` | Prints one line per check with its level and a fix. Exit 0, or exit 1 if a check fails. A warning exits 0. |
| `ccl list`, `ccl close` | After the command, remove the launchers of ended sessions. A prune failure never fails the command. |
| `ccl doctor --json` | Prints `{"checks":[{"name","ok","status","detail","fix"}]}`. The `status` field reads `ok`, `warn`, or `fail`. The `ok` field is false only for `fail`. |
| `ccl install`, `ccl uninstall` | Place and sign the binary and set up the hub, or remove them. See `src/install/docs/interface-contract.md`. |
| `ccl probe terminal --out {file}` | Hidden. Writes the Automation probe result. See `src/install/docs/interface-contract.md`. |
| `ccl resume {project} [{id}]` | Lists past sessions, or resumes one. `{project}` is a project name and nothing else. A name with no project fails and names `ccl project add`. It follows the project's current Remote Control setting. See `src/resume/docs/interface-contract.md`. |
| `ccl open {project} [--name {name}]` | Opens a session in the project's folder. A name with no project fails and names `ccl project add`. Passes `--remote-control` only when the project has the setting on. See `src/sessions/docs/interface-contract.md`. |
| `ccl list` | Lists the sessions with their reconciled status. See `src/sessions/docs/interface-contract.md`. |
| `ccl close {name}`, `ccl close --all` | Closes one session, or every session except the hub. See `src/sessions/docs/interface-contract.md`. |
| `ccl snapshot`, `ccl restore` | Records and closes the running sessions, then reopens each one once. See `src/lifecycle/docs/interface-contract.md`. |
| `ccl update`, `ccl restart` | Start a launchd job that closes every session, upgrades Claude Code for `update`, and reopens the sessions with the hub last. Print the job id. See `src/lifecycle/docs/interface-contract.md`. |
| `ccl hub start` | Starts or resumes the hub session. See `src/hub/docs/interface-contract.md`. |
| `ccl hub ensure` | Checks the hub once and reopens it when gone, within a limit of three starts in ten minutes. See `src/hub/docs/interface-contract.md`. |
| `ccl hub agent install`, `ccl hub agent remove` | Write and load, or unload and delete, the login launch agent that runs `ccl hub ensure`. See `src/hub/docs/interface-contract.md`. |
| `ccl project add {path} [--name {name}]`, `ccl project list`, `ccl project remove {name}`, `ccl project set {name} remote-control on|off` | Adds, lists, removes, or sets up a project: a local folder that Claude Code trusts. See `src/projects/docs/interface-contract.md`. |
| `ccl repos` | Removed. `ccl project list` replaces it. The command prints the unknown command error. |
| `ccl nope` | Prints a usage error to stderr. Exit 2. |

`--json` works in any position. With `--json`, an error is `{"error":"..."}` on stderr.

## Exit codes

| Code | Meaning |
|------|---------|
| 0 | Success |
| 1 | Runtime failure, or a failed doctor check |
| 2 | Usage error |

## Go API for later steps

| Name | Use |
|------|-----|
| `Register(Command)` | Add a command from `init`. Panics on an empty or duplicate name. `Hidden` keeps the command out of the help. |
| `RegisterCheck(Check)` | Add a doctor check from `init`. Panics on an empty or duplicate name. |
| `CheckError`, `Warn(msg, fix)`, `Fail(msg, fix)` | Return from `Check.Run` to report a level and a fix. Any other error counts as `fail`. |
| `Context.Print(human, v)` | Print text, or `v` as JSON when `--json` is set. |
| `UsageErrorf(format, ...)` | Return from a command to exit 2. |
| `ErrReported` | Return after the command printed its own failure. Exit 1. |
| `Version` | Set at build time with `-ldflags "-X .../src/cli.Version=x.y.z"`. Defaults to `dev`. |
