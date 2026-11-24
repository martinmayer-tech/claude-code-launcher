# Verification report - 0000012-list-close-sessions

The agent built `ccl` with `go build ./src/cli/cmd/ccl` and ran it on macOS with `HOME` set to a temporary folder. It started no real Terminal window, because the Automation grant is human-verified. The success paths run against the terminal fake, with a fake process list and a fake clock.

| Criterion | Method | Outcome | Observation |
|-----------|--------|---------|-------------|
| REQ-001 AC-1 | `TestReq001ListShowsStatus` | verified | The JSON holds both entries. The entry with a window reads `running`, and the entry without one reads `window-lost`. |
| REQ-001 AC-2 | Ran `ccl list` and `ccl list --json` with no registry file | verified | Exit 0. The text reads `no sessions` and the JSON reads `{"sessions":[]}`. |
| REQ-001 AC-3 | `TestReq001ListWindowFailureGivesUnknown` | verified | A failing window list gives status `unknown` and exit 0. |
| REQ-002 AC-1 | `TestReq002ExitSucceeds` and `TestReq002CloseOneJSON` | verified | The fake holds one `/exit`, no signal goes out, the window closes, and the entry reads `exited` with its session id. |
| REQ-002 AC-2 | `TestReq002SigtermAfterFifteenSeconds` | verified | The fake clock shows `SIGTERM` at exactly 15 seconds after `/exit`. The window closes after the process ends. |
| REQ-002 AC-3 | `TestReq002WrongProcessRefuses` and `TestReq002CloseWrongProcessExitsOne` | verified | Another session id, and `vim`, both return `ErrWrongProcess`. The fake records no text and no signal. |
| REQ-002 survivor | `TestReq002StillRunningLeavesWindowOpen` | verified | A process that survives `SIGTERM` fails with `ErrStillRunning` after 25 seconds. The window and the entry stay as they were. |
| REQ-002 child processes | `TestReq002ChildProcessesDoNotRefuse` | verified | An MCP server and a bash child on the tty do not refuse the close. |
| REQ-002 unknown name | Ran `ccl close nope` | verified | Exit 1 and stderr `registry: session not found: "nope"`. |
| REQ-003 AC-1 | `TestReq003CloseAllSkipsHubAndExited` and `TestReq003CloseAllJSON` | verified | The hub and its window stay. The other entries close. |
| REQ-003 AC-2 | `TestReq003CloseAllContinuesAfterFailure` and `TestReq003CloseAllReportsFailureAndExitsOne` | verified | The other entries close, the first reports its error, and the exit code is 1. |
| REQ-003 AC-3 | `TestReq003CloseAllSkipsHubAndExited` | verified | The `exited` entry reads `skipped: exited`. |
| REQ-003 usage | Ran `ccl close`, `ccl close a b`, and `ccl close --all x` | verified | Each prints the usage line and exits 2. |
| REQ-004 AC-1 | `TestReq004ListParsesWindows` | verified | Two window lines parse into two windows, and the script file holds the embedded source. |
| REQ-004 AC-2 | `TestReq004SendPassesTextThroughArgv` and `TestReq004SendRefusesBadInput` | verified | The argv holds the script path, the window id, and `/exit`. Control characters and a bad id return `ErrInvalid`. |
| REQ-004 AC-3 | `TestReq004CloseRemovesLauncherByTitle` and `TestReq004CloseIgnoresBadTitle` | verified | The launcher for the title uuid goes. A title with a bad uuid or a path removes nothing. |
| Brief: AppleScript files compile | `scripts/file-gates.sh .` | verified | `osacompile` accepts all four files. |
| Chart: a real `ccl close` ends a real session | Needs the Automation grant and a claude.ai login | not-verifiable | The human runs it and records the result. |
| Brief: macOS CI job passes | Needs a GitHub Actions run | not-verifiable | The first CI run on the PR checks it. |

The run found no defect.

Local gate results:

- `gofumpt -l .` printed nothing.
- `golangci-lint run ./...` reported 0 issues.
- `go test -race ./...` passed with 92.0% statement coverage.
- `scripts/coverage-gate.sh 80` and `scripts/file-gates.sh .` passed.
