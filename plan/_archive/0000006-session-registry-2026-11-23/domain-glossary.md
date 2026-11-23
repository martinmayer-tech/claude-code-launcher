---
title: "Domain Glossary - Session registry"
summary: "Definitions of domain terms used within this feature."
status: "active"
version: "0.2.0"
---
# Domain Glossary - Session registry

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000006-session-registry
**Version:** 0.2.0

## Terms

| Term | Definition | Aliases | Used In |
|------|-----------|---------|---------|
| Session | One Claude Code process that `ccl` opened in a Terminal window. | none | registry |
| Entry | The registry record of one session. | none | registry |
| Registry | The component that owns `sessions.json` and offers the only API to it. | none | registry |
| Reconcile | Compare each entry with live windows and processes, then set its status. | none | registry |
| tty | The terminal device of a window, such as `/dev/ttys003`. | none | registry |
| Hub | A session that coordinates the other sessions. The flag marks its entry. | hub session | registry |
| Status | One of `running`, `window-lost`, `exited`, or `unknown`. | none | registry |
