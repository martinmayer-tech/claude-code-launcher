# Design - 0000090-project-names-from-path

## Feature
- Problem: `ccl project add` names a nested folder after its last part, so the name hides its repo.
- Adoption mode: standard-iterative (signal: source in `src/` beside archives in `plan/_archive/`)
- Feature ID: 0000090-project-names-from-path
- Discovery: see `plan/current/discovery.md` (raw discovery findings. Do not embed them here. This document records confirmed decisions only)

## Product Layer
- User stories:
  - US-001: As a launcher user, I show or set the projects folder, so that names start from my own root.
  - US-002: As a launcher user, I add a nested folder and get a name from its path, so that I know its repo.
  - US-003: As a TUI user, I see the same default name in the add prompt, so that both routes agree.
- Acceptance criteria confirmed: 8
- Constraints: `projects` and `tui` import no other component. `ccl --help` stays under 0.5 seconds.
- Integrations: none

## Architecture Layer
- Latency target: `ccl --help` stays under 0.5 seconds
- Availability target: deferred - recorded in scope
- Scalability target: deferred - recorded in scope
- Security: no new auth. The path argument is local input. The name rule still runs before any path join. Data classification: local folder paths.
- Data privacy: no regulated data
- Observability: standard defaults
- Cost boundary: not constrained

## Engineering Layer
- Stack: Go 1.27 / none / none / none / none / none / none / GitHub Actions / local build
- Components:
  - `projects` (existing): `root.go` reads and writes the `root` file and builds the default name.
  - `cli` (existing): `ccl project root [path]`, the default name in `addProject`, the help pages, and `tuiBackend.DefaultName`.
  - `tui` (existing): `Backend` gains `DefaultName(path)`, and the name prompt calls it.
- Data ownership: `projects` owns the `root` file beside the `projects/` folder.
- Deployment: the same `ccl` binary.
- API versioning: not applicable

### Decisions

- The `root` file sits beside the `motion` file and holds one absolute path. A missing, unreadable, empty, or relative value means `~/d`.
- `Store.Root(home)` returns the folder. `Store.SetRoot(path)` writes it through `writeAtomic`.
- `projects.DefaultName(root, folder)` joins the parts of the relative path with a hyphen. A folder directly under the root keeps its own name, because the path has one part.
- The root itself and a folder outside the root use the folder name.
- `DefaultName` compares the given forms and the resolved forms of both paths, so a symlinked root still matches. The given forms win.
- `ccl project root {path}` expands `~`, makes the path absolute, and fails for anything but an existing folder. It saves the absolute path.
- `ccl project root --json` returns `{"root": path}`, with or without an argument.
- A joined name that breaks the name rule fails as an invalid folder name does today, and the error points to `--name`.
- The TUI prompt asks the backend for the default. The backend expands `~` and makes the path absolute. It returns an empty string for `/` or an empty path.
- The step renames no existing project.

## Component Paths
<!-- List every folder the plan writes. gate-write blocks writes outside this list. -->
- src/projects/
- src/cli/
- src/tui/
- docs/
- plan/current/
- plan/backlog/
- plan/changelog/
- plan/retrospectives/
- plan/postmortems/
- plan/_archive/
- ravintio-zero/

## Scope
- In: the `root` setting, the default name, the TUI add prompt, the help pages, and the docs
- Out: a rename of existing projects, a root setting in the TUI, and any change to the name rule
- Deferred: availability and scalability targets, which block nothing

## Assumptions
- The filesystem compares the root and the folder by exact case - impact if wrong: a differently cased path gets the folder name only.

## Risks
- R-001: Two folders give one joined name, such as `a/b-c` and `a-b/c`. Likelihood low, impact low. Mitigation: the store refuses a taken name, and `--name` overrides it.
- R-002: A path part holds a space, so the joined name fails the name rule. Likelihood low, impact low. Mitigation: the error points to `--name`.

## Dependencies
- Upstream: none.
- Downstream: none.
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
Human confirmed this design before proceeding: yes (draft-accepted (initiative)) // Date and Time confirmed: 05 Dec 2026 @ 01:47 AM GMT
