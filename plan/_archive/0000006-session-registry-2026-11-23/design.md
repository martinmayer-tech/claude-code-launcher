# Design - 0000006-session-registry

## Feature
- Problem: `ccl` keeps no durable record of the sessions it opens, so a closed window, a Terminal crash, or a reboot loses track of them.
- Adoption mode: standard-iterative (signal: `docs/about.md` at 0.1.0 and an archive entry for step 1)
- Feature ID: 0000006-session-registry
- Discovery: see `plan/current/discovery.md` (raw discovery findings. Do not embed them here. This document records confirmed decisions only)

## Product Layer
- User stories:
  - US-001: As the `ccl` program, I save every session entry to `sessions.json`, so that a crash or reboot loses nothing
  - US-002: As the `ccl` program, I write through a temp file and a lock, so that a crash keeps the old file
  - US-003: As an operator, I see each session's true status, so that a closed window shows `window-lost` and an ended process shows `exited`
  - US-004: As a step author, I call one Go API, so that no other component touches the file
- Acceptance criteria confirmed: 6
- Constraints: Standard library only. Other components write only through the registry API.
- Integrations: an injected window lister (step 2 supplies the real one) and an injected process lister (`ps -t {tty}`)

## Architecture Layer
- Latency target: deferred - recorded in scope
- Availability target: deferred - recorded in scope
- Scalability target: deferred - recorded in scope
- Security: no authentication. The registry runs as the local user. Data classification: internal, with repo paths and session ids. The folder is `0700` and the file is `0600`. The file holds no credential.
- Data privacy: no regulated data. Entries stay on the local disk.
- Observability: standard defaults. Errors return to the caller.
- Cost boundary: not constrained

## Engineering Layer
- Stack: backend Go (standard library only). CI GitHub Actions on macOS. Build target local. No frontend, database, ORM, IaC, cloud, or compute.
- Components: `registry` - owns `sessions.json` and offers load, add, update, remove, and reconcile
- Data ownership: `registry` owns `~/Library/Application Support/ccl/sessions.json`. No other component writes it.
- Deployment: a library package inside the `ccl` binary. No `ccl` command ships in this step.
- API versioning: the file holds a `schemaVersion` field. A newer or unknown version fails and leaves the file unchanged.

## Component Paths
- src/registry/
- docs/
- plan/
- ./go.mod

## Scope
- In: the `registry` component with manifest and docs, the `sessions.json` schema at version 1, safe writes, reconciliation, and the statuses `running`, `window-lost`, `exited`, and `unknown`.
- Out: every `ccl` command, the real Terminal adapter, and setting the hub flag from a command.
- Deferred: nothing deferred.

## Assumptions
- `syscall.Flock` works on the macOS runner - impact if wrong: the concurrency test fails and the step swaps the lock call.
- A `tty` value such as `/dev/ttys003` identifies a Terminal tab - impact if wrong: reconciliation misreads status and a later step adjusts the match.

## Risks
- Two processes write at once and lose an entry - likelihood medium, impact high. An `flock` lock around read-modify-write prevents it, and a test proves it.
- A crash mid-write corrupts the file - likelihood low, impact high. A temp file, `fsync`, and `rename` keep the old file intact.
- Reconciliation marks a live session `window-lost` after a window title change - likelihood medium, impact medium. Matching on tty first limits the effect.

## Dependencies
- Upstream: step 1 (`cli` component). Step 2's adapter will supply the real window lister.
- Downstream: steps 5, 6, 7, 8, 10, and 11 read or write sessions through the registry.
- Approved dependencies: none (initiative chart)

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
Human confirmed this design before proceeding: draft-accepted (initiative) // Date and Time confirmed: 23 Nov 2026 @ 1:36 AM local
