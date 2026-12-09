# Security report - 0000112-project-add-offers-the-trust-prompt

## Findings

| Finding | Location | Severity | Mitigation |
|---------|----------|----------|------------|
| The folder path reaches the launcher script | `src/cli/project_trust.go` `openAndWaitForTrust` | Low | The path passes as `OpenRequest.Dir`. The `terminal` component writes the launcher with its own quoting, and `validate` refuses a NUL byte. The path never joins a script line in `ccl`. |
| The answer text reaches no command | `src/cli/project_trust.go` `askToOpen` | Low | The code compares the trimmed, lower-case line to `y` and `yes`. Nothing else uses it. |
| `ccl` could write the Claude Code state file | `src/cli/project_trust.go` `waitForTrust` | Low | The wait calls `CheckTrusted`, which only reads. The step adds no write to `~/.claude.json`. |
| The wait ties up the add for 2 minutes | `src/cli/project_trust.go` `waitForTrust` | Low | The wait stops at `trustWaitFor`. The TUI runs it as a background command. |
| The window holds no registry entry | `src/cli/project_trust.go` | Low | The human closes it. The launcher file stays until the next launcher prune removes it. |

## Credentials, paths, and dependencies

- The step reads no credential and adds no dependency.
- `govulncheck ./...` reports no vulnerabilities.

## Risk register

- R-001 stays accepted. A closed window ends in a timeout and an error that names the folder.
- R-002 stays accepted. `CheckTrusted` fails closed.
- R-003 holds. The path passes as the working folder only.

## Overall risk

Low. No critical or high finding stays open.
