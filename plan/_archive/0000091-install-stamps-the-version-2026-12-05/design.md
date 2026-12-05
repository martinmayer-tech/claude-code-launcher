# Design - 0000091-install-stamps-the-version

## Feature
- Problem: a plain `go build` and `ccl install` leave a developer with a binary that reports `ccl dev`, with no warning.
- Adoption mode: standard-iterative
- Feature ID: 0000091-install-stamps-the-version
- Discovery: see `plan/current/discovery.md`

## Product Layer
- User stories:
  - US-001: As a developer of `ccl`, I run one script, so that the installed binary reports the release version
  - US-002: As a developer of `ccl`, I see a warning when I install a `dev` binary, so that I know how to fix it
- Acceptance criteria confirmed: 3
- Constraints: macOS. No new dependency.
- Integrations: `git`, `go`

## Architecture Layer
- Latency target: deferred, recorded in scope
- Availability target: not applicable to a local command
- Scalability target: not applicable
- Security: no auth. The script checks the tag against a version pattern before it passes the tag to `-ldflags`.
- Data privacy: no regulated data
- Observability: the warning and the script's error lines
- Cost boundary: not constrained

## Engineering Layer
- Stack: Go, Bash, GitHub Actions. Build target: local
- Components: `cli` prints the warning. `install` does not change. `scripts/install.sh` is a repo script.
- Data ownership: unchanged
- Deployment: a local binary at `~/.local/bin/ccl`
- API versioning: not applicable

The script runs from any folder. It reads the newest tag with `git describe --tags --abbrev=0` and drops the leading `v`. It builds into a temporary folder with `-ldflags`, then runs `ccl install` with its own arguments. If there is no tag, or the tag is not a version, it exits non-zero and installs nothing.

When `cli.Version` is `dev`, `ccl install` adds a warning line to its text output. With `--json`, it adds a `warning` field. The exit code stays 0.

## Component Paths
- src/cli/
- src/install/
- scripts/
- docs/
- plan/

## Scope
- In: the script, the warning, tests, and docs
- Out: a `make install` target, packaging
- Deferred: nothing

## Assumptions
- The newest tag reachable from `HEAD` is the release to report. Impact if wrong: the binary reports an older release.

## Risks
- A checkout without tags makes the script fail (likelihood low, impact low). The error names `git fetch --tags`.

## Dependencies
- Upstream: `git`, `go`
- Downstream: none
- Approved dependencies: none

## Active Skills
None

## Skill Map
| Requirement | Best-fit Skill | Rationale |
|-------------|----------------|-----------|
| REQ-001 - dev-warning | ravintio-implement | Go command change |
| REQ-002 - install-script | ravintio-implement | Bash script with a Go test |

## Repo Instructions
`agent-permissions.md`: the agent commits, pushes non-`main` branches, creates PRs, and polls CI. It never merges into `main`, never pushes or commits on `main`, and never force-pushes.

`grep-tests-before-moving-files.md`: before a step moves or renames a source file, grep every test folder for its old path.

## Confirmation
Human confirmed this design before proceeding: draft-accepted (initiative) // Date and Time confirmed: 05 Dec 2026 @ 01:47 a.m. GMT
