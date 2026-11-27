---
title: "Domain Glossary - Remote Control as a per-project setting"
summary: "Definitions of domain terms used within this feature."
status: "active"
version: "0.1.0"
---
# Domain Glossary - Remote Control as a per-project setting

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000050-remote-control-setting
**Version:** 0.14.0

## Terms

| Term | Definition | Aliases | Used In |
|------|-----------|---------|---------|
| Remote Control | The Claude Code feature that lets the phone app drive a session. `claude --remote-control` turns it on. | none | sessions, resume, projects |
| Remote Control setting | The `remote-control` file in a project folder. The text `on` means on. Anything else means off. | none | projects, cli |
| Project | A local folder that Claude Code trusts and that the human added to `ccl`. | `ccl` project | projects, cli |
