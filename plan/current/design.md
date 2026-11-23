# Design - 0000014-resume-session

## Feature
- Problem: the human wants to reopen a past Claude Code conversation with Remote Control on, as `/resume` does.
- Adoption mode: standard-iterative (signal: source under `src/` and three archived runs)
- Feature ID: 0000014-resume-session
- Discovery: see `plan/current/discovery.md` (raw discovery findings. Do not embed them here. This document records confirmed decisions only)

## Product Layer
- User stories:
  - US-001: As an operator, I read a session title and folder from a transcript, so that a list shows the right sessions
  - US-002: As an operator, I run `ccl resume {repo}`, so that I see the past sessions of that repo
  - US-003: As an operator, I run `ccl resume {repo} {id}`, so that the session reopens with Remote Control on
  - US-004: As an operator, I get an error when the session is still open, so that I never run it twice
  - US-005: As an operator, I see a failure when the session exits within 10 seconds, so that a dead window never counts as a success
- Acceptance criteria confirmed: 7
- Constraints: Standard library only. Version baseline 0.3.0, charted minor bump releases 0.4.0. No unit test calls `osascript` or `claude`. The cwd comes from the records.
- Integrations: `claude` CLI through the terminal launcher, `~/.claude/projects/` transcripts, the registry and terminal components

## Architecture Layer
- Latency target: deferred - recorded in scope. A list reads at most 128 KiB per transcript.
- Availability target: deferred - recorded in scope
- Scalability target: deferred - recorded in scope
- Security: no authentication. The command runs as the local user. It reads transcripts and never prints their record text beyond a title and a prompt preview of 80 characters. Values reach the shell only through the terminal launcher's quoting. Session ids pass a strict pattern check. Data classification: transcripts hold private prompts, so output shows titles only.
- Data privacy: no regulated data
- Observability: errors return to the caller. The command prints which attempt failed.
- Cost boundary: not constrained

## Engineering Layer
- Stack: backend Go (standard library only). CI GitHub Actions on macOS. Build target local. No frontend, database, ORM, IaC, cloud, or compute.
- Components: `resume` (transcript reader, session list, resume logic) and `cli` (the `resume` command file)
- Data ownership: `resume` owns no data. It reads transcripts that Claude Code owns, and it writes only through the registry API.
- Deployment: a package inside the local binary. No packaging in this step.
- API versioning: not applicable

## Component Paths
- src/resume/
- src/cli/
- docs/
- plan/
- ./product.yml

## Scope
- In: the transcript reader, the session list, the resume logic, the open-session check, the `--settings` fallback, and the 10 second failure rule.
  - The `ccl resume` command and its tests.
  - Docs and the manifest of `resume`, and updates to the `cli` docs.
- Out: repo aliases and roots (step 4), `ccl open`, `ccl list`, and `ccl close` (steps 5 and 6), and any change to a transcript.
- Deferred: a real `claude --resume` run needs a login and an Automation grant and stays human-verified. Alias resolution of `{repo}` waits for step 4.

## Assumptions
- Conversation records carry `cwd` and `sessionId`, and a `-p` run has `entrypoint` `sdk-cli` - impact if wrong: the reader lists a `-p` run or skips a session. The unknown-record rule keeps the list working.
- `claude --resume {id}` finds a session from the folder it starts in - impact if wrong: the human-run check fails and the step records it.
- `{repo}` is a folder path in this step - impact if wrong: step 4 swaps the resolver through one function, with no change to the reader.

## Risks
- The transcript format drifts - likelihood medium, impact medium. The reader skips unknown records and keeps the rest (chart decision).
- `--resume` with `--remote-control` leaves Remote Control off - likelihood medium, impact medium. The command retries once with `--settings` (chart decision). The human verifies the real run.
- A session runs outside ccl and the open check misses it - likelihood medium, impact low. The check scans claude processes for the session id and checks the registry tty.

## Dependencies
- Upstream: step 2 (terminal) and step 3 (registry)
- Downstream: step 8 of initiative 0000001 restores sessions through this component
- Approved dependencies: none (`initiative.md` lists none for step 7)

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
Human confirmed this design before proceeding: draft-accepted (initiative) // Date and Time confirmed: 23 Nov 2026 @ 01:57 AM local
