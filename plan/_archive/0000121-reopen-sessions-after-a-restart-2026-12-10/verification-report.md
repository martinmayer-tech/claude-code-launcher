---
title: "Verification Report - 0000121-reopen-sessions-after-a-restart"
summary: "What ran, and what each acceptance criterion showed."
---
# Verification Report - 0000121-reopen-sessions-after-a-restart

## What ran

A `ccl` binary built from the branch ran with a temporary `HOME`. Its registry held three entries. Two were last updated before the last boot, and one after it. None had a live process.

## Criteria

| Criterion | Method | Outcome | Observation |
|-----------|--------|---------|-------------|
| REQ-001 AC-1 | `ccl list` on the built binary | verified | Both older entries read `exited (restart)`. The newer one reads `exited`. |
| REQ-001 AC-2 | `TestReq001RestartFailedBootReadMarksNothing`, `TestReq002CloseClearsTheRestartFlag` | not-verifiable | A live run cannot make the boot read fail. |
| REQ-001 AC-3 | `ccl list` and `ccl list --json` | verified | The JSON held `endedAtRestart` on the two older entries only. |
| REQ-002 AC-1 | `TestReq002RestoreReopensEachFlaggedSessionOnce` | not-verifiable | A live reopen opens real Terminal windows with real sessions. |
| REQ-002 AC-2 | `ccl restore` on the built binary | not-verifiable | The two failure lines and exit 1 showed. A live success beside a failure needs a real window. |
| REQ-002 AC-3 | `ccl tui` in a pseudo-terminal | verified | The first load read `2 sessions ended at the last restart`. `R` named both failures. |

No run included a real reboot.

## Requirement coverage

| Requirement | Tests |
|-------------|-------|
| REQ-001 | `TestReq001Restart*`, `TestReq001ListRestart` |
| REQ-002 | `TestReq002*` in `lifecycle`, `cli`, `tui`, and `resume` |
