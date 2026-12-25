---
title: "Domain Glossary - Live sessions stay listed"
summary: "Terms of the test isolation and the exited row fix."
status: "active"
version: "0.1.0"
---
# Domain Glossary - Live sessions stay listed

**Feature:** 0000137-live-sessions-stay-listed
**Version:** 0.36.6

## Terms

| Term | Definition | Aliases | Used In |
|------|------------|---------|---------|
| Session file | The file `~/.claude/sessions/{pid}.json` that Claude Code writes for a live process | none | registry |
| External session | A live session file that no live ccl entry holds or matches | none | registry |
| Data folder | The folder `~/Library/Application Support/ccl` that holds `sessions.json` | none | registry, cli |
| Return | A reconcile that changes an `exited` row back to `running` or `waiting` | revive | registry |
