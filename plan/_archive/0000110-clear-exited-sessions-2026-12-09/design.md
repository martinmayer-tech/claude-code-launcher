# Design - 0000110-clear-exited-sessions

## Feature
- Problem: no command removes an exited session entry, so `ccl list` and the TUI fill with sessions that ended long ago.
- Adoption mode: standard-iterative
- Feature ID: 0000110-clear-exited-sessions
- Discovery: see `plan/current/discovery.md`

## Product Layer
- User stories:
  - US-001: As a `ccl` user, I run `ccl list --prune` to remove every exited session and see each name removed, to clear the list on request
  - US-002: As a `ccl` user, I press `x` twice on an exited session in the TUI to remove it
  - US-003: As a `ccl` user, I no longer see an exited session older than 7 days, so that the list holds only sessions that matter
- Acceptance criteria confirmed: 1
- Constraints: macOS. Go standard library only for the new code (ADR-0000001). The only new key is `x`.
- Integrations: none

## Architecture Layer
- Latency target: deferred, recorded in scope. The removal runs in a Bubble Tea command, so it never blocks a key press.
- Availability target: not applicable to a local command
- Scalability target: not applicable
- Security: no auth. The command removes registry entries by name and runs no process.
- Data privacy: no regulated data
- Observability: a failed removal shows in the status line, and `ccl list --prune` prints each name it removed
- Cost boundary: not constrained

## Engineering Layer
- Stack: Go, Bubble Tea v2, GitHub Actions. Build target: local
- Components: `sessions` adds `PruneExited(reg, entries, olderThan, now)`, which removes each exited entry that is older than the limit through `Registry.Remove` and returns the removed names. `cli` adds `ccl list --prune`, the 7-day drop in `ccl list`, `Backend.DropOld() error`, and `Backend.Forget(name) (string, error)`. `tui` adds the `x` key with a second-press confirmation, and calls `DropOld` once before the first load.
- Data ownership: the `registry` component owns `sessions.json`. This step changes it only through `Registry.Remove(name)`. The schema stays as it is.
- Deployment: a local binary at `~/.local/bin/ccl`
- API versioning: not applicable

Drop rule: an entry counts as old when its status is `exited` and `now - updatedAt` is more than 7 days. `--prune` ignores age. Neither path touches another status. Both read statuses after `Reconcile`, so a session that ended a moment ago counts as `exited`.

`ccl list`: it reconciles, drops old exited entries, then prints the remaining list. With `--prune` it removes every exited entry first and prints `pruned {name}` for each, before the table. In `--json` mode, the object also holds `"pruned": [names]` with `--prune`. A failed removal returns the error. `ccl list --prune` with another argument returns the usage error.

TUI: the first load runs `Backend.DropOld()` before `Sessions()`. A refresh tick calls only `Sessions()`. The TUI ignores a `DropOld` failure, so the list still loads. The `x` key in the sessions pane selects the cursor session. On `exited` it sets `confirmForget` and shows `remove {name}? press x again to confirm, any other key cancels`. A second `x` calls `Backend.Forget(name)` and the next refresh drops the row. On any other status it shows `{name} is {status}. Only an exited session can be removed` and calls nothing. `x` in the projects pane does nothing.

## Component Paths
- src/sessions/
- src/tui/
- src/cli/
- docs/
- plan/

## Scope
- In: the exited-entry prune, `ccl list --prune`, the 7-day drop, the `x` key, two backend methods, tests, and docs
- Out: launcher removal, a setting for the limit, and sessions that `ccl` did not open
- Deferred: nothing

## Assumptions
- `updatedAt` stays fixed once a session reads `exited`, because `Reconcile` writes only on a change. Impact if wrong: the 7-day clock restarts, and an old entry stays longer.

## Risks
- A session that reads `exited` by mistake loses its entry (likelihood low, impact low). The entry holds only a record of a window that is gone, and `ccl resume` reads the transcript, not the registry.

## Dependencies
- Upstream: the `registry` component
- Downstream: none
- Approved dependencies: none

## Active Skills
None

## Skill Map
| Requirement | Best-fit Skill | Rationale |
|-------------|----------------|-----------|
| REQ-001 - prune-exited | ravintio-implement | Go change in `sessions` and `cli`, with tests and docs |
| REQ-002 - backend-forget | ravintio-implement | Interface change in `tui` and implementation in `cli`, with tests and docs |
| REQ-003 - x-key | ravintio-implement | Key and confirmation in `tui`, with tests and docs |

## Repo Instructions
`agent-permissions.md`: the agent commits, pushes non-`main` branches, creates PRs, and polls CI. It never merges into `main`, never pushes or commits on `main`, and never force-pushes.

`grep-tests-before-moving-files.md`: before a step moves or renames a source file, grep every test folder for its old path.

## Confirmation
Human confirmed this design before proceeding: draft-accepted (initiative) // Date and Time confirmed: 09 Dec 2026 @ 04:49 a.m. GMT
