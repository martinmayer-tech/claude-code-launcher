# Design - 0000092-script-renders-the-tui-images

## Feature
- Problem: each TUI step writes a throwaway loop to render captured frames, and a loop can wait on stdin.
- Adoption mode: standard-iterative
- Feature ID: 0000092-script-renders-the-tui-images
- Discovery: see `plan/current/discovery.md`

## Product Layer
- User stories:
  - US-001: As a developer of `ccl`, I run one script, so that every captured frame becomes a PNG
- Acceptance criteria confirmed: 1
- Constraints: macOS. Bash 3.2.
- Integrations: `freeze`

## Architecture Layer
- Latency target: 13 captures render in under 30 seconds
- Availability target: not applicable to a local script
- Scalability target: not applicable
- Security: no auth. The script passes file paths to `freeze` as quoted arguments.
- Data privacy: no regulated data
- Observability: one line for each image and a line for each error
- Cost boundary: not constrained

## Engineering Layer
- Stack: Bash, Go tests, GitHub Actions. Build target: local
- Components: `tui` documents and tests the script. `scripts/render-tui-images.sh` is a repo script.
- Data ownership: unchanged
- Deployment: none. The script is a dev tool.
- API versioning: not applicable

The script takes a capture folder and an output folder, and creates the output folder. It renders each `{name}.ansi` to `{name}.png` at 900 by 560 pixels, which holds 100 by 30 cells. It reads stdin from `/dev/null`. A light capture uses `--theme github` and a white background. A light capture is a file named `light-*`, or `{prefix}-light-*` as the capture test writes it. The script looks for `freeze` on `PATH`, then at `~/go/bin/freeze`. It exits 2 on wrong arguments. It exits 1 if the folder holds no capture, `freeze` is missing, or a render fails. `--help` prints the usage and the box glyph gap.

## Component Paths
- scripts/
- src/tui/
- docs/
- plan/

## Scope
- In: the script, its tests, and docs
- Out: a new font, a change to the capture test, and a CI install of `freeze`
- Deferred: nothing

## Assumptions
- A window of 900 by 560 pixels holds 100 by 30 cells in the default font. Impact if wrong: an image cuts off a frame.
- The chart's `light-*` row covers a light capture with a prefix. Impact if wrong: a prefixed light capture gets a white background that the chart did not ask for.

## Risks
- `freeze` draws some glyphs as boxes (likelihood high, impact low). The help text notes the gap.
- CI has no `freeze` (likelihood high, impact low). CI tests use a stand-in, and a local test runs the real tool.

## Dependencies
- Upstream: `freeze`
- Downstream: none
- Approved dependencies: `freeze` v0.2.2 at `~/go/bin/freeze` (a dev tool, not linked into `ccl`)

## Active Skills
None

## Skill Map
| Requirement | Best-fit Skill | Rationale |
|-------------|----------------|-----------|
| REQ-001 - render-script | ravintio-implement | A Bash script with a Go test |

## Repo Instructions
`agent-permissions.md`: the agent commits, pushes non-`main` branches, creates PRs, and polls CI. It never merges into `main`, never pushes or commits on `main`, and never force-pushes.

`grep-tests-before-moving-files.md`: before a step moves or renames a source file, grep every test folder for its old path.

## Confirmation
Human confirmed this design before proceeding: draft-accepted (initiative) // Date and Time confirmed: 06 Dec 2026 @ 02:23 a.m. GMT
