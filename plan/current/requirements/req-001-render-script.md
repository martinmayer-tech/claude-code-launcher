---
title: "Requirement: REQ-001 - render script"
summary: "One script renders every captured TUI frame to PNG."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-001 - render script

**Feature:** 0000092-script-renders-the-tui-images
**Source:** US-001
**Priority:** should-have

## User Story

As a developer of `ccl`, I run one script, so that every captured frame becomes a PNG.

## Functional Requirements

- `scripts/render-tui-images.sh {capture dir} {output dir}` renders each `{name}.ansi` to `{output dir}/{name}.png`.
- The script creates the output folder if it is missing.
- Each image is 900 by 560 pixels, which holds 100 by 30 cells.
- The script reads stdin from `/dev/null`.
- A file named `light-*` or `*-light-*` uses `--theme github` and a white background.
- The script finds `freeze` on `PATH`, then at `~/go/bin/freeze`.
- The script runs one `freeze` for each processor at once. After a failure it starts no further batch.
- `--help` prints the usage and notes that `freeze` draws some glyphs as boxes.

## Acceptance Criteria

- [ ] AC-1: every capture renders
  - Given a folder with the `.ansi` files that the capture test writes
  - When the developer runs the script
  - Then each file has a PNG, and the script exits 0 in under 30 seconds
- [ ] AC-2: flags and stdin
  - Given light and dark captures, and a stdin that never closes
  - When the developer runs the script
  - Then only the light captures use the light flags, and the script does not wait on stdin
- [ ] AC-3: failures
  - Given wrong arguments, no capture, no `freeze`, or a render that fails
  - When the developer runs the script
  - Then the script names the problem and exits non-zero

## Dependencies

- `freeze` v0.2.2

## Input Validation

- [ ] Input source: file names in the capture folder
- [ ] Allowed pattern: any file name that ends in `.ansi`, passed as one quoted argument
- [ ] Failure behaviour: exit 1 and name the file
