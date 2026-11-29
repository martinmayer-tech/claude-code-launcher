---
title: "Domain Glossary - Standard help for every ccl command"
summary: "Definitions of domain terms used within this feature."
status: "active"
version: "0.1.0"
---
# Domain Glossary - Standard help for every ccl command

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000064-standard-cli-help
**Version:** 0.19.0

## Terms

| Term | Definition | Aliases | Used In |
|------|-----------|---------|---------|
| Help page | The text that a command prints for a help flag: usage, description, flags, examples, and changes. | help text | cli |
| Help flag | The argument `-h` or `--help`. | none | cli |
| Changes text | The part of a page that states what the command changes, such as a window that opens or closes. | side effects | cli |
| Usage error | A mistake in how the human called `ccl`. It exits 2 and points to a help page. | none | cli |
| Command list | The page that `ccl --help` prints. It holds one summary for each visible command. | none | cli |
