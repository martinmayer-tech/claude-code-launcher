---
title: "Domain Glossary - TUI to control sessions"
summary: "Definitions of domain terms used within this feature."
status: "active"
version: "0.1.0"
---
# Domain Glossary - TUI to control sessions

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000052-session-tui
**Version:** 0.16.0

## Terms

| Term | Definition | Aliases | Used In |
|------|-----------|---------|---------|
| TUI | The full-screen terminal program that `ccl` opens with no arguments or with `ccl tui`. | none | tui, cli |
| Backend | The Go interface that the TUI calls to list, open, resume, close, snapshot, and restore. The `cli` component implements it. | adapter | tui, cli |
| Session | One Claude Code window that `ccl` opened, recorded in `sessions.json`. | none | registry, sessions |
| Project | A local folder that Claude Code trusts and that the human added to `ccl`. | `ccl` project | projects, cli |
| Past session | A transcript of an earlier session in a project, which `resume` can reopen. | none | resume, tui |
| Tick | The timer message that makes the TUI reload the session list every 2 seconds. | none | tui |
