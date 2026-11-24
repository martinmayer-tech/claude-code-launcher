# Design - 0000024-install-doctor-guide

## Feature
- Problem: Setup takes many manual steps, the doctor has one check, and no guide explains the limits of the tool.
- Adoption mode: standard-iterative (signal: `plan/_archive/` holds eleven runs and `src/` holds their source)
- Feature ID: 0000024-install-doctor-guide
- Discovery: see `plan/current/discovery.md` (raw discovery findings. Do not embed them here. This document records confirmed decisions only)

## Product Layer
- User stories:
  - US-001: As a human, I want one command to place a signed binary and set up the hub, so that setup takes one step
  - US-002: As a human, I want one command to remove everything ccl added, so that nothing stays behind
  - US-003: As a human, I want each health check to report ok, warn, or fail with a fix, so that I know what to repair
  - US-004: As a human, I want the Automation grant tested from each context, so that a missing grant shows before a session fails
  - US-005: As a human, I want a guide to the security model and recovery, so that I know the limits of the tool
- Acceptance criteria confirmed: 6
- Constraints: Standard library only. Every command supports `--json`. Minor bump from 0.11.0.
- Integrations: `codesign`, `launchctl`, `brew`, `claude`, `pmset`, and `defaults` through the `lifecycle.Runner` interface

## Architecture Layer
- Latency target: deferred - recorded in scope
- Availability target: not applicable
- Scalability target: deferred - recorded in scope
- Security: no authentication and no authorisation. The CLI runs as the local user. The code matches `CCL_SIGN_ID` against a fixed pattern before it reaches `codesign`. Every program runs with an argument array and no shell. The binary has mode `0755`. Probe result files have mode `0600` in a `0700` folder.
- Data privacy: no regulated data. Probe files hold a status and a short detail and no token.
- Observability: `ccl doctor --json` reports each check with `name`, `status`, `detail`, and `fix`.
- Cost boundary: not constrained

## Engineering Layer
- Stack: backend Go (standard library only). CI GitHub Actions on macOS. Build target local. No frontend, database, ORM, IaC, cloud, or compute.
- Components:
  - `install` (new) - copies and signs the binary, runs install and uninstall, and probes the Terminal grant from three contexts
  - `cli` - gains `install`, `uninstall`, the hidden `probe`, and the doctor checks with three levels, in `src/cli/`
  - `lifecycle` - gains the field `Dir` on `Cmd`, so the hub probe runs `claude` in the hub folder
- Data ownership: `install` owns the binary at `~/.local/bin/ccl` and the `probe/` folder under the data folder. `hub` owns the hub folder and the agent plist. `install` calls the `hub` API and never writes there. `uninstall` deletes the data folder as a whole.
- Decisions:
  - D-1: The binary lives at `~/.local/bin/ccl`. Install copies the running binary there through a temp file and a rename, with mode `0755`. The launch agent runs that path.
  - D-2: Install signs the copy with `/usr/bin/codesign --force --sign {id} {path}`. `{id}` is `-` (ad hoc) unless the human sets `CCL_SIGN_ID`. The identity must match `^[A-Za-z0-9][A-Za-z0-9 ._()@:-]{0,127}$`. A value that fails the pattern gives a usage error and install writes nothing.
  - D-3: Install writes the hub folder with `hub.Install` and the supervisor agent with `hub.Agent.Install`, with `Exe` set to the fixed path. It refuses while a job is open.
  - D-4: The Automation probe runs `ccl probe terminal --out {file}`, which calls `terminal.AppleScript.List` and writes `{"status":"ok"|"fail","detail":...,"fix":...}`. Three contexts run it. A Terminal window runs it through `terminal.Open`. The hub's Bash tool runs it through `claude -p` in the hub folder with `--allowedTools` limited to that one command. A one-off launchd job runs it with `RunAtLoad`. Each waits up to 30 seconds for the file and then reports `fail` with a timeout fix.
  - D-5: Install runs the three probes and prints each result. A failed probe never fails install. `--no-probe` skips them.
  - D-6: Uninstall removes the supervisor agent, the binary, and the data folder, then removes each empty folder that install created, up to `$HOME`. `--keep-data` leaves the data folder. It refuses while a job is open.
  - D-7: `Check.Run` keeps its signature. An error of type `*CheckError` sets the level `warn` or `fail` and carries a fix. Any other error is `fail`. `--json` adds `status` and `fix` to each check and keeps `ok`, which is false only for `fail`. The doctor exits 1 only when a check fails.
  - D-8: Claude Code check: `brew list --cask` must show `claude-code@latest` or `claude-code`, and `claude --version` gives the version. A missing cask or binary is `fail`.
  - D-9: `claude auth status` exit 0 is `ok`. Any other result is `fail` with the fix `claude auth login`.
  - D-10: Remote Control availability: `claude --help` lists `remote-control`, or the check is `warn`. No documented command reports availability, so the check reads the help text.
  - D-11: Sleep assertion: `pmset -g assertions` must show `PreventUserIdleSystemSleep` or `PreventSystemSleep` with value 1, or the check is `warn` with the fix `caffeinate -s`.
  - D-12: Window restore: `defaults read com.apple.Terminal NSQuitAlwaysKeepsWindows` is `0` for `ok`. A value of `1`, or an unset key, is `warn`, because Terminal then restores old windows beside the ones `ccl restore` reopens.
  - D-13: The install check reports `warn` when the binary or the agent plist is missing.
  - D-14: The user guide is `docs/user-guide.md`.
- Deployment: a local binary built with `go build`, installed by `ccl install`.
- API versioning: not applicable

## Component Paths
- src/install/
- src/cli/
- src/lifecycle/
- docs/
- plan/
- ./product.yml

## Scope
- In: install, uninstall, the probes, the doctor checks, the three levels, and the guide.
- Out: Homebrew packaging, notarisation, a real-window run, and sleep management.
- Deferred: the result of the three Terminal probes on a real Mac.

## Assumptions
- `claude --help` lists `remote-control` when the feature exists - impact if wrong: the check shows `warn` and the human reads the fix.
- `NSQuitAlwaysKeepsWindows` controls window restore for Terminal - impact if wrong: the check shows a false `warn` and nothing else breaks.
- `claude -p` runs a Bash tool call with an allowed-tools rule - impact if wrong: the hub probe reports `fail` with the fix.

## Risks
- A Terminal window and a launchd job each need an Automation prompt, and a prompt can block a probe - likelihood medium, impact low. Each probe times out after 30 seconds.
- Uninstall deletes the data folder with the session registry - likelihood medium, impact medium. `--keep-data` keeps it, and the guide says so.
- A signing identity that does not exist fails `codesign` - likelihood low, impact low. Install reports the error and removes the copy.

## Dependencies
- Upstream: steps 5 to 11.
- Downstream: none.
- Approved dependencies: none. From `initiative.md`.

## Active Skills
None

## Skill Map
| Requirement | Best-fit Skill | Rationale |
|-------------|----------------|-----------|
| All requirements | ravintio-implement | Each requirement is Go code with tests and docs. |

## Repo Instructions
- `agent-permissions.md`: standing grants to commit, push, and raise PRs on any branch except `main`. The agent never merges into `main`.
- `grep-tests-before-moving-files.md`: grep every test folder for a file's old path before a move.

## Confirmation
Human confirmed this design before proceeding: draft-accepted (initiative) // Date and Time confirmed: 24 Nov 2026 @ 9:23 AM UTC
