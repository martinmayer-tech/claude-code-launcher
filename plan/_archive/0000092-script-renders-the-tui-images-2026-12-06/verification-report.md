---
title: "Verification Report - 0000092-script-renders-the-tui-images"
summary: "What the run executed and observed for each criterion."
---
# Verification Report - 0000092-script-renders-the-tui-images

Method: the agent ran the script in the step worktree on macOS with `freeze` v0.2.2. No service ran, so nothing needed teardown.

| Criterion | Method | Outcome | Evidence |
|-----------|--------|---------|----------|
| AC-1: every capture renders | Ran the script on the 52 captures of the capture test, and on the 13 archived captures of 0000080 | verified | Exit 0. 52 images in about 11 seconds. 13 images in about 3 seconds, each 900 by 560 pixels |
| AC-2: flags and stdin | Viewed a light image and a dark image, and ran the tests with a stdin that never closes | verified | The `after-light-two-panes` image has a white background. The `after-stacked` image has a dark one. The tests finish without waiting |
| AC-3: failures | Ran the script with no arguments and with an empty folder. The tests cover a missing `freeze`, a failed render, and a missing image | verified | Exit 2 and exit 1, each with a message |
| Help notes the glyph gap | Ran `--help` | verified | The text names the boxes |

## Coverage

| Requirement | Criterion | Test |
|-------------|-----------|------|
| REQ-001 | AC-1 | `TestReq001RenderScriptRendersEveryCapture`, `TestReq001RenderScriptRendersTheFullCaptureSet` (local only) |
| REQ-001 | AC-2 | `TestReq001RenderScriptRendersEveryCapture` |
| REQ-001 | AC-3 | `TestReq001RenderScriptNamesAFailure` |
| REQ-001 | `freeze` under `~/go/bin` | `TestReq001RenderScriptFindsFreezeUnderHome` |
