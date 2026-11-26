# Changelog (0000035-resume-by-repo-name, 26 Nov 2026)

**Feature:** Resume by short repo name
**Version:** set by the merge queue at merge
**PR:** pending

## What changed

- `ccl resume {repo}` accepts the short repo name that `ccl repos` lists, or a unique prefix of it.
- An argument with a `/`, or a leading `~` or `.`, still resolves as a folder path.
- An ambiguous name exits 1 and names each candidate. An unknown name exits 1 with `no repo matches`. An invalid name exits 2.
- `src/cli/resume.go` resolves the name through `openRepoFolder`, the function that `ccl open` uses, and then follows symbolic links.
- The `resume` and `cli` docs describe the new argument.

## Why

The phone user can't type a folder path. Backlog entry 0000027 left `resolveRepo` unset after step 4 merged.

## Deviations

None.

## Validation results

- `go vet` and `go test ./...` pass. The `cli` package covers 89.2% of statements.
- The full pack suite shows 0 new failing suites. 57 suites fail on the base commit.
- The agent ran the built binary against a temporary root. Every criterion except a real `claude --resume` run verified.

## Skipped phases

None.
