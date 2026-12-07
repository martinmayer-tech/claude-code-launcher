---
title: "Verification report - 0000100-copy-and-paste-in-the-tui"
summary: "What the agent ran and observed for each acceptance criterion."
---
# Verification report

The agent built `ccl` from this branch. It ran `ccl tui` in a pseudo terminal of 100 by 30 cells, with `HOME` set to an empty scratch folder. It sent a bracketed paste and an SGR mouse drag as raw bytes. It then read the screen and the macOS clipboard. It saved the clipboard first and restored it afterwards.

| Criterion | Method | Outcome | Evidence |
|-----------|--------|---------|----------|
| REQ-001 AC-1 | Pseudo terminal: press `a`, send a bracketed paste | verified | The path prompt held the pasted text. |
| REQ-001 AC-1 | `TestReq001APasteFillsEachPrompt` for the path, name, rename, and filter prompts | verified | Each field holds `/tmp/demo`. |
| REQ-001 AC-2 | Pseudo terminal: the paste held a newline | verified | The field read `/tmp/pastedfolder`. |
| REQ-001 AC-3 | `TestReq001CtrlVReadsTheClipboardThroughTheBackend` | verified | The field holds the clipboard text with the newline dropped. |
| REQ-002 AC-1 | Pseudo terminal: press, motion, and release over `ccl` in the header | verified | The status line read `3 characters copied`, and `/usr/bin/pbpaste` returned `ccl`. |
| REQ-002 AC-1 | `TestReq002ADragCopiesTheTextUnderIt` | verified | The fake backend received `/p/alpha` and the status read `8 characters copied`. |
| REQ-002 AC-2 | `TestReq002ADragWorksInEveryView` for the help, past, prompt, footer, and pane views | verified | Each view gives the backend the text under the drag. |
| REQ-002 AC-3 | `TestReq002AClickWithNoMotionOnlySelectsARow` | verified | The row cursor moves and the backend gets no copy. |
| REQ-003 AC-1 | `TestReq003CopyPipesTheTextToPbcopy` | verified | The stand-in runner got `/usr/bin/pbcopy` with `abc` on stdin. |
| REQ-003 AC-2 | `TestReq003PasteReturnsThePbpasteOutput` | verified | `Paste` returned `xyz`. |
| REQ-003 AC-3 | `TestReq003AFailedBinaryReturnsAnErrorThatNamesIt` | verified | Both errors name the binary. |
| REQ-003 real binaries | A throwaway test copied `ccl copy checké 日本` through the real `pbcopy` and read it through `pbpaste` | verified | The text round-tripped with no change. The agent deleted the test. |

Not verified: Terminal.app itself. The pseudo terminal run uses the same Bubble Tea input path. It does not show whether Terminal.app sends a bracketed paste for Cmd+V. The `ctrl+v` route covers that case. The chart criteria for step 2 run locally and need no live Terminal.
