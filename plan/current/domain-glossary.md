---
title: "Domain Glossary - Repo catalogue"
summary: "Definitions of domain terms used within this feature."
status: "active"
version: "0.2.0"
---
# Domain Glossary - Repo catalogue

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md) (updated by any agent that introduces a new domain term)
**Feature:** 0000008-repo-catalogue
**Version:** 0.2.0

## Terms

| Term | Definition | Aliases | Used In |
|------|-----------|---------|---------|
| Root | A folder whose direct children `ccl` scans for git repos. | scan root | repos, cli |
| Repo | A folder that holds `.git`, found directly under a root or named by an alias. | repository | repos, cli |
| Name | The short text that identifies a repo. It matches `^[A-Za-z0-9._-]+$`. | repo name | repos, cli |
| Alias | A name in the config file that points at one absolute path. | none | repos |
| Catalogue | The sorted list of repos that a scan returns. | repo list | repos |
| Exact match | A query that equals a name in the catalogue. | none | repos |
| Prefix match | A query that starts a name in the catalogue. | none | repos |
| Ambiguous | A query that matches more than one distinct repo path. | none | repos, cli |
| Candidate | A repo that an ambiguous query matches. | none | repos, cli |
