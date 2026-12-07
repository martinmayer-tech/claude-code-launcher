# Changelog (0000100-copy-and-paste-in-the-tui, 07 Dec 2026)

**Feature:** Copy and paste in the TUI
**Version:** set by the merge queue at merge
**PR:** pending

## What changed

- A Bubble Tea paste event, or `ctrl+v`, fills the open prompt. Newlines drop out.
- A left-button drag selects text in every view, draws it in reverse video, and copies it on release. The status line shows `{n} characters copied`.
- `Backend` gains `Copy` and `Paste`. The `cli` backend runs `/usr/bin/pbcopy` and `/usr/bin/pbpaste` (ADR-0000040).
- The `tui` component version is 0.9.0, and the `cli` component version is 0.10.0.

## Why

The path prompt took no pasted text, and the TUI had no way to copy a project path or a session id. Terminal.app ignores OSC 52, so the TUI writes the clipboard through the backend.

## Deviations

- The chart planned a copy key. The human chose copy on select at discovery, and the chart rows say so.
- The selection code cuts text with `go-runewidth` and a local escape-code scanner. A direct require of `github.com/charmbracelet/x/ansi` fails `TestReq004GoModDirectRequiresAreApproved`.
- A drag restores the pane focus and the row cursors from before the press. A drag in the footer then leaves the footer keys in place.

## Validation results

- `go test ./...` passes in every package.
- `golangci-lint run ./...` reports 0 issues.

## Skipped phases

None.
