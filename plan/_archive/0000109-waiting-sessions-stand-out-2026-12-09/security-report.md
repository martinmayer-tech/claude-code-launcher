# Security report - 0000109-waiting-sessions-stand-out

## Findings

| Finding | Location | Severity | Mitigation |
|---------|----------|----------|------------|
| Session or project names reach AppleScript | `src/cli/tui_notify.go` `Notify` | Low | The script is a fixed list of lines. The title and text follow `--` as arguments and never enter the source. `TestReq002NotifyPassesTheTextThroughArgv` checks this with a hostile text. |
| A text that starts with a dash reads as an `osascript` option | `src/cli/tui_notify.go` `Notify` | Low | The `--` before the arguments ends the option list. |
| A failed run leaks process output into the status line | `src/cli/tui_notify.go` `notifyRun` | Low | The output comes from `osascript` and holds no credential. The line shows on the local screen only. |
| A setting file that other users write | `src/projects/store.go` `SetNotify` | Low | The file is mode 0600 in the private data folder. A bad value means on. |

## Credentials, paths, and dependencies

- The step reads no credential and adds no dependency.
- The step builds no file path from input.
- `govulncheck ./...` reports no vulnerabilities.

## Risk register

- R-001 holds. The checks above mitigate it.
- R-002 holds. Tests swap the runner.
- R-003 stays accepted. `ccl notify off` silences the notification.
- R-004 has a mitigation. The `--` argument ends the option list, so the risk no longer applies.

## Overall risk

Low. No critical or high finding stays open.
