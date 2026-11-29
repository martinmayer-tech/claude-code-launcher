---
title: "Domain Glossary - Piyo and a waiting state in the TUI"
summary: "Definitions of domain terms used within this feature."
status: "active"
version: "0.1.0"
---
# Domain Glossary - Piyo and a waiting state in the TUI

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000066-tui-piyo-and-waiting
**Version:** 0.21.0

## Terms

| Term | Definition | Aliases | Used In |
|------|-----------|---------|---------|
| Piyo | The chick character. An egg `( ◯ )` shows while the update runs and a chick `( •ө• )` shows after it ends. | none | tui |
| Waiting | A session whose Claude Code process waits for the human to answer. | waiting for input | registry, tui |
| Session file | The file `~/.claude/sessions/{pid}.json` that Claude Code writes for each live process. | none | registry |
| Live session | A session with status `running` or `waiting`. | none | registry, lifecycle |
| Update job | The launchd job that `ccl update` starts. It writes `update.json`. | none | lifecycle, cli |
