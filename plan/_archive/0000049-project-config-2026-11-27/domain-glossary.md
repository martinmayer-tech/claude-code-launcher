---
title: "Domain Glossary - Project config and ccl project commands"
summary: "Definitions of domain terms used within this feature."
status: "active"
version: "0.1.0"
---
# Domain Glossary - Project config and ccl project commands

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000049-project-config
**Version:** 0.13.0

## Terms

| Term | Definition | Aliases | Used In |
|------|-----------|---------|---------|
| Project | A local folder that Claude Code trusts and that the human added to `ccl`. It differs from Projects in the Claude apps. | `ccl` project | projects, cli |
| Trusted folder | A folder whose own entry in `~/.claude.json` has `hasTrustDialogAccepted: true`. A trusted parent does not count. | none | projects |
| Project name | The key of a project. It defaults to the folder's base name and matches `^[A-Za-z0-9._-]+$`. | none | projects, cli |
| Project folder | `~/Library/Application Support/ccl/projects/{name}/`. It holds one project's config files. | none | projects |
| Path file | The `path` file in a project folder. It holds the absolute folder path. | none | projects |
