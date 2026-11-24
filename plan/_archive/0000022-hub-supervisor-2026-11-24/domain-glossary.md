---
title: "Domain Glossary - Hub supervisor"
summary: "Definitions of domain terms used within this feature."
status: "active"
version: "0.11.0"
---
# Domain Glossary - Hub supervisor

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md) (updated by any agent that introduces a new domain term)
**Feature:** 0000022-hub-supervisor
**Version:** 0.11.0

## Terms

| Term | Definition | Aliases | Used In |
|------|-----------|---------|---------|
| Supervisor | The check that reopens a missing hub. `ccl hub ensure` runs it once. | none | hub, cli |
| Ensure | One run of the supervisor check. | none | hub, cli |
| Launch agent | A launchd job that runs in the user's login session. It runs `ccl hub ensure`. | none | hub |
| Backoff | The limit of three starts in ten minutes. A fourth start never happens. | none | hub |
| Health file | `hub-health.json`. It holds the state and the recent start times. | status file | hub |
| Unhealthy | The state after the backoff stops a start. The health file holds `hub unhealthy`. | none | hub |
| Lifecycle lock | `job.lock`. The update and restart jobs and the supervisor hold it while they work. | job lock | lifecycle, hub |
| Open job | A `job.json` whose phase is not `done`. | none | lifecycle, hub |
