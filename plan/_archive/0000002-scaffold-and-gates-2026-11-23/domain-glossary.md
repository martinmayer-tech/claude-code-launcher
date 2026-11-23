---
title: "Domain Glossary - Scaffold and quality gates"
summary: "Definitions of domain terms used within this feature."
status: "active"
version: "0.1.0"
---
# Domain Glossary - Scaffold and quality gates

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000002-scaffold-and-gates
**Version:** 0.1.0

## Terms

| Term | Definition | Aliases | Used In |
|------|-----------|---------|---------|
| ccl | The command-line program that this product builds. | none | cli |
| Command | A named subcommand of `ccl` that registers itself from its own file. | subcommand | cli |
| Check | One named test that `ccl doctor` runs and reports as pass or fail. | none | cli |
| Gate | A CI step that fails the job when its rule breaks. | none | cli |
