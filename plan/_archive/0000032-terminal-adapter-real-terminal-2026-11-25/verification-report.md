---
title: "Verification report - 0000032-terminal-adapter-real-terminal"
summary: "Execution evidence for each acceptance criterion on real Terminal."
---
# Verification report - 0000032-terminal-adapter-real-terminal

The agent ran each check on the MacBook against real Terminal, with the Automation grant present.

| Criterion | Method | Outcome | Evidence |
|-----------|--------|---------|----------|
| REQ-001 AC-1 scripts write a tab | `osascript list.applescript` piped to `od -c` | verified | Output holds `\t` between id, tty, and title. |
| REQ-001 AC-2 parser rejects `tab` | Unit test `TestStep32Req001RejectsTheWordTab` | verified | Test passes. |
| REQ-002 AC-1 bulk read | Unit test `TestStep32Req002ListReadsInBulk` | verified | Test passes. |
| REQ-002 AC-2 under 5 seconds | `time osascript src/terminal/scripts/list.applescript` with 14 windows open | verified | 0.09 seconds. The baseline was 29 seconds with 9 windows. |
| REQ-003 AC-1 and AC-2 launcher kept | Unit tests for a parse failure and a timeout | verified | Tests pass. |
| REQ-004 AC-1 and AC-2 doctor fix | Unit test `TestStep32Req004FixNamesTheFailure`, and `ccl probe terminal` | verified | The probe wrote a timeout fix that names both causes in one run. |
| REQ-005 AC-1 binary ignored | `git check-ignore ccl` | verified | Exit 0. |
| REQ-006 AC-1 busy window closes | `CCL_E2E=1 go test ./src/terminal` | verified | The suite passed and left no window open. |
| REQ-006 AC-2 invalid index | Unit test | verified | Test passes. |
| Observable condition: probe ok | Built binary, `ccl probe terminal` with 26 windows open | verified | `{"status":"ok"}` in 0.13 seconds. |
| `ccl doctor` reports ok | `ccl doctor` | not-verifiable | Doctor runs the installed binary, which holds the old scripts. The human reinstalls and reruns it. |

## Notes

- One earlier `ccl doctor` run, with the old installed binary, timed out at 15 seconds and again at 60 seconds. Its three probes ran the old slow script at the same time. The new script passed on every run afterwards.
- Five test windows hold an unanswered close confirmation from attempts before the hangup fix. Their ids are 1035, 1040, 1043, 1046, and 1049. The human dismisses them. `close.applescript` now fails with `window stayed open` for a window like these.
