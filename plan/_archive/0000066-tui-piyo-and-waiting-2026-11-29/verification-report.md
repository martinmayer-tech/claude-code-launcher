# Verification report - 0000066-tui-piyo-and-waiting

The agent built `ccl` with `go build ./src/cli/cmd/ccl`. It ran the TUI in a pseudo terminal with a temporary `HOME`, so no real registry changed. It sent the keys `u`, `x`, and `q`.

| Criterion | Method | Outcome | Evidence |
|-----------|--------|---------|----------|
| AC-1 of REQ-001: update key and Piyo frames | `TestReq001PiyoPlaysEggThenHatches` with a fake backend | verified | The fake received `Update` once. The screen showed `( ◯ )` while the job ran and `( •ө• )` after it ended. |
| AC-1 of REQ-001: the key in the real program | The pseudo terminal run | verified | After `u`, the status line asked `press u again`, and the footer listed `u update`. |
| AC-2 of REQ-001: cancel | The pseudo terminal run and `TestReq001AnotherKeyCancelsTheUpdate` | verified | After `x`, the screen drew `cancelled`. The program started no job and exited 0 on `q`. |
| AC-3 of REQ-001: frame width | `TestReq003EveryPiyoFrameHasOneWidth` and the cast tests | verified | Every frame of the egg and the chick has the width of its first frame. |
| AC-1 and AC-2 of REQ-002: waiting verdict and fallback | `TestReq002WaitingVerdict`, `TestReq002FallbackToRunning`, `TestReq002WaitingNeedsLiveWindow` | verified | `waiting` needs a live window and a matching `waiting` file. Every failure leaves `running`. |
| Assumption: session ids match | A read of the registry and `~/.claude/sessions` on this Mac | verified | One registry entry matched a Claude Code file by `sessionId`, and the file reported a status. |
| AC-3 of REQ-002: faces | `TestReq002WaitingShowsSleepyMochiAndExitedShowsAnotherFace` and the images | verified | `waiting` shows `(－ω－) z`. `exited` shows `(-_-)`. |
| A real session that waits for input | None | not-verifiable | The check needs a live Claude Code session in a Terminal window that waits for approval, and an Automation grant for the window list. No process in this session holds them. |
| AC-1 of REQ-003: snapshot | `TestReq003SnapshotKeepsAWaitingSession` | verified | The red run dropped the waiting session. The green run lists both sessions. |
| Images | `freeze` v0.2.2 from `~/go/bin/freeze` | verified | 15 PNG images in `plan/current/screenshots/`. The font draws the glyph `｡` as a box, and the text frames in `ansi/` hold the true glyph. |
