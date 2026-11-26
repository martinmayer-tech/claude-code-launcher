# Acceptance evidence - 0000035-resume-by-repo-name

## Checks

| Check | Result |
|-------|--------|
| `gofmt -l src` | No file listed |
| `go vet ./...` | Pass |
| `go test ./...` | Pass in every package. The `cli` package covers 89.2% of statements. |
| Full pack suite in a clean clone | 0 new failing suites. 57 suites fail on the base commit and fail the same way here. |
| Archetype gates | No gates installed |
| Self-corrections | 0 |

## Security

No critical or high finding. Two informational findings. See `plan/current/security-report.md`.

## Execution evidence

The agent ran the built binary against a temporary root. Five of five checked criteria verified. One criterion is not verifiable: a real `claude --resume` run needs a login and an Automation grant. See `plan/current/verification-report.md`.

## Docs edit pass

Six changed docs. `prose-check.mjs check` exits 0. No subagent pass ran because the script found nothing and the edits are short.

## Inherited failures

57 suites fail on the base commit. The list is in `plan/current/baseline-failures.md`.
