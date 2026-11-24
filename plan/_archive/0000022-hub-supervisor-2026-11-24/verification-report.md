# Verification Report - Hub supervisor

**Skill:** [validate-and-accept](../../ravintio-zero/skills/ravintio-validate-and-accept/SKILL.md)
**Feature:** 0000022-hub-supervisor

## What ran

The agent built the binary with `go build -o /tmp/ccl11 ./src/cli/cmd/ccl`. It ran the binary with `HOME` set to a temporary folder, so no real registry, window, or launchd job changed. It ran `go test -race ./...` with coverage, `golangci-lint`, `gofumpt`, and `scripts/file-gates.sh`.

## Criteria

| Criterion | Method | Outcome | Observation |
|-----------|--------|---------|-------------|
| A missing hub reopens once | `TestReq001EnsureReopensAMissingHubOnce` with the terminal fake | verified | One window opened and the result read `started`. |
| A running hub opens no window | `TestReq001EnsureOpensNothingWhileTheHubRuns` | verified | The window count stayed at 1. |
| A fourth failure within 10 minutes writes `hub unhealthy` and opens nothing | `TestReq002FourthFailureWritesUnhealthyAndOpensNothing`, and `TestReq002HubEnsureFourthFailureExitsOne` through the command | verified | Three windows, then `ErrUnhealthy`, exit 1, and the file holds `hub unhealthy`. |
| A held lock or an open job opens nothing | The binary with a live pid in `job.lock`, then with a `job.json` in phase `reopening` | verified | `{"action":"skipped","reason":"update job running"}` with exit 0, then `Skipped: a job is open.` with exit 0. No health file appeared. |
| A bad argument exits 2 | The binary with `hub ensure extra` and `hub agent start` | verified | Exit 2 and the usage line `usage: ccl hub start \| ensure \| agent install \| agent remove`. |
| The plist has `RunAtLoad`, `StartInterval`, and the arguments `hub ensure` | `TestReq004InstallWritesThePlist` and `TestReq004PlistPassesPlutil` | verified | The plist holds each key, and `plutil -lint` accepted it. |
| `install` and `remove` call `launchctl` in the right order | `TestReq004InstallAndRemoveCallLaunchctl` with a fake runner | verified | `bootout`, `bootstrap gui/501`, `bootout`, and the plist is gone. |
| Statement coverage is 80% or more | `go tool cover` and `scripts/coverage-gate.sh` | verified | 89.8% in total. The `hub` package reads 86.9%. |
| The hub allowlist stays exact | `TestReq001AllowlistExact` in the full run | verified | The test passes. |
| A real launchd agent opens a Terminal window and reopens a closed hub | not run | not-verifiable | It needs a claude.ai login and an Automation grant, and the agent must not load a real launchd job. The human runs it. |
| `ccl hub agent install` loads under the real `launchctl` | not run | not-verifiable | The test uses a fake `launchctl`, because CI has no GUI session. The human runs it. |
