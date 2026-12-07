# Design - 0000100-copy-and-paste-in-the-tui

## Feature
- Problem: the TUI prompts take no pasted text, and the human can't copy a project path or a session id out of the TUI.
- Adoption mode: standard-iterative
- Feature ID: 0000100-copy-and-paste-in-the-tui
- Discovery: see `plan/current/discovery.md`

## Product Layer
- User stories:
  - US-001: As a `ccl` user, I press Cmd+V in a prompt, so that the clipboard text fills the field
  - US-002: As a `ccl` user, I drag over any text on screen, so that it reaches the clipboard on release
- Acceptance criteria confirmed: 3
- Constraints: macOS. No new dependency.
- Integrations: `/usr/bin/pbcopy` and `/usr/bin/pbpaste`, run by the `cli` component

## Architecture Layer
- Latency target: deferred, recorded in scope
- Availability target: not applicable to a local command
- Scalability target: not applicable
- Security: no auth. The `cli` backend runs fixed binaries with no shell and passes the text on stdin. It builds no command line from the text.
- Data privacy: no regulated data. The TUI copies only text that the screen already shows.
- Observability: the status line shows the copy count or the error
- Cost boundary: not constrained

## Engineering Layer
- Stack: Go, Bubble Tea v2, GitHub Actions. Build target: local
- Components: `tui` adds `Backend.Copy` and `Backend.Paste`, the paste handler, and the mouse selection. `cli` implements both with `pbcopy` and `pbpaste`.
- Data ownership: none. The clipboard belongs to macOS.
- Deployment: a local binary at `~/.local/bin/ccl`
- API versioning: not applicable

`Backend` gains `Copy(text string) error` and `Paste() (string, error)`. The `tui` component runs no process.

Paste: a `tea.PasteMsg` inserts its content at the field cursor of an open prompt and drops every newline. With no prompt open, the model ignores it. `ctrl+v` in a prompt calls `Backend.Paste` and inserts the result the same way.

Copy on select: a left press records the anchor cell and still selects the row under it. Motion with the button held moves the other end. The selection runs from the anchor to the pointer in reading order, over the plain text of the screen, and shows in reverse video. On release with the pointer off the anchor, the model calls `Backend.Copy` with the selected text, trailing spaces trimmed on each line. It then shows `{n} characters copied`, or `1 character copied`, or the error. A press and release on one cell clears the selection and copies nothing. Any key press or new press clears a shown selection.

## Component Paths
- src/tui/
- src/cli/
- docs/
- plan/

## Scope
- In: paste into prompts, copy on select in every view, the `Backend` methods, the `cli` implementation, tests, and docs
- Out: a copy key, OSC 52, and any other clipboard tool
- Deferred: nothing

## Assumptions
- Bubble Tea v2 delivers `tea.PasteMsg` for a bracketed paste in Terminal.app. Impact if wrong: Cmd+V does nothing, and `ctrl+v` is the fallback.
- Cell-motion mouse mode reports motion while the left button stays down. Impact if wrong: a drag selects nothing.

## Risks
- A stream selection across the two panes copies text from both (likelihood medium, impact low). The status line shows the count.
- A wide character at a selection edge may drop out (likelihood low, impact low). The cut uses cell widths.

## Dependencies
- Upstream: `pbcopy` and `pbpaste`. The selection code cuts text by cell with `go-runewidth`, which the module already requires directly.
- Downstream: none
- Approved dependencies: none

## Active Skills
None

## Skill Map
| Requirement | Best-fit Skill | Rationale |
|-------------|----------------|-----------|
| REQ-001 - paste-into-prompts | ravintio-implement | Go change in `tui`, with tests |
| REQ-002 - copy-on-select | ravintio-implement | Go change in `tui`, with tests |
| REQ-003 - clipboard-backend | ravintio-implement | Interface change and `cli` implementation, with tests and docs |

## Repo Instructions
`agent-permissions.md`: the agent commits, pushes non-`main` branches, creates PRs, and polls CI. It never merges into `main`, never pushes or commits on `main`, and never force-pushes.

`grep-tests-before-moving-files.md`: before a step moves or renames a source file, grep every test folder for its old path.

## Confirmation
Human confirmed this design before proceeding: draft-accepted (initiative) // Date and Time confirmed: 07 Dec 2026 @ 06:42 p.m. GMT
