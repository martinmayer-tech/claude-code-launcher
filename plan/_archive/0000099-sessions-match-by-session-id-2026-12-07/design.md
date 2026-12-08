# Design - 0000099-sessions-match-by-session-id

## Feature
- Problem: the registry marks a stale entry `running` when an unrelated `claude` process holds the entry's reused tty, and `ccl install` keeps the old `hub` entry.
- Adoption mode: standard-iterative
- Feature ID: 0000099-sessions-match-by-session-id
- Discovery: see `plan/current/discovery.md`

## Product Layer
- User stories:
  - US-001: As a `ccl` user, I see a session as running only when its own `claude` runs, so that no false entry shows
  - US-002: As a `ccl` user, I run `ccl install`, so that the old `hub` entry leaves the list
- Acceptance criteria confirmed: 3
- Constraints: macOS. No new dependency.
- Integrations: `ps`, through the existing `ProcessLister`

## Architecture Layer
- Latency target: deferred, recorded in scope
- Availability target: not applicable to a local command
- Scalability target: not applicable
- Security: no auth. The match compares whole tokens, so a session id that is a prefix of another id never matches.
- Data privacy: no regulated data
- Observability: `ccl list` shows the status
- Cost boundary: not constrained

## Engineering Layer
- Stack: Go, GitHub Actions. Build target: local
- Components: `registry` matches by session id and gains `RemoveByRepoPath`. `install` calls it for the old hub folder. `cli` hands the installer a registry handle.
- Data ownership: `registry` keeps `sessions.json`. `install` writes it only through the registry API.
- Deployment: a local binary at `~/.local/bin/ccl`
- API versioning: not applicable

An entry with a session id reads `running` only when a command line on its tty runs `claude` with that id. The forms are `--session-id {id}`, `--session-id={id}`, `--resume {id}`, `-r {id}`, and `--resume={id}`. If the tty holds `claude` with another id, the entry reads `exited`. An entry with no session id keeps the rule that any `claude` command line counts. The registry keeps its own copy of the match, because `sessions` already depends on `registry`.

`Registry.RemoveByRepoPath(path)` deletes every entry whose repo path equals `path` and returns the count. A missing path removes nothing and gives no error. `Installer.Install` calls it for `{DataDir}/hub` after `removeLegacy`, when `Installer.Registry` has a handle.

## Component Paths
- src/registry/
- src/install/
- src/cli/
- docs/
- plan/

## Scope
- In: the session-id match, `RemoveByRepoPath`, the install cleanup, tests, and docs
- Out: the way the registry finds a window, and the `sessions` process match
- Deferred: nothing

## Assumptions
- Claude Code keeps `--session-id` and `--resume` in the command line of the running process. Impact if wrong: a live session reads `exited`.

## Risks
- A live session started another way, with no id on its command line, reads `exited` (likelihood low, impact medium). `ccl` opens every tracked session with `--session-id` or `--resume`.
- An entry with a session id and a process that shows only `claude` (likelihood low, impact low). The entry reads `exited` until the next launch.

## Dependencies
- Upstream: `ps`
- Downstream: `sessions`, `tui`, and `lifecycle` read statuses. Their behaviour follows the status values and does not change.
- Approved dependencies: none

## Active Skills
None

## Skill Map
| Requirement | Best-fit Skill | Rationale |
|-------------|----------------|-----------|
| REQ-001 - match-by-session-id | ravintio-implement | Go change in one function, with a test |
| REQ-002 - remove-by-repo-path | ravintio-implement | New registry function, with a test and docs |
| REQ-003 - install-drops-hub-entry | ravintio-implement | Install call and cli wiring, with a test |

## Repo Instructions
`agent-permissions.md`: the agent commits, pushes non-`main` branches, creates PRs, and polls CI. It never merges into `main`, never pushes or commits on `main`, and never force-pushes.

`grep-tests-before-moving-files.md`: before a step moves or renames a source file, grep every test folder for its old path.

## Confirmation
Human confirmed this design before proceeding: draft-accepted (initiative) // Date and Time confirmed: 07 Dec 2026 @ 01:23 p.m. GMT
