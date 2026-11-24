---
title: "Domain Glossary - Install, doctor, and user guide"
summary: "Definitions of domain terms used within this feature."
status: "active"
version: "0.12.0"
---
# Domain Glossary - Install, doctor, and user guide

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md) (updated by any agent that introduces a new domain term)
**Feature:** 0000024-install-doctor-guide
**Version:** 0.12.0

## Terms

| Term | Definition | Aliases | Used In |
|------|-----------|---------|---------|
| Fixed path | `~/.local/bin/ccl`. The launch agents run the binary there. | install path | install |
| Ad-hoc signature | A `codesign` signature made with the identity `-`. It names no certificate. | none | install |
| Signing identity | The value of `CCL_SIGN_ID`. It selects a certificate for `codesign`. | none | install |
| Automation grant | The macOS permission that lets one program control Terminal. | Automation permission | install, cli |
| Probe | A run of `ccl probe terminal` from one context. It writes its result to a file. | none | install |
| Context | A place a program runs from. The three are a Terminal window, the hub's Bash tool, and a launchd job. | none | install |
| Check level | The result of a doctor check: `ok`, `warn`, or `fail`. | status | cli |
| Fix | The text that tells the human how to repair a check that is not `ok`. | none | cli |
| Data folder | `~/Library/Application Support/ccl`. It holds the registry, jobs, logs, hub folder, and probes. | ccl dir | install, registry |
