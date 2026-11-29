---
title: "Domain Glossary - Launcher cleanup and doctor auth detail"
summary: "Definitions of domain terms used within this feature."
status: "active"
version: "0.1.0"
---
# Domain Glossary - Launcher cleanup and doctor auth detail

**Skill:** [plan](../skills/ravintio-plan/SKILL.md)
**Feature:** 0000054-launcher-cleanup
**Version:** 0.12.5

## Terms

| Term | Definition | Aliases | Used In |
|------|-----------|---------|---------|
| Launcher | The shell script `launcher-{uuid}.sh` that a Terminal window runs to start one session | launcher script | terminal, sessions, cli |
| Ended session | A session whose registry entry has status `exited` | exited session | sessions, registry |
| Keep set | The set of launcher uuids that the prune must not remove | none | sessions, terminal |
| Prune | The removal of launchers outside the keep set | cleanup | terminal, sessions, cli |
