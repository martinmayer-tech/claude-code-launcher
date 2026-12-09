# Security report - 0000108-enter-brings-a-live-session-forward

## Findings

| Finding | Location | Severity | Mitigation |
|---------|----------|----------|------------|
| A corrupt registry window id reaches AppleScript | `src/terminal/osascript.go` `AppleScript.Focus` | Low | `checkWindowID` allows digits only and runs before the script. The id travels through argv and never enters the script source. |
| A window id from a stale entry raises the wrong window | `src/cli/tui_focus.go` | Low | Terminal reuses no window id inside one login session. A missing window returns an error. |
| Injection through the session name | `src/cli/tui_focus.go` | Low | The name only selects a registry entry. It never reaches a process or a path. |

## Credentials, paths, and dependencies

- The step reads no credential and adds no dependency.
- The step builds no file path from input.
- `govulncheck ./...` reports no vulnerabilities.

## Risk register

- R-001 stays accepted. The call returns an error for a closed window.
- R-002 holds. The checks above mitigate it.
- R-003 holds. Tests use a stub runner and the fake.
- R-004 stays accepted.

## Overall risk

Low. No critical or high finding stays open.
