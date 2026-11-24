# Verification report - 0000010-open-session

The agent built `ccl` with `go build ./src/cli/cmd/ccl` and ran it on macOS. It set `HOME` to a temporary folder for each run. It started no real Terminal window, because the Automation grant is human-verified. The success paths run against the terminal fake in the Go tests.

| Criterion | Method | Outcome | Observation |
|-----------|--------|---------|-------------|
| REQ-001 AC-1 | `TestReq001OpenJSONAndArgv` and `TestReq001ArgvInLauncher` | verified | The launcher script holds `--session-id`, the id, `--name`, and `--remote-control`. The JSON holds the name, session id, and window id. |
| REQ-001 AC-2 | Ran `ccl open {folder with no .git}` | verified | stderr names the folder and `.git`, exit 1, and no window opened. |
| REQ-001 AC-3 | Ran `ccl open app` beside `app-api` and `app-web`, and `TestReq001OpenShortName` | verified | The ambiguous name exits 1 and names both candidates. `cat` resolves `catalogue` in the test. |
| REQ-002 AC-1 | `TestReq002SuffixAndExplicitName` | verified | Three opens in one repo take `app`, `app-2`, and `app-3`. |
| REQ-002 AC-2 | `TestReq002OpenNameFlag` | verified | A taken `--name` exits 1 and opens no window. |
| REQ-002 AC-3 | Ran `ccl open {repo} --name a/b` | verified | stderr `invalid session name: "a/b"`, exit 2. |
| REQ-003 AC-1 | `TestReq003RunningEntry` | verified | The registry holds one `running` entry with the repo path, session id, window id, and tty. |
| REQ-003 AC-2 | `TestReq003FailedWriteClosesWindow` | verified | The fake holds no window after a failed write. |
| Brief: unknown name | Ran `ccl open zzz` | verified | Exit 1. |
| Brief: missing folder | Ran `ccl open {missing path}` | verified | Exit 2, stderr names the path. |
| Brief: trust notice | `TestReq001OpenHumanTextSaysTrust` | verified | The text says the session awaits folder trust. |
| Chart: real `ccl open` shows a visible window with Remote Control on | Needs the Automation grant and a claude.ai login | not-verifiable | The human runs it and records the result, per the chart decision row. |
| Brief: macOS CI job passes | Needs a GitHub Actions run | not-verifiable | The first CI run on the PR checks it. |

The run found no defect.

Local gate results:

- `gofumpt -l .` printed nothing.
- `golangci-lint run ./...` reported 0 issues.
- `go test -race ./...` passed with 93.3% statement coverage.
- `scripts/coverage-gate.sh 80` and `scripts/file-gates.sh .` passed.
