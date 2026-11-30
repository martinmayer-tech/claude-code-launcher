# Verification report - 0000079-tui-character-per-project

The agent built `ccl` with `go build ./src/cli/cmd/ccl`. It ran the TUI in a pseudo terminal of 100 by 30 cells with a temporary `HOME`, so no real registry changed. Sessions need real Terminal windows, so the session-based criteria rest on model tests and captured frames.

| Criterion | Method | Outcome | Evidence |
|-----------|--------|---------|----------|
| AC-1 of REQ-001: frame width | `TestReq001EveryFaceOfACharacterHasOneWidth` | verified | Every face of every character has the width of its first face, in `go-runewidth` and `lipgloss`. |
| AC-2 of REQ-001: more frames | `TestReq001EveryCharacterHasALoopOfFourFramesOrMore` | verified | Happy, sleepy, and dizzy Mochi, Hamu, Piyo, and the wave each hold 4 poses or more. |
| AC-3 of REQ-001: static first frame | `TestReq004MotionOffKeepsTheFirstSprite` | verified | With motion off, the screen holds still across a blink and 3 ticks. |
| AC-1 of REQ-002: rows differ | `TestReq002RowsMoveOutOfStepDuringABurst` | verified | Eight running rows play at least two different frame series. |
| AC-2 of REQ-002: burst ends | `TestReq002HappyMochiPlaysAnActionOnEachBlink` | verified | The faces match one idle action. The row then rests and no animation timer remains. |
| AC-3 of REQ-002: motion off | `TestReq002MotionOffBlinkStartsNoBurst` | verified | No burst and no timer start. |
| AC-1 to AC-3 of REQ-003: transitions | `TestReq003RunningToWaitingPlaysFallingAsleep`, `TestReq003WaitingToRunningPlaysWaking`, `TestReq003AnExitPlaysTheWave` | verified | Each row shows the transition poses in order, then its new status face. |
| AC-1 of REQ-004: sprite shape | `TestReq004EverySpriteFrameHasOneShape` | verified | Every line of 6 by 15 columns in 11 characters, measured two ways. |
| AC-2 of REQ-004: distinct poses | `TestReq004EachMochiStateHasItsOwnSprite` | verified | The four Mochi states differ. |
| AC-3 of REQ-004: moving parts | `TestReq004TheMovingPartsOfHappyMochiChange` | verified | Ears, eyes, and mouth lines change across the poses. |
| AC-1 of REQ-005: sprite shows | `TestReq005TheSpriteShowsInTheRightPane` and the `sprite-happy` image | verified | The sprite sits above the folder line in the captured frame. |
| AC-2 of REQ-005: sprite hides | `TestReq005TheSpriteHidesWhenTheScreenIsSmall` and the real TUI | verified | 100 by 23, 79 by 30, and no size message show no sprite. In the real pseudo terminal, with no session, the screen showed `Details` and no sprite. |
| AC-3 of REQ-005: click hits | `TestReq005AClickStillHitsTheRightRowWithTheSprite` | verified | A click on the second session row moves the cursor to it. |
| Glyphs in Terminal | none | not-verifiable | The agent can't see Terminal's font. The sprites use ASCII glyphs. |
| Real running session animation | none | not-verifiable | A running session needs a Terminal window and its grant. The model tests and 17 captured frames cover it. |
