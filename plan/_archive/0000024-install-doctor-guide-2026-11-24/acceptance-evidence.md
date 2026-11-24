# Acceptance evidence - Install, doctor, and user guide

**Feature:** 0000024-install-doctor-guide

## Checks

| Check | Result |
|-------|--------|
| `gofumpt -l .` | clean |
| `golangci-lint run ./...` | 0 issues |
| `go test -race ./...` | passes in every package |
| Statement coverage | 90.3% in total |
| `scripts/file-gates.sh` | passes |
| Pack suites in a clean clone of HEAD | 58 failed suites, all inherited from the base commit, 0 new |
| Self-correction cycles | 0 |

OS gap: local macos, CI ubuntu.

## Security

0 critical or high findings. The report lists 10 findings, all low or informational. See `plan/current/security-report.md`.

## Execution

| Criterion | Outcome |
|-----------|---------|
| An install then uninstall against a temporary HOME leaves no file | verified |
| Each doctor check reports `ok`, `warn`, or `fail`, with a fix when not `ok` | verified |
| A warning exits 0 and a failure exits 1 | verified |
| `CCL_SIGN_ID` selects the signing identity, and unset signs ad hoc | verified |
| A bad identity writes nothing and exits 2 | verified |
| A bad argument exits 2 | verified |
| `codesign --force --sign -` works on a copy of the binary | verified |
| The pmset, defaults, and `claude --help` parsers match the real output on this Mac | verified |
| Each probe reports `ok` or `fail` with a fix, and cleans up | verified with fakes |
| The guide holds the three sections and every doctor check | verified |
| Statement coverage is 80% or more | verified |
| The three probes pass on a real Mac | not-verifiable. The human runs `ccl doctor` after delivery. |
| `ccl install` loads the agent under the real `launchctl` | not-verifiable. The human runs it. |
| `CCL_SIGN_ID` with a real certificate signs the binary | not-verifiable. The human runs it. |

## Docs edit pass

The changed docs hold `docs/*.md` and `src/*/docs/*.md`. `prose-check.mjs check` exits 0 for each. The agent dispatched no subagent for the pass.
