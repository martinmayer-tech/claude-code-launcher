# Acceptance evidence - Hub supervisor

**Feature:** 0000022-hub-supervisor

## Checks

| Check | Result |
|-------|--------|
| `gofumpt -l src` | clean |
| `golangci-lint run ./...` | 0 issues |
| `go test -race ./...` | passes in every package |
| Statement coverage | 89.8% in total, 86.9% in `hub`, 89.4% in `lifecycle`, 86.9% in `cli` |
| `scripts/file-gates.sh` | passes |
| `go mod verify` | all modules verified |
| Pack suites in a clean clone of HEAD | 58 failed suites, all inherited from the base commit, 0 new |
| Self-correction cycles | 0 |

OS gap: local macos, CI ubuntu.

## Security

0 critical or high findings. The report lists 9 findings, all low or informational. See `plan/current/security-report.md`.

## Execution

| Criterion | Outcome |
|-----------|---------|
| A missing hub reopens once | verified |
| A running hub opens no window | verified |
| A fourth failure within 10 minutes writes `hub unhealthy` and opens nothing | verified |
| A held lock or an open job opens nothing, and the binary exits 0 | verified |
| A bad argument exits 2 | verified |
| The plist holds `RunAtLoad`, `StartInterval`, and `hub ensure`, and `plutil -lint` accepts it | verified |
| `install` and `remove` call `launchctl` in order | verified |
| Statement coverage is 80% or more | verified |
| A real launchd agent reopens a closed hub | not-verifiable. The human runs it. |
| `ccl hub agent install` loads under the real `launchctl` | not-verifiable. The human runs it. |

## Docs edit pass

The changed docs hold `docs/*.md` and `src/*/docs/*.md`. `prose-check.mjs check` exits 0 for each. The agent dispatched no subagent for the pass.
