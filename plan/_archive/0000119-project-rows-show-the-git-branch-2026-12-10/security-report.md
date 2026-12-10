# Security Report - 0000119-project-rows-show-the-git-branch

| Finding | Location | Severity | Mitigation |
|---------|----------|----------|------------|
| A `filter` setting in a project's `.git/config` can run a command during `git status` | `src/cli/project_git.go:97` (`readGitState`) | Medium | Not mitigated. The human adds each project and trusts it in Claude Code first. Risk R-001. |
| `git` comes from the `PATH` | `src/cli/project_git.go:25` | Low | Go refuses a program found through a relative `PATH` entry |
| A crafted branch name could reach the terminal | `src/tui/branch.go` | Low | `git` reports `(unknown)` for a `HEAD` with control characters. A test run observed this. |
| A repository monitor command or index lock | `src/cli/project_git.go:97` | Low | `core.fsmonitor=false` and `--no-optional-locks` |
| A project path read as a flag | `src/cli/project_git.go:97` | Low | The path follows `-C` as its own argument, with no shell |

- Credentials: none handled. New dependencies: none.
- Overall risk: low. No critical or high finding.
- Top action: none before release. Review R-001 if `ccl` ever lists folders the human did not add.
