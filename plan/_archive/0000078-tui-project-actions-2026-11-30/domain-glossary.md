---
title: "Domain Glossary - Project actions and two panes in the TUI"
summary: "Definitions of domain terms used within this feature."
status: "active"
version: "0.1.0"
---
# Domain Glossary - Project actions and two panes in the TUI

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000078-tui-project-actions
**Version:** 0.23.0

## Terms

| Term | Definition | Aliases | Used In |
|------|-----------|---------|---------|
| Project | A folder that `ccl` knows by name. Its config lives in `projects/{name}/`. | none | projects, cli, tui |
| Session | A Claude Code process that `ccl open` starts in a Terminal window. | none | sessions, tui |
| Pane | One boxed area of the TUI. The left pane lists projects and the right pane shows the selected one. | none | tui |
| Prompt | A one-line text field that the TUI opens for a path, a name, or a filter. | none | tui |
| Other sessions | Sessions whose folder matches no project. The right pane lists them after the project's own. | none | tui |
