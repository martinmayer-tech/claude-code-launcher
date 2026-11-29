# Design - 0000064-standard-cli-help

## Feature
- Problem: No `ccl` command answers `--help`, and the `project` summary never mentions the Terminal window that `project add` opens.
- Adoption mode: standard-iterative (signal: source in `src/` beside archives in `plan/_archive/`)
- Feature ID: 0000064-standard-cli-help
- Discovery: see `plan/current/discovery.md` (raw discovery findings. Do not embed them here. This document records confirmed decisions only)

## Product Layer
- User stories:
  - US-001: As a launcher user, I run `ccl {command} --help` or `ccl help {command}`, so that I read how the command works before it runs.
  - US-002: As a launcher user, I read what a command changes on its help page, so that no window opens or closes by surprise.
  - US-003: As a launcher user, I add a help flag to any call, so that the command shows help and does nothing else.
  - US-004: As a launcher user, I see a short message and a help pointer after a usage error, so that I find the fix.
- Acceptance criteria confirmed: 3
- Constraints: The step adds no Go module and changes no schema. `--json` keeps its meaning.
- Integrations: none

## Architecture Layer
- Latency target: deferred - recorded in scope
- Availability target: deferred - recorded in scope
- Scalability target: deferred - recorded in scope
- Security: No new auth. Help reads no file and runs no command. Data classification: none.
- Data privacy: no regulated data
- Observability: standard defaults
- Cost boundary: none

## Engineering Layer
- Stack: Go 1.27 / none / none / none / none / none / none / GitHub Actions / local build
- Components:
  - `cli` (existing): help pages, help dispatch, and the usage error pointer.
- Data ownership: The step owns no data.
- Deployment: the same `ccl` binary.
- API versioning: not applicable

### Decisions

- A table in `src/cli/help.go` holds one `Help` page for each command name: usage lines, a description, flags, examples, and a changes text. The `project` page also holds a page for each subcommand. A test fails when a registered command, hidden ones included, has no page.
- `Run` finds the command, then checks the remaining arguments. If any argument equals `-h` or `--help`, `Run` prints the page and returns 0 before the command runs. For `project`, the page of the named subcommand prints when the first argument names one.
- `ccl help {command}` and `ccl help {command} {subcommand}` print the same pages. `ccl help` with no topic prints the command list. An unknown topic is a usage error.
- `ccl project` with no subcommand prints the `project` page and exits 0.
- A usage error prints `ccl: {message}` and then `Run 'ccl {command} --help'` to stderr, and exits 2. An unknown command points to `ccl --help`. With `--json`, the error object gains a `hint` field.
- With `--json`, a help page prints as one object with the page fields. Help text never starts the TUI and never queries the terminal.
- Each page states what the command changes. `project add` and `open` name the new Terminal window. `close`, `update`, `restart`, `snapshot`, `restore`, and `uninstall` name the windows they close or change.
- The command list keeps each summary. The `project` summary now names the window.
- The step adds `Breaking:` to the changelog. A call such as `ccl open --help` used to fail, and now it succeeds.

## Component Paths
- src/cli/
- docs/
- ./product.yml
- plan/current/
- plan/backlog/
- plan/changelog/
- ravintio-zero/

## Scope
- In: help pages for every command, the help dispatch, the usage error pointer, the interface contract, and the user guide
- Out: a new Go module, shell completion, man pages, colour
- Deferred: help for the TUI keys

## Assumptions
- No command takes a value equal to `-h` or `--help` - impact if wrong: that value shows help and does not run.
- No test reads a usage error text beyond its `usage:` text - impact if wrong: a test needs an update.

## Risks
- R-001: A help flag hides a real argument. Likelihood low, impact low. Mitigation: no command takes such a value, and a test covers each command.
- R-002: Coverage falls below the 80% gate. Likelihood low, impact medium. Mitigation: test every page and the dispatch.

## Dependencies
- Upstream: none
- Downstream: none
- Approved dependencies: none

## Active Skills
None

## Skill Map
| Requirement | Best-fit Skill | Rationale |
|-------------|----------------|-----------|
| Every requirement | ravintio-implement | The step is Go code with tests and docs. |

## Repo Instructions
- Agent permissions: standing grants and limits for commit, push, PR, squash merge, and branch deletion.
- Grep the tests before you move a file: grep `src/*/tests` and `ravintio-zero/tests` for the old path before a move.

## Confirmation
Human confirmed this design before proceeding: yes (draft-accepted (initiative)) // Date and Time confirmed: 29 Nov 2026 @ 04:15 PM GMT
