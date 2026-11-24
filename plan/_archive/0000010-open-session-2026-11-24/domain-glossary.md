---
title: "Domain Glossary - Open a session with Remote Control"
summary: "Definitions of domain terms used within this feature."
status: "active"
version: "0.6.0"
---
# Domain Glossary - Open a session with Remote Control

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md) (updated by any agent that introduces a new domain term)
**Feature:** 0000010-open-session
**Version:** 0.6.0

## Terms

| Term | Definition | Aliases | Used In |
|------|-----------|---------|---------|
| Session | One Claude Code run that `ccl` opened in a window and recorded in the registry. | none | sessions, registry |
| Session id | The UUID that `ccl` passes to `claude --session-id`. | UUID | sessions |
| Session name | The short name of a session. It names the window, the Claude session, and the registry entry. | name | sessions, cli |
| Remote Control | The Claude Code mode that lets the phone app drive a session. | none | sessions |
| Folder trust | The Claude Code prompt that asks whether to trust a folder. | trust prompt | sessions, cli |
| Window | A Terminal window that runs the launcher script. | none | terminal, sessions |
| Suffix | The `-2`, `-3` text that a default name takes when an entry holds the name. | none | sessions |
