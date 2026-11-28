# Acceptance evidence - 0000051-remove-repo-search

## Checks

| Check | Result |
|-------|--------|
| `go test ./...` in a clean clone | pass, 0 failed |
| `go test -race ./...` | pass |
| `golangci-lint run ./...` | 0 issues |
| `gofumpt -l .` | no files listed |
| `govulncheck ./...` | no vulnerabilities |
| Coverage gate (80%) | 90.2% |
| `scripts/file-gates.sh .` | pass |
| `prose-check.mjs` on the changed docs | exit 0 |

Self-corrections: 0. Inherited failing suites: none. The clean-clone run printed `OS gap: local macos, CI ubuntu`.

## Security

No critical or high finding. See `plan/current/security-report.md`.

## Execution evidence

- `ccl repos` exits 2 with the unknown command error. `ccl open` and `ccl resume` fail on an unknown name, a path, and an invalid name. The old `~/.ccl/repos.json` stays unchanged.
- `ccl doctor` prints no line about the old file.
- `ccl open {name}` on real Terminal windows is `not-verifiable`. The unattended step holds no Automation grant. Fake-terminal tests cover the criteria.
- A non-empty `ccl project list` on the real binary is `not-verifiable`. `project add` needs a trusted folder in `~/.claude.json`. A test covers it.

## Departures

- The human dropped REQ-004, the doctor warning, on 2026-11-28. No file names `.ccl`.
- The destructive removal of `src/repos/` ran after the human approved it on 2026-11-28.
- `plan/current/design.md` lists `./product.yml` so the write gate accepts the entry.

## Docs edit pass

The agent edited each changed doc line itself and ran no subagent. `prose-check.mjs` exits 0. The build log records the deviation.
