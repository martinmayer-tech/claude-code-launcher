---
title: "Domain Glossary - Terminal adapter"
summary: "Definitions of domain terms used within this feature."
status: "active"
version: "0.2.0"
---
# Domain Glossary - Terminal adapter

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000004-terminal-adapter
**Version:** 0.2.0

## Terms

| Term | Definition | Aliases | Used In |
|------|-----------|---------|---------|
| Window | One Terminal.app window with one tab that runs a Claude Code session. | none | terminal |
| Launcher | A `0700` shell script that changes folder and runs `exec` on the command. Terminal runs only this file. | launcher script | terminal |
| Title | The custom window title `ccl:{name}:{uuid}`. | window title | terminal |
| tty | The device path of the window's tab, such as `/dev/ttys003`. | none | terminal |
| Fake | An in-memory `Terminal` that opens no window. | none | terminal |
| Contract suite | One test suite that checks any `Terminal` against the same cases. | none | terminal |
