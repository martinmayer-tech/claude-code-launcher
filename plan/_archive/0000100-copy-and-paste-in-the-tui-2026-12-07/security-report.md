---
title: "Security report - 0000100-copy-and-paste-in-the-tui"
summary: "Findings for the clipboard backend, the paste handler, and the selection."
---
# Security report

| Finding | Location | Severity | Mitigation |
|---------|----------|----------|------------|
| `Copy` passes screen text to `pbcopy` on stdin. The text reaches no shell and no argument. | `src/cli/clipboard.go` `runClipboard` | Low | The binary path is a constant and `exec.Command` gets no argument. |
| `Paste` returns the clipboard text, which any program can set. The TUI inserts it into a prompt and never runs it. | `src/tui/prompt.go` `pasteText` | Low | Newlines drop out. The text reaches `AddProject`, `RenameProject`, and the filter, and each validates its own input. |
| A copy puts text from the screen on the clipboard. That text can include a project path or a session name. | `src/tui/select.go` `selectedText` | Low | The human starts each copy with a drag. The status line shows the count. |
| The escape-code scanner reads only text that `lipgloss` wrote. A crafted project name could hold an escape sequence. | `src/tui/select.go` `reverseCells` | Low | The scanner only keeps or skips sequences. It runs no sequence and writes no new one apart from reverse on and off. |
| No dependency was added. `govulncheck` found no vulnerability. | `go.mod` | Low | None needed. |

**Overall risk:** low. No critical or high finding. Risks R-001 to R-004 in the risk register hold as written, and R-003 holds because the tests use a stand-in runner.
