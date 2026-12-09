# Verification report - 0000110-clear-exited-sessions

## What ran

- The agent ran `go test -race ./...` with coverage. Every package passed, and coverage was 92.3%.
- The agent ran `go test ./...` in a clean clone of `HEAD` with `clean-clone-test.mjs`.
- The agent built the `ccl` binary and ran it with a temporary `HOME`.
- The `sessions.json` there held two exited entries. One was 19 days old and one was 1 day old.

## Criteria

| Criterion | Method | Outcome | Evidence |
|-----------|--------|---------|----------|
| REQ-001 AC-1 to AC-3 | Unit tests | verified | `TestReq001PruneExited*` in `src/sessions/prune_exited_test.go` and `TestReq001List*` in `src/cli/list_test.go` pass |
| REQ-001 on the real binary | `ccl list`, then `ccl list --prune`, then `ccl list` | verified | `ccl list` showed only the 1-day entry and exited 0. `--prune` printed `pruned recent` and the next list read `no sessions`. |
| REQ-001 usage error | `ccl list --bogus` | verified | Exit 2 with `usage: ccl list [--json] [--prune]` |
| REQ-001 help page | `ccl help list` | verified | The page lists `--prune` and the 7-day drop |
| REQ-002 AC-1 to AC-3 | Unit tests with a temporary registry | verified | `TestReq002*` in `src/cli/tui_forget_test.go` pass |
| REQ-003 AC-1 to AC-3 | Unit tests with the fake backend | verified | `TestReq003*` in `src/tui/forget_test.go` pass |
| Initiative criterion | `TestReq001ListDropsExitedEntriesOlderThanSevenDays` and `TestReq001ListPruneRemovesEveryExitedEntry` | verified | With an 8-day exited, a 1-day exited, and a running entry, `ccl list` keeps the last two and `--prune` keeps only the running one |
| The `x` key on a real screen | Not run | not-verifiable | A key press needs a signed-in terminal with live sessions. The unattended run uses the fake backend. The human presses `x` twice on an exited row. |
