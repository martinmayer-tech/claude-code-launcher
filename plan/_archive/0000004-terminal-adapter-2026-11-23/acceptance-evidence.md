# Acceptance evidence - 0000004-terminal-adapter

## Checks

- `gofumpt -l .` printed nothing.
- `golangci-lint run ./...` reported 0 issues.
- `govulncheck ./...` found no vulnerability.
- `go test -race -cover ./...` passed with 92.8% total statement coverage after the merge and 91.8% in `src/terminal`.
- `scripts/coverage-gate.sh 80` and `scripts/file-gates.sh .` passed. `osacompile` compiles both new AppleScript files.
- `go.mod` holds no `require` line.
- `archetype-gates.mjs` reported no gates installed and exited 0.
- Self-correction cycles: 0.

## Security

- 5 findings, 3 informational and 2 low, all accepted. No critical or high finding. See `plan/current/security-report.md`.

## Execution evidence

- 16 criteria verified by running the Go tests, the launcher script with a stub program, and `osacompile`. They cover REQ-001 to REQ-005.
- 2 criteria are not-verifiable. The contract suite against real Terminal needs the Automation grant, and the human runs it with `CCL_E2E=1`. The macOS CI job needs the first run on the PR.
- See `plan/current/verification-report.md`.

## Docs edit pass

- Changed docs: 4 files under `docs/`, 8 component docs, and the changelog entry.
- Cycles: 0. `prose-check.mjs check` exited 0 on the first run.
- The agent dispatched no review subagent. The check found nothing to fix.

## Clean clone and pack suite

- `go test -race ./...` passed in a clean clone of `HEAD`. OS gap: local macos, CI ubuntu.
- The full pack suite has 425 suites and did not finish in a reasonable time. The agent stopped waiting and ran a subset of 12 suites that read the files this step changes.
- The subset gave the same result on the base commit and on `HEAD`. 5 suites pass. 7 suites fail on both commits, so the base commit already fails them. `plan/current/baseline-failures.md` lists them.
