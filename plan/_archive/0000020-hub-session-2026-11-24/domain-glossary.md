---
title: "Domain Glossary - Hub session"
summary: "Definitions of domain terms used within this feature."
status: "active"
version: "0.6.0"
---
# Domain Glossary - Hub session

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md) (updated by any agent that introduces a new domain term)
**Feature:** 0000020-hub-session
**Version:** 0.6.0

## Terms

| Term | Definition | Aliases | Used In |
|------|-----------|---------|---------|
| Hub | The one Claude Code session that coordinates the other sessions through `ccl`. | none | hub, cli |
| Hub folder | The folder that the hub runs in. It holds `CLAUDE.md`, the `ccl` skill, and `.claude/settings.json`. | none | hub |
| Hub flag | The `hub` field of a registry entry. It marks the hub session. | none | registry, hub |
| Launcher | The Remote Control name of the hub. The phone app lists the hub under it. | none | hub |
| Allowlist | The `allow` rules in `settings.json`. They name the commands that run with no prompt. | allow list | hub |
| Ask list | The `ask` rules in `settings.json`. They name the commands that prompt first. | none | hub |
| Deny list | The `deny` rules in `settings.json`. They name the commands that never run. | none | hub |
| Update status file | The file that the update job writes and the hub reads at start. | none | hub |
