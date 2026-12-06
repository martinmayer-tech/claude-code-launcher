---
title: "Risk Register - A script renders the TUI images"
summary: "Risks of the render script."
status: "active"
version: "0.1.0"
---
# Risk Register - A script renders the TUI images

**Feature:** 0000092-script-renders-the-tui-images
**Overall Risk Level:** low

## Risks

| ID | Category | Description | Likelihood | Impact | Mitigation | Status |
|----|----------|------------|------------|--------|-----------|--------|
| R-001 | technical | `freeze` draws some glyphs as boxes | high | low | The help text notes the gap | open |
| R-002 | operational | CI has no `freeze`, so CI cannot check the real render | high | low | CI tests use a stand-in. A local test runs the real tool | open |
| R-003 | technical | A large capture set takes over 30 seconds | medium | low | A timed local test renders the full capture set | open |

## Assumptions Logged as Risks

| ID | Assumption | Impact if Wrong | Status |
|----|-----------|----------------|--------|
| A-001 | A window of 900 by 560 pixels holds 100 by 30 cells | An image cuts off a frame | open |
| A-002 | The chart's `light-*` row covers a light capture with a prefix | A prefixed light capture gets a white background that the chart did not ask for | open |
