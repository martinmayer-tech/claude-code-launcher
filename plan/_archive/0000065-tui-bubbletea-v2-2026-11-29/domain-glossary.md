---
title: "Domain Glossary - TUI on Bubble Tea v2 with no start-up delay"
summary: "Definitions of domain terms used within this feature."
status: "active"
version: "0.1.0"
---
# Domain Glossary - TUI on Bubble Tea v2 with no start-up delay

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000065-tui-bubbletea-v2
**Version:** 0.20.0

## Terms

| Term | Definition | Aliases | Used In |
|------|-----------|---------|---------|
| OSC 11 query | The escape sequence that asks the terminal for its background colour. | colour query | tui |
| Silent terminal | A terminal or pseudo terminal that never answers the OSC 11 query. | none | tui |
| Fallback binary | The second binary `ccl-tui` that holds the TUI import and that `ccl tui` starts. | none | cli, install |
| Frame capture | The text of one TUI state at a fixed size, rendered to an image. | none | tui |
