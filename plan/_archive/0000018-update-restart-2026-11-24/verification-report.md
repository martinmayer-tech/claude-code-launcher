# Verification report - 0000018-update-restart

The agent built `ccl` with `go build ./src/cli/cmd/ccl` and ran it on macOS with `HOME` set to a temporary folder. It ran `ccl job-run restart` against the real `claude --version` and the real Terminal listing, with no session to close. It ran no `brew upgrade` and no `launchctl bootstrap`, because either would change the human's machine. The upgrade paths run against a fake runner.

| Criterion | Method | Outcome | Observation |
|-----------|--------|---------|-------------|
| REQ-001 AC-1 | `TestReq002SuccessUpgradesAndReopensEverySessionHubLast`, and ran `ccl job-run restart {id}` | verified | `update.json` held both versions, the outcome `restarted`, and the state `done`. A real run read `2.1.330 (Claude Code)` twice. |
| REQ-001 AC-2 | `TestReq002FailureStillReopensEverySession` and `TestReq001ScrubDropsUrlLinesAndCapsLength` | verified | A fake brew printed a Remote Control URL. The status file held no `http` text. |
| REQ-001 AC-3 | `TestReq001StatusRoundTripsWithPrivateModes`, and listed the real folder | verified | The folder read `drwx------` and the file read `-rw-------`. |
| REQ-002 AC-1 | `TestReq002SuccessUpgradesAndReopensEverySessionHubLast`, `TestReq002FailureStillReopensEverySession`, `TestReq002TimeoutStopsTheUpgradeAndReopens` | verified | Each of three outcomes reopened all three sessions. The upgrade call held `HOMEBREW_NO_AUTO_UPDATE=1`. |
| REQ-002 AC-2 | `TestReq002NoCaskSkipsTheUpgrade` and `TestReq002MissingBrewAndFailedListReportNotInstalled` | verified | The outcome read `not-installed`, no `upgrade` call ran, and every session reopened. |
| REQ-002 AC-3 | `TestReq002TimeoutStopsTheWholeProcessGroup` | verified | A real shell started a real `sleep`. After the timeout neither process ran. |
| REQ-002 cask | Ran `brew list --cask` on the host and `TestReq002FindCaskPrefersLatest` | verified | The host lists `claude` and `claude-code@latest`. The exact match picks only `claude-code@latest`. |
| REQ-003 AC-1 | `TestReq003HubClosesWithTheOthersWhenIncluded` | verified | All three sessions read `closed` and the hub carries `hub` true. |
| REQ-003 AC-2 | `TestReq003HubReopensAfterEveryOtherSession` | verified | The hub listed first reopened last. |
| REQ-003 AC-3 | `TestReq003JobFileWithoutHubFieldReadsAsNonHub` and `TestReq003HubFieldOmittedWhenFalse` | verified | A step 8 file reopened in list order. The writer omitted `hub` for a non-hub session. |
| REQ-004 AC-1 | `TestReq004StartWritesPlistAndBootstraps` and `TestReq004UpdateAndRestartPrintTheJobID` | verified | One `bootstrap gui/501 {plist}` call, and the command printed the id. |
| REQ-004 AC-2 | `TestReq004PlistPassesPlutil`, and `scripts/file-gates.sh` | verified | `plutil -lint` exited 0. The plist held absolute paths, `PATH`, and `HOME`. |
| REQ-004 AC-3 | `TestReq004OpenJobRefusesBeforeAnyCall` | verified | `ErrJobOpen`, and the fake `launchctl` saw no call. |
| REQ-004 usage | Ran `ccl update extra`, `ccl restart extra`, `ccl job-run`, `ccl job-run update ../x`, and `ccl job-run rm {id}` | verified | Each printed a usage line and exited 2. |
| REQ-004 help | Ran `ccl --help` and `ccl --help --json` | verified | The help listed `update` and `restart` and omitted `job-run`. |
| Chart: a real `ccl update` closes and reopens real sessions through launchd | Needs a GUI session, the Automation grant, and a claude.ai login | not-verifiable | The human runs it and records the result. |
| Brief: macOS CI job passes | Needs a GitHub Actions run | not-verifiable | The first CI run on the PR checks it. |

Local gate results:

- `gofumpt -l .` printed nothing.
- `golangci-lint run ./...` reported 0 issues.
- `go test -race ./...` passed with 91.3% statement coverage.
- `scripts/coverage-gate.sh 80` and `scripts/file-gates.sh .` passed.
