# Design - 0000112-project-add-offers-the-trust-prompt

## Feature
- Problem: `ccl project add` fails on a folder that Claude Code does not trust yet, and leaves the human to find the fix.
- Adoption mode: standard-iterative
- Feature ID: 0000112-project-add-offers-the-trust-prompt
- Discovery: see `plan/current/discovery.md`

## Product Layer
- User stories:
  - US-001: As a `ccl` user, I answer yes to open Claude Code in an untrusted folder. Then `ccl project add` adds the project once I accept the prompt
  - US-002: As a `ccl` user, I press `enter` a second time in the TUI add prompt to do the same
  - US-003: As a script author, I want `--json` and a missing terminal to fail as before, with no question and no window
- Acceptance criteria confirmed: 1
- Constraints: macOS. Go standard library only for the new code (ADR-0000001). The step adds no key.
- Integrations: `claude` on the path, opened through the `terminal` interface. `ccl` reads `~/.claude.json` and never writes it.

## Architecture Layer
- Latency target: the wait polls every 2 seconds and stops after 2 minutes
- Availability target: not applicable to a local command
- Scalability target: not applicable
- Security: no auth. `ccl` never writes `~/.claude.json`. The folder reaches the launcher as the working folder, never inside a script line.
- Data privacy: `ccl` stores nothing. The window holds no registry entry.
- Observability: the status line and the command output name the folder
- Cost boundary: not constrained

## Engineering Layer
- Stack: Go, Bubble Tea v2, GitHub Actions. Build target: local
- Components: `cli` adds the offer, the wait, and `Backend.AddProjectAfterTrust`. `tui` adds `ErrNotTrusted`, the offer state, and the second `enter`.
- Data ownership: `projects` owns the project store. Claude Code owns `~/.claude.json`. `ccl` only reads it.
- Deployment: a local binary at `~/.local/bin/ccl`
- API versioning: not applicable

CLI: `ccl project add` checks trust as now. On `ErrNotTrusted`, with no `--json` and a terminal on both standard input and output, it asks `Open Claude Code in {folder} to accept the trust prompt? [y/N]`. Any answer but `y` or `yes` fails with the trust error. On yes, it opens a Terminal window through `terminal.Terminal.Open` with command `claude` in the folder. It then runs `CheckTrusted` every 2 seconds for up to 2 minutes. When the check passes, it saves the project and prints the usual line. On timeout, it fails with the last trust error, which names the folder.

TUI: `Backend.AddProject` returns an error that wraps `tui.ErrNotTrusted` when Claude Code does not trust the folder. The model keeps the offer and sets the status `{folder} is not trusted by Claude Code. Press enter to open Claude Code there and wait. Any other key cancels.` A second `enter` sets the status `Waiting up to 2 minutes for you to accept the trust prompt in {folder}` and calls `Backend.AddProjectAfterTrust(path, name)`. That call opens the window, polls, and saves, as the CLI does. Any other key cancels the offer.

Window: the name is `trust-{folder base name}`. The registry holds no entry, so the next list does not show it.

## Component Paths
- src/cli/
- src/tui/
- docs/
- plan/

## Scope
- In: the CLI offer and wait, the TUI offer, the backend method, tests, and docs
- Out: writing `~/.claude.json`, a registry entry for the window, and any change to `CheckTrusted`
- Deferred: nothing

## Assumptions
- Claude Code writes `hasTrustDialogAccepted: true` to `~/.claude.json` when the human accepts the prompt. Impact if wrong: the wait times out and the add fails as it does today.
- `claude` is on the path that the launcher script sees. Impact if wrong: the window shows an error, and the wait times out.

## Risks
- The human closes the window before accepting (likelihood medium, impact low). The wait times out after 2 minutes and the add fails with the folder named.
- A TUI wait blocks the add prompt for up to 2 minutes (likelihood low, impact low). The command runs in the background, and the lists keep refreshing.

## Dependencies
- Upstream: the `projects` and `terminal` components
- Downstream: none
- Approved dependencies: none

## Active Skills
None

## Skill Map
| Requirement | Best-fit Skill | Rationale |
|-------------|----------------|-----------|
| REQ-001 - cli-trust-offer | ravintio-implement | Go change in `cli`, with tests and docs |
| REQ-002 - tui-trust-offer | ravintio-implement | Interface and key flow changes in `tui`, with tests and docs |

## Repo Instructions
`agent-permissions.md`: the agent commits, pushes non-`main` branches, creates PRs, and polls CI. It never merges into `main`, never pushes or commits on `main`, and never force-pushes.

`grep-tests-before-moving-files.md`: before a step moves or renames a source file, grep every test folder for its old path.

## Confirmation
Human confirmed this design before proceeding: draft-accepted (initiative) // Date and Time confirmed: 09 Dec 2026 @ 05:30 a.m. GMT
