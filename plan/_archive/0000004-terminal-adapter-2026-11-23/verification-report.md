# Verification report - 0000004-terminal-adapter

The agent ran `go test -race -count=1 -v ./src/terminal`, built the module with `go build ./...`, and compiled both AppleScript files with `osacompile`. The launcher test executed a real launcher script with a stub program. The agent opened no Terminal window, because the unattended session has no Automation grant.

| Criterion | Method | Outcome | Observation |
|-----------|--------|---------|-------------|
| REQ-001 AC-1 | Ran `TestReq001OpenReturnsWindow` | verified | Title `ccl:api:uuid-1`, a window id, a tty, and a launcher file |
| REQ-001 AC-2 | Ran `TestReq001RejectsInvalidRequest` with 7 invalid requests | verified | Each returns `ErrInvalid` and the launcher folder holds no file |
| REQ-001 AC-3 | Ran `TestReq001CloseTwice` | verified | The second close returns `ErrWindowNotFound` |
| REQ-002 AC-1 | Ran `TestReq002HostileValuesStayOneArgument`. It executes the launcher with a stub that prints its arguments. | verified | 9 hostile values arrived unchanged as 9 arguments. No `PWNED` file appeared. |
| REQ-002 AC-2 | Ran `TestReq002FileModes` | verified | The folder and the launcher have mode `0700` |
| REQ-002 AC-3 | Ran `TestReq002RejectsSharedFolder` | verified | A `0755` folder returns `ErrInvalid` and holds no launcher |
| REQ-003 AC-1 | Ran `TestReq003FixedArgv` with a hostile name | verified | One call to `/usr/bin/osascript` with the script path, the launcher path, and the title as 3 arguments |
| REQ-003 AC-2 | Ran `TestReq003ScriptSourceHoldsNoUserText` | verified | Each script file equals its embedded source, holds no caller text, and has mode `0600` |
| REQ-003 AC-3 | Ran `TestReq003ParsesResult` | verified | Id `42` and tty `/dev/ttys003` |
| REQ-004 AC-1 | Ran `TestReq004Timeout` with a 20 millisecond timeout | verified | `ErrTimeout` in well under 1 second, and no launcher left behind |
| REQ-004 AC-2 | Ran `TestReq004Permission` | verified | `ErrPermission`, and the message names Automation |
| REQ-004 AC-3 | Ran `TestReq004WindowNotFound` | verified | `ErrWindowNotFound` |
| REQ-005 AC-1 | Ran `TestReq005ContractFake` and `TestReq005ContractAdapterWithEmulatedTerminal` | verified | 5 cases pass on each target |
| REQ-005 AC-2 | Ran `TestReq005ContractRealTerminal` with `CCL_E2E` unset | verified | The test skips and names `CCL_E2E=1` |
| REQ-005 AC-3 | Ran the hostile-name contract case | verified | The title holds the name unchanged and the launcher quotes the folder |
| Brief: both AppleScript files compile | Ran `osacompile` on each file, then `scripts/file-gates.sh .` | verified | Both compile and the gate exits 0 |
| Chart: contract suite passes against real Terminal | Needs the Automation grant | not-verifiable | The human runs `CCL_E2E=1 go test ./src/terminal/` and records the result. The chart marks it `local`. |
| Brief: CI job passes on macOS | Needs a GitHub Actions run | not-verifiable | The first CI run on the PR checks it. |

Local gate results:

- `gofumpt -l .` printed nothing.
- `golangci-lint run ./...` reported 0 issues.
- `govulncheck ./...` found no vulnerability.
- `go test -race ./...` passed with 93.8% statement coverage in total and 91.8% in `src/terminal`.
- `scripts/coverage-gate.sh 80` and `scripts/file-gates.sh .` passed.
- `go.mod` holds no `require` line.
