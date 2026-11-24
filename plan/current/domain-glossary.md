---
title: "Domain Glossary - Update and restart as a launchd job"
summary: "Definitions of domain terms used within this feature."
status: "active"
version: "0.10.0"
---
# Domain Glossary - Update and restart as a launchd job

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md) (updated by any agent that introduces a new domain term)
**Feature:** 0000018-update-restart
**Version:** 0.10.0

## Terms

| Term | Definition | Aliases | Used In |
|------|-----------|---------|---------|
| Update job | The one-shot launchd job that closes every session, upgrades Claude Code, and reopens every session. | none | lifecycle, cli |
| Restart job | The same job with no upgrade. | none | lifecycle, cli |
| Job id | The 16 hex digits that name one launchd job, its plist, its log, and its status file. | none | lifecycle |
| Cask | The Homebrew package of Claude Code: `claude-code@latest` or `claude-code`. | none | lifecycle |
| Outcome | The result of an update: `upgraded`, `unchanged`, `failed`, `timeout`, `not-installed`, or `restarted`. | none | lifecycle |
| Status file | The file `update.json` that records the versions and the outcome. | none | lifecycle |
| Plist | The property list file that tells launchd what to run. | none | lifecycle |
| Hub | The session that coordinates the others. The job closes it and reopens it last. | hub session | lifecycle, registry |
| Bootstrap | The `launchctl` call that loads a job into the GUI domain of the user. | none | lifecycle |
