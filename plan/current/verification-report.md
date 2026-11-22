# Verification report - 0000002-scaffold-and-gates

The agent built `ccl` with `go build -ldflags "-X .../src/cli.Version=0.1.0" ./src/cli/cmd/ccl` and ran it on macOS. It started no service.

| Criterion | Method | Outcome | Observation |
|-----------|--------|---------|-------------|
| REQ-001 AC-1 | Ran `ccl --version --json` and `ccl --json --version` | verified | stdout `{"version":"0.1.0"}`, exit 0 |
| REQ-001 AC-2 | Ran `ccl --version` | verified | stdout `ccl 0.1.0`, exit 0 |
| REQ-002 AC-1 | Ran `ccl --help` | verified | The output lists `doctor`. Test `TestReq002HelpListsSortedCommands` covers a second command in sorted order. |
| REQ-002 AC-2 | Ran `ccl nope` | verified | stderr holds the usage error, exit 2 |
| REQ-002 AC-3 | Ran `ccl nope --json` | verified | stderr `{"error":"unknown command \"nope\". Run ccl --help."}`, exit 2 |
| REQ-003 AC-1 | Ran `ccl doctor` | verified | `ok   platform: darwin`, exit 0 |
| REQ-003 AC-2 | Test with an injected failing check, then `ccl doctor --json` for the passing shape | verified | The test sees `ok` false and exit 1. The real binary has one passing check only. |
| REQ-004 AC-1 | Piped a 79.9% total into `scripts/coverage-gate.sh 80` in a test | verified | exit 1, output names 79.9 |
| REQ-004 AC-2 | Piped an 80.0% total | verified | exit 0 |
| REQ-004 AC-3 | Tests ran `scripts/file-gates.sh` on a bad `.plist` and a bad `.applescript` | verified | exit 1, output names each file |
| Brief: macOS CI job passes | Needs a GitHub Actions run | not-verifiable | The first CI run on the PR checks it. The chart marks it `CI`. |
| Brief: real Terminal windows | Not part of this step | not-verifiable | Step 2 adds the adapter. |

Local gate results:

- `gofumpt -l .` printed nothing.
- `golangci-lint run ./...` reported 0 issues.
- `govulncheck ./...` found no vulnerability.
- `go test -race ./...` passed with 97.5% statement coverage.
- `scripts/coverage-gate.sh 80` and `scripts/file-gates.sh .` passed.
