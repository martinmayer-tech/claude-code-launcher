---
title: "Domain Glossary - Hub supervisor stops after failed starts"
summary: "Definitions of domain terms used within this feature."
status: "active"
version: "0.1.0"
---
# Domain Glossary - Hub supervisor stops after failed starts

**Skill:** [plan](../skills/ravintio-plan/SKILL.md)
**Feature:** 0000039-hub-supervisor-stops
**Version:** 0.12.3

## Terms

| Term | Definition | Aliases | Used In |
|------|-----------|---------|---------|
| Stopped state | The `state` value `stopped` in `hub-health.json`. The supervisor opens nothing while it holds. | none | hub, cli |
| Backoff window | The 10 minutes in which at most 3 starts may fall. | none | hub |
| Supervisor | The code behind `ccl hub ensure`, which the `com.ccl.hub-supervisor` launchd job runs every 60 seconds. | none | hub, cli |
