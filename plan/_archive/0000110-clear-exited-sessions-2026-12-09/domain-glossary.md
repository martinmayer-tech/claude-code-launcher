---
title: "Domain Glossary - Clear exited sessions"
summary: "Terms of step 3 of initiative 0000102."
status: "active"
version: "0.1.0"
---
# Domain Glossary - Clear exited sessions

**Feature:** 0000110-clear-exited-sessions

## Terms

| Term | Definition | Aliases | Used In |
|------|-----------|---------|---------|
| Exited session | A registry entry whose reconciled status is `exited`, because its window is gone | none | sessions, cli, tui |
| Prune | Removing every exited entry from the registry on request | none | sessions, cli |
| Drop | Removing each exited entry older than 7 days, with no request | none | sessions, cli, tui |
