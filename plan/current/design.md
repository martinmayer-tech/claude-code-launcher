# Design - 0000032-terminal-adapter-real-terminal

## Feature
- Problem: `ccl install` fails on real Terminal. The AppleScript files write the word `tab`. `list.applescript` takes 29 seconds with 9 windows. `Open` deletes the launcher after a failed parse. Every doctor fix reads the same.
- Adoption mode: standard-iterative
- Feature ID: 0000032-terminal-adapter-real-terminal
- Discovery: see `plan/current/discovery.md`

## Product Layer
- User stories:
  - US-001: As a ccl user, I open a session, so that ccl reads the window id and tty from real Terminal.
  - US-002: As a ccl user with 9 windows open, I list sessions, so that the call ends inside the timeout.
  - US-003: As a ccl user, I run a failed probe, so that Terminal can still start the launcher script.
  - US-004: As a ccl user, I read a `FAIL` line, so that the fix matches the failure.
  - US-005: As a ccl developer, I build `ccl` in the repo root, so that git ignores the binary.
  - US-006: As a ccl user, I close a session that still runs a program, so that its Terminal window closes. The real-Terminal run found this fault in P2.
- Acceptance criteria confirmed: 7
- Constraints: no new Go module, no caller text in AppleScript source, Go `Terminal` interface unchanged
- Integrations: none

## Architecture Layer
- Latency target: `list.applescript` under 5 seconds with 9 windows open
- Availability target: deferred - recorded in scope
- Scalability target: deferred - recorded in scope
- Security: no auth. Local process only. No data classification beyond local window ids.
- Data privacy: no regulated data
- Observability: standard defaults
- Cost boundary: not constrained

## Engineering Layer
- Stack: Go / go test / GitHub Actions / Build target: local
- Components: `terminal` (AppleScript adapter, launcher, fake), `install` (probes, doctor fix text)
- Data ownership: none
- Deployment: local binary
- API versioning: not applicable

## Component Paths
- src/terminal/
- src/install/
- plan/current/
- plan/backlog/
- docs/

## Scope
- In: tab separator, bulk list, launcher kept after a failed parse or timeout, named doctor fixes, `/ccl` in `.gitignore`, parser test for the word `tab`
- Out: Go interface changes, other terminal emulators
- Deferred: the `CCL_E2E=1` run needs the Automation grant. If absent, the human verifies it after the step (chart decision). Blocks nothing in CI.

## Assumptions
- `character id 9` returns a tab inside a `tell application "Terminal"` block - impact if wrong: the parser still rejects the output and the E2E suite fails.

## Risks
- R-1: bulk `list` returns fewer titles than ids. Likelihood medium, impact medium. Read titles in a second call.
- R-2: Keeping the launcher leaves files after failures. Likelihood medium, impact low. `Close` removes it by the title uuid.

## Dependencies
- Upstream: none
- Downstream: `sessions`, `resume`, `lifecycle`, `install` call the unchanged interface
- Approved dependencies: none

## Active Skills
None

## Skill Map
| Requirement | Best-fit Skill | Rationale |
|-------------|----------------|-----------|
| REQ-001 - tab separator | ravintio-implement | Script and parser change with tests |
| REQ-002 - fast list | ravintio-implement | Script change with a local timing check |
| REQ-003 - launcher kept | ravintio-implement | Go change with fake adapter tests |
| REQ-004 - named doctor fix | ravintio-implement | Go change in `install` |
| REQ-005 - ignore the binary | ravintio-implement | One-line change with a test |
| REQ-006 - close a busy window | ravintio-implement | Script and error-map change with tests |

## Repo Instructions
- Agent permissions: standing grants and limits for commit, push, PR, squash merge, and branch deletion.
- Grep the tests before you move a file: grep `src/*/tests` and `ravintio-zero/tests` for the old path before a move.

## Confirmation
Human confirmed this design before proceeding: yes (draft-accepted (initiative)) // Date and Time confirmed: 25 Nov 2026 @ 07:21 AM local
