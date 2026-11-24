# Design - 0000020-hub-session

## Feature
- Problem: The human has no one Claude Code session that coordinates the others from the phone. Nothing limits what such a session may run.
- Adoption mode: standard-iterative (signal: `plan/_archive/` holds six runs and `src/` holds their source)
- Feature ID: 0000020-hub-session
- Discovery: see `plan/current/discovery.md` (raw discovery findings. Do not embed them here. This document records confirmed decisions only)

## Product Layer
- User stories:
  - US-001: As a phone user, I start the hub, so that it runs from a folder with trust rules, a `ccl` skill, and an allowlist
  - US-002: As a phone user, I run `ccl hub start`, so that one hub session opens with Remote Control named Launcher
  - US-003: As an operator, I run `ccl hub start` twice, so that the second call opens no second hub
  - US-004: As a phone user, I restart the hub, so that it resumes its own session
- Acceptance criteria confirmed: 7
- Constraints: Standard library only. Every command supports `--json`. Minor bump from 0.6.0.
- Integrations: none

## Architecture Layer
- Latency target: deferred - recorded in scope
- Availability target: deferred - recorded in scope
- Scalability target: deferred - recorded in scope
- Security: no authentication and no authorisation. The CLI runs as the local user. The hub folder holds trust rules and a permission allowlist. Deny beats ask, and ask beats allow, so `close --all` asks although the allowlist names `close`. The command writes the hub files with mode `0600` in a `0700` folder.
- Data privacy: no regulated data
- Observability: standard defaults. Errors go to stderr and the exit code carries the result.
- Cost boundary: not constrained

## Engineering Layer
- Stack: backend Go (standard library only). CI GitHub Actions on macOS. Build target local. No frontend, database, ORM, IaC, cloud, or compute.
- Components:
  - `hub` - writes the hub folder, opens or resumes the hub session, and records it
  - `cli` - gains `src/cli/hub.go`
- Data ownership: `registry` owns `sessions.json`. `hub` writes it only through the registry API. `hub` owns the hub folder files. Step 9 owns `update-status.json`, and `hub` only reads it.
- Decisions:
  - D-1: The hub folder is `{ccl dir}/hub`. Every start rewrites its three files, so the allowlist always matches the binary.
  - D-2: The registry entry has the name `hub` and carries `hub: true`. `Entry` already holds the flag, so the step adds no field and writes no migration.
  - D-3: A hub entry whose tty runs `claude` counts as running. The step has no real window lister, so the check reads the process table, as `resume` does.
  - D-4: The command resumes a hub entry that does not run with `--resume {id}`. With no entry, the command opens `--session-id {new id}`. Both pass `--name hub --remote-control Launcher`.
  - D-5: An entry named `hub` without the flag stops the command with `ErrNameInUse`.
  - D-6: The update status file is `{ccl dir}/update-status.json`. The command prints its text with control characters removed, cut at 4 KiB. A missing file means no status.
  - D-7: The allowlist holds `Bash(ccl list:*)`, `open`, `resume`, `close`, and `repos`. The ask list holds `update`, `restart`, and `close *--all*`. The deny list holds `install` and `uninstall`.
  - D-8: `hub` starts no watch of the window. Step 11 supervises failures.
- Deployment: a local binary built with `go build`. No packaging in this step.
- API versioning: not applicable

## Component Paths
- src/hub/
- src/cli/
- docs/
- plan/
- ./product.yml

## Scope
- In: the `hub` component, the hub folder files, the allowlist, `ccl hub start`, the single-hub check, the resume of the hub session, and the update status read.
- Out: restart of a failed hub, writing the update status, the `list` and `close` commands, and installing the hub folder at install time
- Deferred: none

## Assumptions
- Claude Code accepts `--remote-control Launcher` with `--name hub` - impact if wrong: the window shows a claude error. The human-verified real-window check finds it.
- Claude Code applies deny, then ask, then allow - impact if wrong: `close --all` runs without a prompt. A test pins the three lists, and the human verifies the prompt.
- Claude Code reads `.claude/settings.json` and `.claude/skills/` from its working folder - impact if wrong: the hub runs without the allowlist and asks for each command.

## Risks
- A resumed hub has no saved conversation, so `--resume` fails - likelihood low, impact medium. The window shows the error, and step 11 restarts it.
- Two `ccl hub start` calls race - likelihood low, impact low. `Registry.Add` fails on a repeat, and the loser closes its window.
- The hub folder holds stale files from an older binary - likelihood low, impact medium. Every start rewrites them.

## Dependencies
- Upstream: steps 2, 3, and 5 (`terminal`, `registry`, `sessions`). `hub` reads the process table through `resume.Processes`.
- Downstream: step 11 supervises the hub entry. Step 12 installs the hub folder.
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
Human confirmed this design before proceeding: draft-accepted (initiative) // Date and Time confirmed: 24 Nov 2026 @ 1:10 a.m. UTC
