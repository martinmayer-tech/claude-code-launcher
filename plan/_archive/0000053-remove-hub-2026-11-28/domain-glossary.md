---
title: "Domain Glossary - Remove the hub"
summary: "Definitions of domain terms used within this feature."
status: "active"
version: "0.1.0"
---
# Domain Glossary - Remove the hub

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000053-remove-hub
**Version:** 0.17.0

## Terms

| Term | Definition | Aliases | Used In |
|------|-----------|---------|---------|
| Hub | The removed Claude Code session that ran with Remote Control and launched other sessions. | none | install, registry, lifecycle |
| Supervisor job | The launchd job `com.ccl.hub-supervisor` that reopened the hub every 60 seconds. | launch agent | install |
| Legacy cleanup | The install step that removes the supervisor job, its plist, and the hub files. | none | install |
