---
title: "Domain Glossary - List and close sessions"
summary: "Definitions of domain terms used within this feature."
status: "active"
version: "0.7.0"
---
# Domain Glossary - List and close sessions

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md) (updated by any agent that introduces a new domain term)
**Feature:** 0000012-list-close-sessions
**Version:** 0.7.0

## Terms

| Term | Definition | Aliases | Used In |
|------|-----------|---------|---------|
| Session | One Claude Code run that `ccl` opened in a window and recorded in the registry. | none | sessions, registry |
| Reconcile | The registry step that compares each entry with the live windows and processes and stores a status. | none | registry, cli |
| Status | The reconciled state of an entry: `running`, `window-lost`, `exited`, or `unknown`. | none | registry, cli |
| Close timeline | The ordered steps of a close: the tty check, `/exit`, a wait, `SIGTERM`, a wait, and the window close. | none | sessions |
| tty check | The check that a `claude` process on the entry's tty names the entry's session id. | none | sessions |
| Hub | The one session that coordinates the others. `close --all` skips it. | hub session | sessions, cli |
| Injected clock | A clock that a test supplies, so the timeline waits for no real time. | fake clock | sessions |
