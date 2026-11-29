---
title: "Domain Glossary - Remove repos.json and the root search"
summary: "Definitions of domain terms used within this feature."
status: "active"
version: "0.1.0"
---
# Domain Glossary - Remove repos.json and the root search

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000051-remove-repo-search
**Version:** 0.15.0

## Terms

| Term | Definition | Aliases | Used In |
|------|-----------|---------|---------|
| Project | A local folder that Claude Code trusts and that the human added to `ccl`. | `ccl` project | projects, cli |
| Project name | The name of a project folder in the data store. It matches `^[A-Za-z0-9._-]+$`. | none | projects, cli |
| Root search | The old scan of the first level of each root for folders that hold `.git`. This step removes it. | repo catalogue | repos |
| Old repo config | The file `~/.ccl/repos.json`, with the `roots` and `aliases` fields. `ccl` no longer reads it. | none | cli |
