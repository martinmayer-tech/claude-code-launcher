# Verification report - 0000020-hub-session

The agent built `ccl` with `go build ./src/cli/cmd/ccl` and ran it on macOS. It set `HOME` to a temporary folder for the registry run. It started no real Terminal window, because the Automation grant is human-verified. The success paths run against the terminal fake in the Go tests.

| Criterion | Method | Outcome | Observation |
|-----------|--------|---------|-------------|
| REQ-001 AC-1 | `TestReq001AllowlistExact`, and a throwaway program that called `hub.Install` on a temporary folder | verified | `settings.json` holds exactly the rules for list, open, resume, close, and repos under `allow`. |
| REQ-001 AC-2 | `TestReq001AskAndDenyLists`, and the same program | verified | `ask` holds update, restart, and `close *--all*`. `deny` holds install and uninstall. |
| REQ-001 AC-3 | `TestReq001TrustRulesAndModes` | verified | `CLAUDE.md` holds both trust rules. The folder has mode `0700` and each file has mode `0600`. |
| REQ-002 AC-1 | `TestReq002ArgvAndEntry` and `TestReq002HubStartJSON` | verified | The launcher script holds `--session-id`, the id, `--name hub`, and `--remote-control Launcher`. The registry holds one running entry with `hub: true`. |
| REQ-002 AC-2 | `TestReq002FailedWriteClosesWindow` | verified | The fake holds no window after a failed write. |
| REQ-002 AC-3 | Ran `ccl hub stop`, `ccl hub`, and `ccl hub start extra`. Ran `ccl hub start` against a registry that holds a plain session named `hub`. | verified | Each bad call exits 2 with `usage: ccl hub start`. The name clash exits 1 with `not the hub` and opens no window. |
| REQ-003 AC-1 | `TestReq003SecondCallOpensNothing` | verified | The second call reports `alreadyRunning` and the fake holds one window. |
| REQ-003 AC-2 | `TestReq003SecondCallOpensNothing` | verified | The registry holds exactly one entry flagged `hub`. |
| REQ-003 AC-3 | `TestReq003RaceLoserClosesWindow` | verified | The loser closes its window and reports `alreadyRunning`. |
| REQ-004 AC-1 | `TestReq004ResumeArgv` | verified | The launcher holds `--resume {id}` and no `--session-id`. The entry keeps its session id and hub flag. |
| REQ-004 AC-2 | `TestReq004StatusTextCleaned` | verified | The text loses its escape character and stops at 4096 bytes. |
| REQ-004 AC-3 | `TestReq004StatusMissing` | verified | A missing file gives an empty status and a successful start. |
| Chart: real `ccl hub start` shows a hub window with Remote Control named Launcher | Needs the Automation grant and a claude.ai login | not-verifiable | The human runs it and records the result, per the chart decision row. |
| Brief: `close --all` prompts in a real hub | Needs a real hub session | not-verifiable | The human runs it. |
| Brief: macOS CI job passes | Needs a GitHub Actions run | not-verifiable | The first CI run on the PR checks it. |

The run found no defect.

Local gate results:

- `gofumpt -l .` printed nothing.
- `golangci-lint run ./...` reported 0 issues.
- `go test -race ./...` passed with 92.2% statement coverage.
- `scripts/coverage-gate.sh 80` and `scripts/file-gates.sh .` passed.
- This machine has no `govulncheck`. CI runs it.
