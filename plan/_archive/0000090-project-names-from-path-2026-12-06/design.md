# Design - 0000090-project-names-from-path

## Feature
- Problem: `ccl project add` gives a nested folder a generic name, so a `ccl` user renames it by hand.
- Adoption mode: standard-iterative
- Feature ID: 0000090-project-names-from-path
- Discovery: see `plan/current/discovery.md`

## Product Layer
- User stories:
  - US-001: As a `ccl` user, I add a nested folder, so that its name shows its repo
  - US-002: As a `ccl` user, I set the projects folder, so that names start below it
  - US-003: As a TUI user, I add a project, so that the name prompt offers the same name as the command
- Acceptance criteria confirmed: 5
- Constraints: macOS. No new dependency. Existing project names stay.
- Integrations: none

## Architecture Layer
- Latency target: `ccl project add` reads one more small file. No measurable change.
- Availability target: not applicable to a local command
- Scalability target: not applicable
- Security: no auth. The data is a local folder path, private to the user (mode 600). The joined name still passes the name rule before any path join.
- Data privacy: no regulated data
- Observability: error lines that name the `root` file
- Cost boundary: not constrained

## Engineering Layer
- Stack: Go. Testing: go test. CI: GitHub Actions. Build target: local
- Components:
  - `projects` stores the projects folder and computes the default name
  - `cli` adds `ccl project root` and uses the default name
  - `tui` asks its backend for the default name
- Data ownership: `projects` owns the new `root` file beside the `motion` file
- Deployment: a local binary at `~/.local/bin/ccl`
- API versioning: not applicable

### The `root` file

The file is `~/Library/Application Support/ccl/root`. It holds one absolute folder path. A missing file means `~/d`. If the file can't be read or holds no absolute path, `ccl` fails and names the file.

### The default name

1. If the folder sits below the projects folder, join each part of the relative path with a hyphen.
2. Otherwise use the folder name. The projects folder itself keeps its folder name.

`ccl` compares the paths as given first. It then compares their symlink-resolved forms.

### The command

`ccl project root` prints the projects folder. `ccl project root {path}` saves a folder that exists, as an absolute path, and prints it. `--json` prints `{"root"}`.

### The TUI

`tui.Backend` gains `DefaultName(path)`. The `cli` backend returns the same name as `ccl project add`. If it fails, the prompt opens empty and the status line shows the error.

## Component Paths
- src/projects/
- src/cli/
- src/tui/
- docs/
- plan/

## Scope
- In: the setting, the command, the default name, the TUI prompt, tests, and docs
- Out: renaming existing projects
- Deferred: nothing

## Assumptions
- Two folders can give the same name, such as `a-b/c` and `a/b-c`. Impact if wrong: none, because the second add fails and `--name` fixes it.
- macOS path case matches what the user types. Impact if wrong: a path in the wrong case gets the folder name.

## Risks
- A user's script expects the old default name (likelihood low, impact low). `--name` keeps the old name.

## Dependencies
- Upstream: none
- Downstream: none
- Approved dependencies: none

## Active Skills
None

## Skill Map
| Requirement | Best-fit Skill | Rationale |
|-------------|----------------|-----------|
| REQ-001 - projects-folder-setting | ravintio-implement | Go store and command |
| REQ-002 - default-name | ravintio-implement | Go name rule |
| REQ-003 - tui-prompt | ravintio-implement | Go interface change |

## Repo Instructions
`agent-permissions.md`: the agent commits, pushes non-`main` branches, creates PRs, and polls CI. It never merges into `main`, never pushes or commits on `main`, and never force-pushes.

`grep-tests-before-moving-files.md`: before a step moves or renames a source file, grep every test folder for its old path.

## Confirmation
Human confirmed this design before proceeding: draft-accepted (initiative) // Date and Time confirmed: 06 Dec 2026 @ 02:23 AM GMT
