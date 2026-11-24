# Acceptance evidence - 0000014-resume-session

## Checks

- `gofumpt -l .` printed nothing.
- `golangci-lint run ./...` reported 0 issues.
- `govulncheck ./...` found no vulnerability.
- `go test -race -cover ./...` passed with 92.7% total statement coverage and 93.4% in `src/resume`.
- `scripts/coverage-gate.sh 80` and `scripts/file-gates.sh .` passed.
- `go.mod` holds no `require` line.
- `archetype-gates.mjs` reported no gates installed and exited 0.
- Self-correction cycles: 0.

## Security

- 6 findings, 3 informational and 3 low, all accepted. No critical or high finding. See `plan/current/security-report.md`.

## Execution evidence

- 18 criteria verified by running the Go tests and the built `ccl` binary against real transcripts and bad inputs. They cover REQ-001 to REQ-005.
- 2 criteria are not-verifiable. A real `claude --resume` with Remote Control needs a login and an Automation grant, and the human records it. The macOS CI job needs the first run on the PR.
- See `plan/current/verification-report.md`.

## Docs edit pass

- Changed docs: 4 files under `docs/`, 7 component docs, 2 `cli` docs, and the changelog entry.
- Cycles: 0. `prose-check.mjs check` exited 0 on the first run.
- The agent dispatched no review subagent. The check found nothing to fix.

## Clean clone and pack suite

- `go test -race ./...` passed in a clean clone of `HEAD`. OS gap: local macos, CI ubuntu.
- The full pack suite has 425 suites and runs for more than 10 minutes. The agent re-ran the 7 suites that fail on the base commit.
- All 7 fail on `HEAD` as well, so they are not new. `plan/current/baseline-failures.md` lists them. No other suite ran.
